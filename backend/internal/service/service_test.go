package service

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"sekura/backend/internal/domain"
	"sekura/backend/internal/repository"
	"sekura/backend/internal/security"
)

func setupServices() (*repository.Stores, *AuditLogger, *GateService, *ReportService, *HITLService, *DispatcherService) {
	stores := repository.NewMemoryStores()
	audit := NewAuditLogger(stores.Audit)
	gate := NewGateService(stores.Permits, stores.Cases, audit)
	report := NewReportService(stores.Cases, audit)
	hitl := NewHITLService(stores.Cases, stores.Drafts, audit)
	disp := NewDispatcherService(stores.Cases, stores.Drafts, audit)
	return stores, audit, gate, report, hitl, disp
}

func TestGateService_PermitAndBlocked(t *testing.T) {
	ctx := context.Background()
	_, audit, gate, _, _, _ := setupServices()

	// Valid seed permit prm-valid-001: table=target_sim.customers, max_rows=100, dest=analytics-bucket-internal
	res, err := gate.EvaluateExport(ctx, ExportInput{
		PermitID:    "prm-valid-001",
		RequestedBy: "usr-eng-001",
		ActorRole:   domain.RoleEngineer,
		TableName:   "target_sim.customers",
		RowCount:    50,
		Destination: "analytics-bucket-internal",
		SourceIP:    "10.20.2.45",
	})
	if err != nil {
		t.Fatalf("unexpected error on valid permit: %v", err)
	}
	if !res.Allowed || res.Status != "allowed" {
		t.Fatalf("expected export allowed, got allowed=%v status=%s reason=%s", res.Allowed, res.Status, res.Reason)
	}

	// Reusing the same one-time permit must be blocked and create a case.
	res2, err := gate.EvaluateExport(ctx, ExportInput{
		PermitID:    "prm-valid-001",
		RequestedBy: "usr-eng-001",
		ActorRole:   domain.RoleEngineer,
		TableName:   "target_sim.customers",
		RowCount:    50,
		Destination: "analytics-bucket-internal",
		SourceIP:    "10.20.2.45",
	})
	if err != nil {
		t.Fatalf("unexpected error on reused permit: %v", err)
	}
	if res2.Allowed || res2.Status != "blocked" || res2.Case == nil {
		t.Fatalf("expected reused permit to be blocked with case, got %+v", res2)
	}
	if res2.Case.State != domain.StateDugaan {
		t.Fatalf("expected blocked case state dugaan, got %s", res2.Case.State)
	}

	valid, idx, reason, count, err := audit.VerifyChain(ctx)
	if err != nil || !valid || count < 2 {
		t.Fatalf("expected valid audit chain, got valid=%v idx=%d reason=%s count=%d err=%v", valid, idx, reason, count, err)
	}
}

func TestGateService_BreakGlass(t *testing.T) {
	ctx := context.Background()
	stores, _, gate, _, _, _ := setupServices()

	_, err := gate.TriggerBreakGlass(ctx, BreakGlassInput{
		RequestedBy: "usr-eng-001",
		ActorRole:   domain.RoleEngineer,
		TableName:   "target_sim.customers",
		RowCount:    500,
		Destination: "emergency-dr",
		Reason:      "terlalu pendek",
	})
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for short break-glass reason, got %v", err)
	}

	res, err := gate.TriggerBreakGlass(ctx, BreakGlassInput{
		RequestedBy: "usr-eng-001",
		ActorRole:   domain.RoleEngineer,
		TableName:   "target_sim.customers",
		RowCount:    500,
		Destination: "emergency-dr",
		Reason:      "Pemulihan insiden produksi darurat sesuai tiket INC-2026-099",
	})
	if err != nil {
		t.Fatalf("unexpected error on valid break-glass: %v", err)
	}
	if !res.Allowed || res.Status != "break_glass" || res.Case == nil || res.Case.Priority != "critical" {
		t.Fatalf("expected break-glass critical case, got %+v", res)
	}

	events, err := stores.Audit.List(ctx, &res.Case.ID)
	if err != nil || len(events) == 0 || events[0].Action != "BREAK_GLASS_INVOKED" {
		t.Fatalf("expected BREAK_GLASS_INVOKED audit event, got %+v err=%v", events, err)
	}
}

