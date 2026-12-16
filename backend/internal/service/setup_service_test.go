package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"sekura/backend/internal/agent"
	"sekura/backend/internal/domain"
	"sekura/backend/internal/repository"
	"sekura/backend/internal/security"
)

func TestSetupServiceFirstRunSoDAndHotReload(t *testing.T) {
	ctx := context.Background()
	stores := repository.NewMemoryStores()
	// Simulasikan instalasi baru (setup_completed = false).
	_ = stores.Settings.Save(ctx, repository.DefaultOrganizationSettings(false))

	dynLLM := agent.NewDynamicProvider(agent.NewMockProvider())
	box := security.NewSecretBox("test-master-secret-key-for-unit-test")
	audit := NewAuditLogger(stores.Audit)
	svc := NewSetupService(stores.Settings, stores.Users, stores.Sim, dynLLM, box, audit)

	// 1. Menolak jika email CTO dan Approver Cadangan sama (Separation of Duties).
	_, err := svc.CompleteSetup(ctx, SetupUpdateInput{
		OrgName:    "PT Nusantara Data",
		DBMode:     "builtin_sim",
		AIProvider: "mock",
		CTOAccount: &AdminAccountInput{
			Name:     "CTO Satu",
			Email:    "sama@startup.id",
			Password: "password123",
		},
		BackupAccount: &AdminAccountInput{
			Name:     "CEO Satu",
			Email:    "sama@startup.id",
			Password: "password123",
		},
	})
	if err == nil || !errors.Is(err, ErrSetupValidation) {
		t.Fatalf("expected SoD validation error, got %v", err)
	}

	// 2. Berhasil dengan dua akun terpisah dan provider OpenAI-compatible (hot-reload).
	status, err := svc.CompleteSetup(ctx, SetupUpdateInput{
		OrgName:         "PT Nusantara Data",
		RegulatorName:   "Komdigi",
		RegulatorEmail:  "pdp@komdigi.go.id",
		MonitoredTables: []string{"customers", "invoices"},
		DBMode:          "builtin_sim",
		AIProvider:      "openai_compat",
		AIBaseURL:       "http://localhost:11434/v1",
		AIModel:         "qwen2.5:7b",
		AIAPIKey:        "sk-local-secret-9988",
		CTOAccount: &AdminAccountInput{
			Name:     "Andi CTO",
			Email:    "andi@nusantaradata.id",
			Password: "password123",
		},
		BackupAccount: &AdminAccountInput{
			Name:     "Dewi Legal",
			Email:    "dewi@nusantaradata.id",
			Password: "password123",
		},
	})
	if err != nil {
		t.Fatalf("CompleteSetup failed: %v", err)
	}
	if !status.SetupCompleted {
		t.Fatalf("expected setup_completed = true")
	}
	if status.ActiveLLMProvider != "openai-compat:qwen2.5:7b" {
		t.Fatalf("expected hot-reloaded provider openai-compat:qwen2.5:7b, got %s", status.ActiveLLMProvider)
	}
	if status.APIKeyMasked != "********9988" {
		t.Fatalf("expected masked key ********9988, got %s", status.APIKeyMasked)
	}

	// 3. CompleteSetup tidak boleh dipanggil ulang setelah selesai.
	if _, err := svc.CompleteSetup(ctx, SetupUpdateInput{OrgName: "Hack"}); !errors.Is(err, ErrSetupAlreadyCompleted) {
		t.Fatalf("expected ErrSetupAlreadyCompleted, got %v", err)
	}

	// 4. Engineer tidak boleh mengubah pengaturan lewat UpdateSettings.
	if _, err := svc.UpdateSettings(ctx, "usr-eng", domain.RoleEngineer, SetupUpdateInput{OrgName: "Nope"}); err == nil {
		t.Fatalf("expected forbidden error for engineer role")
	}

	// 5. CTO dapat hot-reload kembali ke mock.
	updated, err := svc.UpdateSettings(ctx, "usr-cto", domain.RoleCTO, SetupUpdateInput{
		DBMode:     "builtin_sim",
		AIProvider: "mock",
	})
	if err != nil {
		t.Fatalf("UpdateSettings by CTO failed: %v", err)
	}
	if !strings.Contains(updated.ActiveLLMProvider, "mock") {
		t.Fatalf("expected mock provider after hot-reload, got %s", updated.ActiveLLMProvider)
	}
}
