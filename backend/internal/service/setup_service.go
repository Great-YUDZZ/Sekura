package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"sekura/backend/internal/agent"
	"sekura/backend/internal/domain"
	"sekura/backend/internal/repository"
	"sekura/backend/internal/security"
)

var (
	ErrSetupAlreadyCompleted = errors.New("setup awal sudah selesai; gunakan menu Pengaturan sebagai CTO atau Approver Cadangan")
	ErrSetupValidation       = errors.New("validasi konfigurasi setup gagal")
	ErrSetupForbidden        = errors.New("akses konfigurasi integrasi ditolak")
)

// SetupStatusResponse adalah payload aman untuk frontend (tidak pernah mengandung rahasia mentah).
type SetupStatusResponse struct {
	SetupCompleted     bool      `json:"setup_completed"`
	SetupTokenRequired bool      `json:"setup_token_required"`
	DemoLoginEnabled   bool      `json:"demo_login_enabled"`
	OrgName            string    `json:"org_name"`
	RegulatorName     string    `json:"regulator_name"`
	RegulatorEmail    string    `json:"regulator_email"`
	MonitoredTables   []string  `json:"monitored_tables"`
	DBMode            string    `json:"db_mode"`
	HasTargetDBURL    bool      `json:"has_target_db_url"`
	AIProvider        string    `json:"ai_provider"`
	AIBaseURL         string    `json:"ai_base_url,omitempty"`
	AIModel           string    `json:"ai_model"`
	HasAPIKey         bool      `json:"has_api_key"`
	APIKeyMasked      string    `json:"api_key_masked,omitempty"`
	ActiveLLMProvider string    `json:"active_llm_provider"`
	UpdatedBy         string    `json:"updated_by"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type TestDBResult struct {
	Connected       bool   `json:"connected"`
	ReadOnlyChecked bool   `json:"read_only_checked"`
	IsReadOnly      bool   `json:"is_read_only"`
	Message         string `json:"message"`
	WriteGrantCount int    `json:"write_grant_count"`
}

type TestLLMResult struct {
	Connected    bool   `json:"connected"`
	ProviderName string `json:"provider_name"`
	ReplyPreview string `json:"reply_preview,omitempty"`
	Message      string `json:"message"`
}

type AdminAccountInput struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type SetupUpdateInput struct {
	OrgName         string             `json:"org_name"`
	RegulatorName   string             `json:"regulator_name"`
	RegulatorEmail  string             `json:"regulator_email"`
	MonitoredTables []string           `json:"monitored_tables"`
	DBMode          string             `json:"db_mode"` // builtin_sim | external_postgres
	TargetDBURL     string             `json:"target_db_url"`
	AIProvider      string             `json:"ai_provider"` // gemini | openai_compat | mock
	AIBaseURL       string             `json:"ai_base_url"`
	AIModel         string             `json:"ai_model"`
	AIAPIKey        string             `json:"ai_api_key"`
	UseDemoPreset   bool               `json:"use_demo_preset"`
	CTOAccount      *AdminAccountInput `json:"cto_account,omitempty"`
	BackupAccount   *AdminAccountInput `json:"backup_account,omitempty"`
}

// SetupService mengelola onboarding self-hosted, enkripsi rahasia AES-256-GCM,
// pengujian koneksi DB read-only dan LLM, serta hot-reload runtime.
type SetupService struct {
	settingsRepo repository.SettingsRepository
	userRepo     repository.UserRepository
	simRepo      *repository.DynamicSimRepository
	llmProvider  *agent.DynamicProvider
	secretBox    *security.SecretBox
	audit        *AuditLogger
}

func NewSetupService(
	settingsRepo repository.SettingsRepository,
	userRepo repository.UserRepository,
	simRepo repository.SimRepository,
	llmProvider *agent.DynamicProvider,
	secretBox *security.SecretBox,
	audit *AuditLogger,
) *SetupService {
	dynSim, _ := simRepo.(*repository.DynamicSimRepository)
	return &SetupService{
		settingsRepo: settingsRepo,
		userRepo:     userRepo,
		simRepo:      dynSim,
		llmProvider:  llmProvider,
		secretBox:    secretBox,
		audit:        audit,
	}
}

// GetStatus mengembalikan status konfigurasi tanpa membocorkan rahasia mentah.
func (s *SetupService) GetStatus(ctx context.Context) (*SetupStatusResponse, error) {
	cfg, err := s.settingsRepo.Get(ctx)
	if err != nil {
		return nil, err
	}
	maskedKey := ""
	hasKey := false
	if cfg.AIAPIKeyEnc != "" {
		hasKey = true
		if plain, decErr := s.secretBox.Decrypt(cfg.AIAPIKeyEnc); decErr == nil {
			maskedKey = security.MaskSecret(plain)
		} else {
			maskedKey = "********"
		}
	}
	activeLLM := "mock-deterministic"
	if s.llmProvider != nil {
		activeLLM = s.llmProvider.Name()
	}
	tables := cfg.MonitoredTables
	if len(tables) == 0 {
		tables = []string{"customers", "transactions"}
	}
	return &SetupStatusResponse{
		SetupCompleted:    cfg.SetupCompleted,
		OrgName:           cfg.OrgName,
		RegulatorName:     cfg.RegulatorName,
		RegulatorEmail:    cfg.RegulatorEmail,
		MonitoredTables:   tables,
		DBMode:            cfg.DBMode,
		HasTargetDBURL:    cfg.TargetDBURLEnc != "",
		AIProvider:        cfg.AIProvider,
		AIBaseURL:         cfg.AIBaseURL,
		AIModel:           cfg.AIModel,
		HasAPIKey:         hasKey,
		APIKeyMasked:      maskedKey,
		ActiveLLMProvider: activeLLM,
		UpdatedBy:         cfg.UpdatedBy,
		UpdatedAt:         cfg.UpdatedAt,
	}, nil
}

// TestTargetDB menguji koneksi PostgreSQL eksternal dan memverifikasi bahwa role tidak memiliki hak tulis.
func (s *SetupService) TestTargetDB(ctx context.Context, dbMode, dbURL string) (*TestDBResult, error) {
	if strings.TrimSpace(dbMode) == "" || dbMode == "builtin_sim" {
		return &TestDBResult{
			Connected:       true,
			ReadOnlyChecked: true,
			IsReadOnly:      true,
			WriteGrantCount: 0,
			Message:         "Database simulasi bawaan aktif (role terisolasi read-only).",
		}, nil
	}
	cleanURL := strings.TrimSpace(dbURL)
	if cleanURL == "" {
		return &TestDBResult{
			Connected: false,
			Message:   "URL PostgreSQL target wajib diisi untuk mode external_postgres.",
		}, nil
	}

	testCtx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()

	cfg, err := pgxpool.ParseConfig(cleanURL)
	if err != nil {
		return &TestDBResult{
			Connected: false,
			Message:   fmt.Sprintf("Format URL PostgreSQL tidak valid: %v", err),
		}, nil
	}
	pool, err := pgxpool.NewWithConfig(testCtx, cfg)
	if err != nil {
		return &TestDBResult{
			Connected: false,
			Message:   fmt.Sprintf("Gagal membuat pool koneksi: %v", err),
		}, nil
	}
	defer pool.Close()

	if err := pool.Ping(testCtx); err != nil {
		return &TestDBResult{
			Connected: false,
			Message:   fmt.Sprintf("Gagal terhubung ke PostgreSQL target: %v", err),
		}, nil
	}

	// Periksa hak tulis secara non-destruktif melalui catalog PostgreSQL.
	var isSuper bool
	_ = pool.QueryRow(testCtx, `SELECT rolsuper FROM pg_roles WHERE rolname = current_user`).Scan(&isSuper)

	var writeGrants int
	err = pool.QueryRow(testCtx, `
		SELECT COUNT(*)
		FROM information_schema.role_table_grants
		WHERE grantee = current_user
		  AND privilege_type IN ('INSERT', 'UPDATE', 'DELETE', 'TRUNCATE')
		  AND table_schema NOT IN ('pg_catalog', 'information_schema')`).Scan(&writeGrants)
	if err != nil {
		return &TestDBResult{
			Connected:       true,
			ReadOnlyChecked: false,
			IsReadOnly:      false,
			Message:         "Koneksi berhasil, namun gagal memeriksa hak tulis role database.",
		}, nil
	}

	if isSuper || writeGrants > 0 {
		return &TestDBResult{
			Connected:       true,
			ReadOnlyChecked: true,
			IsReadOnly:      false,
			WriteGrantCount: writeGrants,
			Message:         "Peringatan keamanan: role database ini masih memiliki izin tulis atau superuser. Gunakan role khusus SELECT saja.",
		}, nil
	}

	return &TestDBResult{
		Connected:       true,
		ReadOnlyChecked: true,
		IsReadOnly:      true,
		WriteGrantCount: 0,
		Message:         "Koneksi berhasil dan role terverifikasi Read-Only (0 hak tulis).",
	}, nil
}

// TestAIProvider menguji koneksi nyata ke Gemini API, OpenAI-Compatible, atau MockProvider.
func (s *SetupService) TestAIProvider(ctx context.Context, providerType, baseURL, model, apiKey string) (*TestLLMResult, error) {
	pType := strings.ToLower(strings.TrimSpace(providerType))
	if pType == "" || pType == "mock" {
		return &TestLLMResult{
			Connected:    true,
			ProviderName: "mock-deterministic",
			ReplyPreview: "MockProvider deterministik aktif tanpa API key eksternal.",
			Message:      "Mode simulasi deterministik siap digunakan.",
		}, nil
	}

	// Jika apiKey kosong saat menguji ulang, coba ambil key terenkripsi yang sudah tersimpan.
	effectiveKey := strings.TrimSpace(apiKey)
	if effectiveKey == "" && s.settingsRepo != nil {
		if existing, err := s.settingsRepo.Get(ctx); err == nil && existing.AIAPIKeyEnc != "" {
			if dec, decErr := s.secretBox.Decrypt(existing.AIAPIKeyEnc); decErr == nil {
				effectiveKey = dec
			}
		}
	}

	testCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	prov, err := buildLLMProvider(testCtx, pType, baseURL, model, effectiveKey)
	if err != nil {
		return &TestLLMResult{
			Connected: false,
			Message:   err.Error(),
		}, nil
	}

	resp, err := prov.Generate(
		testCtx,
		"Anda adalah asisten verifikasi koneksi. Balas singkat maksimal 5 kata.",
		[]agent.ChatMessage{{Role: "user", Content: "Balas: Koneksi Sekura OK"}},
		nil,
	)
	if err != nil {
		return &TestLLMResult{
			Connected:    false,
			ProviderName: prov.Name(),
			Message:      fmt.Sprintf("Uji koneksi gagal: %v", err),
		}, nil
	}
	preview := strings.TrimSpace(resp.Text)
	if len(preview) > 100 {
		preview = preview[:100] + "..."
	}
	return &TestLLMResult{
		Connected:    true,
		ProviderName: prov.Name(),
		ReplyPreview: preview,
		Message:      "Koneksi ke layanan AI berhasil diverifikasi.",
	}, nil
}

// CompleteSetup menjalankan onboarding pertama kali (hanya saat setup_completed == false).
func (s *SetupService) CompleteSetup(ctx context.Context, in SetupUpdateInput) (*SetupStatusResponse, error) {
	existing, err := s.settingsRepo.Get(ctx)
	if err != nil {
		return nil, err
	}
	if existing.SetupCompleted {
		return nil, ErrSetupAlreadyCompleted
	}

	if in.UseDemoPreset {
		demoCfg := repository.DefaultOrganizationSettings(true)
		demoCfg.UpdatedBy = "setup-wizard-demo"
		demoCfg.UpdatedAt = time.Now().UTC()
		if err := s.settingsRepo.Save(ctx, demoCfg); err != nil {
			return nil, err
		}
		if s.audit != nil {
			_ = s.audit.Log(ctx, nil, "system", "system", "SETUP_COMPLETED_DEMO", map[string]any{
				"org_name": demoCfg.OrgName,
			})
		}
		return s.GetStatus(ctx)
	}

	// Validasi akun CTO & Approver Cadangan (wajib berbeda demi Separation of Duties).
	if in.CTOAccount != nil || in.BackupAccount != nil {
		if in.CTOAccount == nil || in.BackupAccount == nil {
			return nil, fmt.Errorf("%w: akun CTO dan Approver Cadangan wajib diisi bersamaan", ErrSetupValidation)
		}
		ctoEmail := strings.ToLower(strings.TrimSpace(in.CTOAccount.Email))
		bakEmail := strings.ToLower(strings.TrimSpace(in.BackupAccount.Email))
		if ctoEmail == "" || bakEmail == "" {
			return nil, fmt.Errorf("%w: email CTO dan Approver Cadangan wajib diisi", ErrSetupValidation)
		}
		if ctoEmail == bakEmail {
			return nil, fmt.Errorf("%w: email CTO tidak boleh sama dengan Approver Cadangan (Separation of Duties)", ErrSetupValidation)
		}
		if len(in.CTOAccount.Password) < 6 || len(in.BackupAccount.Password) < 6 {
			return nil, fmt.Errorf("%w: kata sandi minimal 6 karakter", ErrSetupValidation)
		}

		ctoHash, err := security.HashPassword(in.CTOAccount.Password)
		if err != nil {
			return nil, err
		}
		bakHash, err := security.HashPassword(in.BackupAccount.Password)
		if err != nil {
			return nil, err
		}
		if err := s.userRepo.Create(ctx, &domain.User{
			ID:           "usr-cto-" + uuid.NewString()[:8],
			Email:        ctoEmail,
			Name:         strings.TrimSpace(in.CTOAccount.Name),
			Role:         domain.RoleCTO,
			PasswordHash: ctoHash,
			CreatedAt:    time.Now().UTC(),
		}); err != nil {
			return nil, err
		}
		if err := s.userRepo.Create(ctx, &domain.User{
			ID:           "usr-bak-" + uuid.NewString()[:8],
			Email:        bakEmail,
			Name:         strings.TrimSpace(in.BackupAccount.Name),
			Role:         domain.RoleBackupApprover,
			PasswordHash: bakHash,
			CreatedAt:    time.Now().UTC(),
		}); err != nil {
			return nil, err
		}
	}

	return s.applyAndSave(ctx, existing, in, "setup-wizard", "system", "SETUP_COMPLETED")
}

// UpdateSettings memperbarui pengaturan organisasi dan melakukan hot-reload runtime (khusus CTO / Approver Cadangan).
func (s *SetupService) UpdateSettings(ctx context.Context, actorID string, actorRole domain.UserRole, in SetupUpdateInput) (*SetupStatusResponse, error) {
	if !domain.IsApproverRole(actorRole) {
		return nil, fmt.Errorf("%w: hanya CTO atau Approver Cadangan yang boleh mengubah konfigurasi integrasi", ErrSetupForbidden)
	}
	existing, err := s.settingsRepo.Get(ctx)
	if err != nil {
		return nil, err
	}
	return s.applyAndSave(ctx, existing, in, actorID, string(actorRole), "SETUP_UPDATED")
}

func (s *SetupService) applyAndSave(
	ctx context.Context,
	existing *domain.OrganizationSettings,
	in SetupUpdateInput,
	actorID, actorRole, auditAction string,
) (*SetupStatusResponse, error) {
	next := *existing
	next.ID = "default"
	next.SetupCompleted = true
	next.UpdatedBy = actorID
	next.UpdatedAt = time.Now().UTC()

	if v := strings.TrimSpace(in.OrgName); v != "" {
		next.OrgName = v
	}
	if v := strings.TrimSpace(in.RegulatorName); v != "" {
		next.RegulatorName = v
	}
	if v := strings.TrimSpace(in.RegulatorEmail); v != "" {
		next.RegulatorEmail = v
	}
	if len(in.MonitoredTables) > 0 {
		cleanTables := make([]string, 0, len(in.MonitoredTables))
		for _, t := range in.MonitoredTables {
			if tr := strings.TrimSpace(t); tr != "" {
				cleanTables = append(cleanTables, tr)
			}
		}
		if len(cleanTables) > 0 {
			next.MonitoredTables = cleanTables
		}
	}

	// Database Target Mode & Hot-Reload
	dbMode := strings.ToLower(strings.TrimSpace(in.DBMode))
	if dbMode == "" {
		dbMode = next.DBMode
	}
	if dbMode != "builtin_sim" && dbMode != "external_postgres" {
		return nil, fmt.Errorf("%w: db_mode harus builtin_sim atau external_postgres", ErrSetupValidation)
	}
	next.DBMode = dbMode

	if dbMode == "builtin_sim" {
		next.TargetDBURLEnc = ""
		if s.simRepo != nil {
			s.simRepo.UseBuiltinSim()
		}
	} else {
		rawURL := strings.TrimSpace(in.TargetDBURL)
		if rawURL != "" {
			enc, err := s.secretBox.Encrypt(rawURL)
			if err != nil {
				return nil, err
			}
			next.TargetDBURLEnc = enc
		} else if next.TargetDBURLEnc != "" {
			dec, err := s.secretBox.Decrypt(next.TargetDBURLEnc)
			if err == nil {
				rawURL = dec
			}
		}
		if rawURL == "" {
			return nil, fmt.Errorf("%w: target_db_url wajib diisi untuk mode external_postgres", ErrSetupValidation)
		}
		if s.simRepo != nil {
			if err := s.simRepo.SwapExternalPostgres(ctx, rawURL); err != nil {
				return nil, fmt.Errorf("gagal menerapkan hot-reload target DB: %w", err)
			}
		}
	}

	// AI Provider Mode & Hot-Reload
	aiProv := strings.ToLower(strings.TrimSpace(in.AIProvider))
	if aiProv == "" {
		aiProv = next.AIProvider
	}
	if aiProv != "gemini" && aiProv != "openai_compat" && aiProv != "mock" {
		return nil, fmt.Errorf("%w: ai_provider harus gemini, openai_compat, atau mock", ErrSetupValidation)
	}
	next.AIProvider = aiProv
	next.AIBaseURL = strings.TrimSpace(in.AIBaseURL)
	if v := strings.TrimSpace(in.AIModel); v != "" {
		next.AIModel = v
	}

	effectiveKey := strings.TrimSpace(in.AIAPIKey)
	if effectiveKey != "" {
		enc, err := s.secretBox.Encrypt(effectiveKey)
		if err != nil {
			return nil, err
		}
		next.AIAPIKeyEnc = enc
	} else if next.AIAPIKeyEnc != "" {
		if dec, err := s.secretBox.Decrypt(next.AIAPIKeyEnc); err == nil {
			effectiveKey = dec
		}
	}

	if s.llmProvider != nil {
		if aiProv == "mock" {
			s.llmProvider.Swap(agent.NewMockProvider())
		} else {
			newProv, err := buildLLMProvider(ctx, aiProv, next.AIBaseURL, next.AIModel, effectiveKey)
			if err != nil {
				return nil, fmt.Errorf("%w: %v", ErrSetupValidation, err)
			}
			s.llmProvider.Swap(newProv)
		}
	}

	if err := s.settingsRepo.Save(ctx, &next); err != nil {
		return nil, err
	}

	if s.audit != nil {
		_ = s.audit.Log(ctx, nil, actorID, actorRole, auditAction, map[string]any{
			"org_name":    next.OrgName,
			"db_mode":     next.DBMode,
			"ai_provider": next.AIProvider,
			"ai_model":    next.AIModel,
		})
	}

	return s.GetStatus(ctx)
}

func buildLLMProvider(ctx context.Context, providerType, baseURL, model, apiKey string) (agent.LLMProvider, error) {
	switch providerType {
	case "gemini":
		if strings.TrimSpace(apiKey) == "" {
			return nil, errors.New("API key Gemini wajib diisi")
		}
		if strings.TrimSpace(model) == "" {
			model = "gemini-2.5-flash"
		}
		return agent.NewGeminiProvider(ctx, apiKey, model)
	case "openai_compat":
		return agent.NewOpenAICompatProvider(baseURL, apiKey, model)
	default:
		return agent.NewMockProvider(), nil
	}
}