func TestReportService_DeduplicationAndValidation(t *testing.T) {
	ctx := context.Background()
	_, _, _, reportSvc, _, _ := setupServices()

	csvPayload := []byte("full_name,email,nik\nAdi Pratama,adi.pratama1@nasabah.demo.id,3171010175000001\n")

	r1, err := reportSvc.SubmitManualReport(ctx, ManualReportInput{
		ReporterID:   "usr-eng-001",
		ActorRole:    domain.RoleEngineer,
		SourceType:   "whistleblower",
		DiscoveredAt: time.Now().UTC(),
		Description:  "Temuan tautan bocor di forum publik",
		Filename:     "leak.csv",
		FileBytes:    csvPayload,
	})
	if err != nil {
		t.Fatalf("unexpected error on first manual report: %v", err)
	}
	if r1.Deduplicated || r1.Case == nil || r1.Evidence == nil {
		t.Fatalf("expected new case and evidence, got %+v", r1)
	}
	if strings.Contains(r1.Evidence.RawPreview, "adi.pratama1@nasabah.demo.id") {
		t.Fatalf("raw PII leaked into Evidence.RawPreview: %s", r1.Evidence.RawPreview)
	}

	// Second report with identical leaked CSV within 24h must deduplicate into r1.Case.ID.
	r2, err := reportSvc.SubmitManualReport(ctx, ManualReportInput{
		ReporterID:   "usr-cto-001",
		ActorRole:    domain.RoleCTO,
		SourceType:   "external_finding",
		DiscoveredAt: time.Now().UTC(),
		Description:  "Laporan duplikat dari sumber lain",
		Filename:     "leak_copy.csv",
		FileBytes:    csvPayload,
	})
	if err != nil {
		t.Fatalf("unexpected error on second manual report: %v", err)
	}
	if !r2.Deduplicated || r2.Case.ID != r1.Case.ID {
		t.Fatalf("expected deduplication into case %s, got dedup=%v case=%s", r1.Case.ID, r2.Deduplicated, r2.Case.ID)
	}

	// Reject oversized (>5MB) file
	tooBig := bytes.Repeat([]byte("a"), MaxManualReportBytes+1)
	_, err = reportSvc.SubmitManualReport(ctx, ManualReportInput{
		ReporterID:  "usr-eng-001",
		ActorRole:   domain.RoleEngineer,
		Description: "File terlalu besar",
		Filename:    "big.csv",
		FileBytes:   tooBig,
	})
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for >5MB upload, got %v", err)
	}
}

func TestHITLService_SeparationOfDutiesAnd72hDeadline(t *testing.T) {
	ctx := context.Background()
	stores, _, gate, _, hitl, _ := setupServices()

	// CTO triggers blocked export -> InvolvedUserID = usr-cto-001
	res, err := gate.EvaluateExport(ctx, ExportInput{
		PermitID:    "missing-permit",
		RequestedBy: "usr-cto-001",
		ActorRole:   domain.RoleCTO,
		TableName:   "target_sim.customers",
		RowCount:    200,
		Destination: "external-s3",
	})
	if err != nil || res.Case == nil {
		t.Fatalf("expected blocked case creation, got err=%v", err)
	}

	// Advance state dugaan -> investigasi -> menunggu_keputusan
	c := res.Case
	c.State = domain.StateMenungguKeputusan
	if err := stores.Cases.Update(ctx, c); err != nil {
		t.Fatalf("failed to update case state: %v", err)
	}

	// CTO cannot decide their own case (SoD violation)
	_, err = hitl.DecideCase(ctx, c.ID, "usr-cto-001", domain.RoleCTO, "insiden", "Self decision")
	if !errors.Is(err, domain.ErrSeparationOfDuties) {
		t.Fatalf("expected ErrSeparationOfDuties when CTO decides own case, got %v", err)
	}

	// Engineer cannot decide (unauthorized role)
	_, err = hitl.DecideCase(ctx, c.ID, "usr-eng-001", domain.RoleEngineer, "insiden", "Engineer decision")
	if !errors.Is(err, domain.ErrUnauthorizedRole) {
		t.Fatalf("expected ErrUnauthorizedRole for engineer, got %v", err)
	}

	// Backup Approver decides insiden -> sets KnownAt and 72h DeadlineAt
	decided, err := hitl.DecideCase(ctx, c.ID, "usr-ceo-001", domain.RoleBackupApprover, "insiden", "Terkonfirmasi kebocoran")
	if err != nil {
		t.Fatalf("expected BackupApprover decision to succeed, got %v", err)
	}
	if decided.KnownAt == nil || decided.DeadlineAt == nil {
		t.Fatalf("expected KnownAt and DeadlineAt to be populated")
	}
	if diff := decided.DeadlineAt.Sub(*decided.KnownAt); diff != 72*time.Hour {
		t.Fatalf("expected 72h deadline diff, got %v", diff)
	}

	// Create draft, then verify CTO still cannot approve own case
	draft, err := hitl.CreateDraft(ctx, c.ID, "usr-ceo-001", domain.RoleBackupApprover, "regulator", "pengawasan@komdigi.go.id", "Notifikasi Insiden", "Isi notifikasi resmi", []string{"ev-1"})
	if err != nil {
		t.Fatalf("failed to create draft: %v", err)
	}
	_, _, err = hitl.ApproveOrRejectDraft(ctx, draft.ID, "usr-cto-001", domain.RoleCTO, true, "Self approve")
	if !errors.Is(err, domain.ErrSeparationOfDuties) {
		t.Fatalf("expected ErrSeparationOfDuties on draft approval, got %v", err)
	}
}

