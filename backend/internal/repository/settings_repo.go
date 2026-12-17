package repository

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"sekura/backend/internal/domain"
)

// Create menyimpan atau memperbarui user baru (digunakan oleh Setup Wizard).
func (r *pgUserRepo) Create(ctx context.Context, u *domain.User) error {
	const q = `
		INSERT INTO sekura_app.users (id, email, name, role, password_hash, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (email) DO UPDATE SET
			name = EXCLUDED.name,
			role = EXCLUDED.role,
			password_hash = EXCLUDED.password_hash`
	createdAt := u.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	_, err := r.pool.Exec(ctx, q,
		u.ID,
		strings.ToLower(strings.TrimSpace(u.Email)),
		strings.TrimSpace(u.Name),
		string(u.Role),
		u.PasswordHash,
		createdAt,
	)
	return err
}

// pgSettingsRepo menyimpan dan membaca konfigurasi organisasi dari sekura_app.organization_settings.
type pgSettingsRepo struct {
	pool *pgxpool.Pool
}

func (r *pgSettingsRepo) Get(ctx context.Context) (*domain.OrganizationSettings, error) {
	const q = `
		SELECT id, org_name, regulator_name, regulator_email, monitored_tables,
		       db_mode, target_db_url_enc, ai_provider, ai_base_url, ai_model,
		       ai_api_key_enc, setup_completed, updated_by, updated_at
		FROM sekura_app.organization_settings
		WHERE id = 'default'
		LIMIT 1`
	var s domain.OrganizationSettings
	err := r.pool.QueryRow(ctx, q).Scan(
		&s.ID,
		&s.OrgName,
		&s.RegulatorName,
		&s.RegulatorEmail,
		&s.MonitoredTables,
		&s.DBMode,
		&s.TargetDBURLEnc,
		&s.AIProvider,
		&s.AIBaseURL,
		&s.AIModel,
		&s.AIAPIKeyEnc,
		&s.SetupCompleted,
		&s.UpdatedBy,
		&s.UpdatedAt,
	)
	if err != nil {
		if mapPGError(err) == ErrNotFound {
			return DefaultOrganizationSettings(false), nil
		}
		return nil, err
	}
	return &s, nil
}

func (r *pgSettingsRepo) Save(ctx context.Context, s *domain.OrganizationSettings) error {
	const q = `
		INSERT INTO sekura_app.organization_settings (
			id, org_name, regulator_name, regulator_email, monitored_tables,
			db_mode, target_db_url_enc, ai_provider, ai_base_url, ai_model,
			ai_api_key_enc, setup_completed, updated_by, updated_at
		) VALUES (
			'default', $1, $2, $3, $4,
			$5, $6, $7, $8, $9,
			$10, $11, $12, $13
		)
		ON CONFLICT (id) DO UPDATE SET
			org_name = EXCLUDED.org_name,
			regulator_name = EXCLUDED.regulator_name,
			regulator_email = EXCLUDED.regulator_email,
			monitored_tables = EXCLUDED.monitored_tables,
			db_mode = EXCLUDED.db_mode,
			target_db_url_enc = EXCLUDED.target_db_url_enc,
			ai_provider = EXCLUDED.ai_provider,
			ai_base_url = EXCLUDED.ai_base_url,
			ai_model = EXCLUDED.ai_model,
			ai_api_key_enc = EXCLUDED.ai_api_key_enc,
			setup_completed = EXCLUDED.setup_completed,
			updated_by = EXCLUDED.updated_by,
			updated_at = EXCLUDED.updated_at`
	updatedAt := s.UpdatedAt
	if updatedAt.IsZero() {
		updatedAt = time.Now().UTC()
	}
	_, err := r.pool.Exec(ctx, q,
		s.OrgName,
		s.RegulatorName,
		s.RegulatorEmail,
		s.MonitoredTables,
		s.DBMode,
		s.TargetDBURLEnc,
		s.AIProvider,
		s.AIBaseURL,
		s.AIModel,
		s.AIAPIKeyEnc,
		s.SetupCompleted,
		s.UpdatedBy,
		updatedAt,
	)
	return err
}

// DefaultOrganizationSettings mengembalikan konfigurasi bawaan yang aman.
func DefaultOrganizationSettings(setupCompleted bool) *domain.OrganizationSettings {
	return &domain.OrganizationSettings{
		ID:              "default",
		OrgName:         "Sekura Demo Startup",
		RegulatorName:   "Komdigi - Pengawas Pelindungan Data Pribadi",
		RegulatorEmail:  "pdp-pengawasan@komdigi.go.id",
		MonitoredTables: []string{"customers", "transactions"},
		DBMode:          "builtin_sim",
		AIProvider:      "mock",
		AIModel:         "gemini-2.5-flash",
		SetupCompleted:  setupCompleted,
		UpdatedBy:       "system",
		UpdatedAt:       time.Now().UTC(),
	}
}

// DynamicSimRepository membungkus SimRepository agar target DB read-only dapat di-hot-reload di runtime.
type DynamicSimRepository struct {
	mu       sync.RWMutex
	current  SimRepository
	fallback SimRepository
	cleanup  func()
}

func NewDynamicSimRepository(initial SimRepository) *DynamicSimRepository {
	return &DynamicSimRepository{
		current:  initial,
		fallback: initial,
	}
}

func (d *DynamicSimRepository) SwapExternalPostgres(ctx context.Context, dbURL string) error {
	cfg, err := pgxpool.ParseConfig(dbURL)
	if err != nil {
		return err
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return err
	}

	d.mu.Lock()
	oldCleanup := d.cleanup
	d.current = &pgSimRepo{pool: pool}
	d.cleanup = pool.Close
	d.mu.Unlock()

	if oldCleanup != nil {
		oldCleanup()
	}
	return nil
}

func (d *DynamicSimRepository) UseBuiltinSim() {
	d.mu.Lock()
	oldCleanup := d.cleanup
	d.current = d.fallback
	d.cleanup = nil
	d.mu.Unlock()

	if oldCleanup != nil {
		oldCleanup()
	}
}

func (d *DynamicSimRepository) ListAccessLogsByUser(ctx context.Context, userID string, since time.Time) ([]domain.SimAccessLog, error) {
	d.mu.RLock()
	repo := d.current
	d.mu.RUnlock()
	return repo.ListAccessLogsByUser(ctx, userID, since)
}

func (d *DynamicSimRepository) MatchCustomersByEmailsOrNIKs(ctx context.Context, emails []string, niks []string, phones []string) ([]string, []string, int, error) {
	d.mu.RLock()
	repo := d.current
	d.mu.RUnlock()
	return repo.MatchCustomersByEmailsOrNIKs(ctx, emails, niks, phones)
}

func (d *DynamicSimRepository) ListCanaryNames(ctx context.Context, limit int) ([]string, error) {
	d.mu.RLock()
	repo := d.current
	d.mu.RUnlock()
	return repo.ListCanaryNames(ctx, limit)
}