func TestDispatcher_HashMismatchRejectionAndSuccess(t *testing.T) {
	ctx := context.Background()
	stores, audit, gate, _, hitl, disp := setupServices()

	// Engineer triggers blocked export -> InvolvedUserID = usr-eng-001
	res, err := gate.EvaluateExport(ctx, ExportInput{
		PermitID:    "missing-permit",
		RequestedBy: "usr-eng-001",
		ActorRole:   domain.RoleEngineer,
		TableName:   "target_sim.customers",
		RowCount:    120,
		Destination: "external-bucket",
	})
	if err != nil || res.Case == nil {
		t.Fatalf("failed to create blocked case: %v", err)
	}

	c := res.Case
	c.State = domain.StateMenungguKeputusan
	_ = stores.Cases.Update(ctx, c)

	_, err = hitl.DecideCase(ctx, c.ID, "usr-cto-001", domain.RoleCTO, "insiden", "Insiden terkonfirmasi")
	if err != nil {
		t.Fatalf("DecideCase failed: %v", err)
	}

	draft, err := hitl.CreateDraft(ctx, c.ID, "usr-cto-001", domain.RoleCTO, "regulator", "pengawasan@komdigi.go.id", "Subjek Awal", "Isi awal", nil)
	if err != nil {
		t.Fatalf("CreateDraft failed: %v", err)
	}

	approvedDraft, approval, err := hitl.ApproveOrRejectDraft(ctx, draft.ID, "usr-cto-001", domain.RoleCTO, true, "Disetujui CTO")
	if err != nil {
		t.Fatalf("ApproveOrRejectDraft failed: %v", err)
	}

	// Empty or forged hitl_token MUST be rejected before dispatch!
	if _, err := disp.DispatchNotice(ctx, approvedDraft.ID, "", "usr-cto-001", domain.RoleCTO); !errors.Is(err, ErrInvalidHITLToken) {
		t.Fatalf("expected ErrInvalidHITLToken for empty token, got %v", err)
	}
	if _, err := disp.DispatchNotice(ctx, approvedDraft.ID, "token-asal-palsu", "usr-cto-001", domain.RoleCTO); !errors.Is(err, ErrInvalidHITLToken) {
		t.Fatalf("expected ErrInvalidHITLToken for forged token, got %v", err)
	}

	// Tamper draft body without updating hash -> Dispatcher MUST reject!
	tampered := *approvedDraft
	tampered.BodyMarkdown = "Isi yang dimanipulasi setelah approval"
	if err := stores.Drafts.Update(ctx, &tampered); err != nil {
		t.Fatalf("failed to update tampered draft: %v", err)
	}

	_, err = disp.DispatchNotice(ctx, approvedDraft.ID, approval.ID, "usr-cto-001", domain.RoleCTO)
	if !errors.Is(err, ErrDraftHashMismatch) {
		t.Fatalf("expected ErrDraftHashMismatch when draft tampered after approval, got %v", err)
	}

	// Restore original approved body & verify dispatch succeeds + PDF renders
	if err := stores.Drafts.Update(ctx, approvedDraft); err != nil {
		t.Fatalf("failed to restore draft: %v", err)
	}
	dispatched, err := disp.DispatchNotice(ctx, approvedDraft.ID, approval.ID, "usr-cto-001", domain.RoleCTO)
	if err != nil {
		t.Fatalf("expected dispatch to succeed, got %v", err)
	}
	if dispatched.ContentHash != security.ComputeDraftHash(approvedDraft.RecipientType, approvedDraft.RecipientAddr, approvedDraft.Subject, approvedDraft.BodyMarkdown) {
		t.Fatalf("dispatched hash mismatch")
	}

	updatedCase, _ := stores.Cases.GetByID(ctx, c.ID)
	if updatedCase.State != domain.StateTerkirim {
		t.Fatalf("expected case state terkirim, got %s", updatedCase.State)
	}

	pdfBytes, err := GenerateNoticePDF(approvedDraft, updatedCase)
	if err != nil || !bytes.HasPrefix(pdfBytes, []byte("%PDF-")) {
		t.Fatalf("expected valid PDF output, got err=%v len=%d", err, len(pdfBytes))
	}

	valid, idx, reason, _, err := audit.VerifyChain(ctx)
	if err != nil || !valid {
		t.Fatalf("expected intact audit chain, got valid=%v idx=%d reason=%s err=%v", valid, idx, reason, err)
	}
}
