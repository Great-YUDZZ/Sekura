package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"sekura/backend/internal/domain"
	"sekura/backend/internal/repository"
	"sekura/backend/internal/security"
)

var (
	ErrInvalidInput = errors.New("input tidak valid")
)

// GateService enforces export permits and emergency break-glass access controls.
type GateService struct {
	permits repository.PermitRepository
	cases   repository.CaseRepository
	audit   *AuditLogger
}

// NewGateService constructs a GateService.
func NewGateService(permits repository.PermitRepository, cases repository.CaseRepository, audit *AuditLogger) *GateService {
	return &GateService{
		permits: permits,
		cases:   cases,
		audit:   audit,
	}
}

// ExportInput describes an outbound data export attempt evaluated by the gate.
type ExportInput struct {
	PermitID    string
	RequestedBy string
	ActorRole   domain.UserRole
	TableName   string
	RowCount    int
	Destination string
	SourceIP    string
}

// ExportResult captures the gate decision and any created case when blocked or break-glass.
type ExportResult struct {
	Allowed bool                  `json:"allowed"`
	Status  string                `json:"status"` // allowed, blocked, break_glass
	Reason  string                `json:"reason"`
	Request *domain.ExportRequest `json:"request"`
	Case    *domain.Case          `json:"case,omitempty"`
}

// BreakGlassInput describes an emergency break-glass export override request.
type BreakGlassInput struct {
	RequestedBy string
	ActorRole   domain.UserRole
	TableName   string
	RowCount    int
	Destination string
	SourceIP    string
	Reason      string
}

// EvaluateExport validates an export attempt against an ExportPermit.
// Valid one-time permits are marked used; invalid attempts are blocked and spawn a case.
func (s *GateService) EvaluateExport(ctx context.Context, in ExportInput) (*ExportResult, error) {
	tableName := strings.TrimSpace(in.TableName)
	destination := strings.TrimSpace(in.Destination)
	if tableName == "" || destination == "" || in.RowCount <= 0 {
		return nil, fmt.Errorf("%w: table_name, destination, dan row_count (> 0) wajib diisi", ErrInvalidInput)
	}
	if strings.TrimSpace(in.RequestedBy) == "" {
		return nil, fmt.Errorf("%w: requested_by wajib diisi", ErrInvalidInput)
	}

	now := time.Now().UTC()
	var permit *domain.ExportPermit
	var blockReason string

	if strings.TrimSpace(in.PermitID) == "" {
		blockReason = "Ekspor ditolak: permit_id tidak disertakan."
	} else {
		p, err := s.permits.GetByID(ctx, strings.TrimSpace(in.PermitID))
		if err != nil {
			blockReason = fmt.Sprintf("Ekspor ditolak: permit %s tidak ditemukan.", in.PermitID)
		} else {
			permit = p
			blockReason = validatePermitMatch(p, tableName, in.RowCount, destination, now)
		}
	}

	if blockReason == "" && permit != nil {
		if err := s.permits.MarkUsed(ctx, permit.ID, now); err != nil {
			return nil, fmt.Errorf("gagal menandai permit terpakai: %w", err)
		}
		req := &domain.ExportRequest{
			ID:          uuid.NewString(),
			PermitID:    &permit.ID,
			RequestedBy: in.RequestedBy,
			TableName:   tableName,
			RowCount:    in.RowCount,
			Destination: destination,
			SourceIP:    defaultIP(in.SourceIP),
			Status:      "allowed",
			CreatedAt:   now,
		}
		if err := s.permits.CreateExportRequest(ctx, req); err != nil {
			return nil, err
		}
		_ = s.audit.Log(ctx, nil, in.RequestedBy, string(in.ActorRole), "EXPORT_ALLOWED", map[string]any{
			"request_id":  req.ID,
			"permit_id":   permit.ID,
			"table_name":  tableName,
			"row_count":   in.RowCount,
			"destination": destination,
		})
		return &ExportResult{
			Allowed: true,
			Status:  "allowed",
			Reason:  "Izin ekspor valid dan telah digunakan.",
			Request: req,
		}, nil
	}

	priority := "high"
	if in.RowCount > 1000 {
		priority = "critical"
	}

	c := &domain.Case{
		ID:             uuid.NewString(),
		Title:          fmt.Sprintf("Ekspor Diblokir: %s (%d baris)", tableName, in.RowCount),
		Source:         "export_gate",
		State:          domain.StateDugaan,
		Priority:       priority,
		InvolvedUserID: in.RequestedBy,
		AssignedRole:   domain.RoleCTO,
		Summary:        blockReason,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := s.cases.Create(ctx, c); err != nil {
		return nil, err
	}

	evPayload, _ := json.Marshal(map[string]any{
		"table_name":  tableName,
		"row_count":   in.RowCount,
		"destination": destination,
		"source_ip":   defaultIP(in.SourceIP),
		"permit_id":   in.PermitID,
		"reason":      blockReason,
	})
	ev := &domain.Evidence{
		ID:          uuid.NewString(),
		CaseID:      c.ID,
		Kind:        "gate_alert",
		Filename:    "export-gate-alert.json",
		ContentHash: security.SHA256Hex(evPayload),
		Headers:     []string{"table_name", "row_count", "destination", "source_ip", "reason"},
		CreatedAt:   now,
	}
	if err := s.cases.CreateEvidence(ctx, ev); err != nil {
		return nil, err
	}

	var permitPtr *string
	if strings.TrimSpace(in.PermitID) != "" {
		pid := strings.TrimSpace(in.PermitID)
		permitPtr = &pid
	}

	req := &domain.ExportRequest{
		ID:          uuid.NewString(),
		PermitID:    permitPtr,
		RequestedBy: in.RequestedBy,
		TableName:   tableName,
		RowCount:    in.RowCount,
		Destination: destination,
		SourceIP:    defaultIP(in.SourceIP),
		Status:      "blocked",
		CaseID:      &c.ID,
		CreatedAt:   now,
	}
	if err := s.permits.CreateExportRequest(ctx, req); err != nil {
		return nil, err
	}

	_ = s.audit.Log(ctx, &c.ID, in.RequestedBy, string(in.ActorRole), "EXPORT_BLOCKED", map[string]any{
		"request_id":  req.ID,
		"permit_id":   in.PermitID,
		"table_name":  tableName,
		"row_count":   in.RowCount,
		"destination": destination,
		"reason":      blockReason,
	})

	return &ExportResult{
		Allowed: false,
		Status:  "blocked",
		Reason:  blockReason,
		Request: req,
		Case:    c,
	}, nil
}

// TriggerBreakGlass permits emergency export with mandatory >= 20 character justification,
// spawns a critical case, and logs BREAK_GLASS_INVOKED.
func (s *GateService) TriggerBreakGlass(ctx context.Context, in BreakGlassInput) (*ExportResult, error) {
	tableName := strings.TrimSpace(in.TableName)
	destination := strings.TrimSpace(in.Destination)
	reason := strings.TrimSpace(in.Reason)
	if tableName == "" || destination == "" || in.RowCount <= 0 {
		return nil, fmt.Errorf("%w: table_name, destination, dan row_count (> 0) wajib diisi", ErrInvalidInput)
	}
	if len(reason) < 20 {
		return nil, fmt.Errorf("%w: alasan break-glass wajib minimal 20 karakter", ErrInvalidInput)
	}
	if strings.TrimSpace(in.RequestedBy) == "" {
		return nil, fmt.Errorf("%w: requested_by wajib diisi", ErrInvalidInput)
	}

	now := time.Now().UTC()
	c := &domain.Case{
		ID:             uuid.NewString(),
		Title:          fmt.Sprintf("Break-Glass Darurat: %s (%d baris)", tableName, in.RowCount),
		Source:         "break_glass",
		State:          domain.StateDugaan,
		Priority:       "critical",
		InvolvedUserID: in.RequestedBy,
		AssignedRole:   domain.RoleCTO,
		Summary:        fmt.Sprintf("Ekspor darurat break-glass ke %s dengan alasan: %s", destination, reason),
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := s.cases.Create(ctx, c); err != nil {
		return nil, err
	}

	evPayload, _ := json.Marshal(map[string]any{
		"table_name":         tableName,
		"row_count":          in.RowCount,
		"destination":        destination,
		"source_ip":          defaultIP(in.SourceIP),
		"break_glass_reason": reason,
	})
	ev := &domain.Evidence{
		ID:          uuid.NewString(),
		CaseID:      c.ID,
		Kind:        "gate_alert",
		Filename:    "break-glass-alert.json",
		ContentHash: security.SHA256Hex(evPayload),
		Headers:     []string{"table_name", "row_count", "destination", "source_ip", "break_glass_reason"},
		CreatedAt:   now,
	}
	if err := s.cases.CreateEvidence(ctx, ev); err != nil {
		return nil, err
	}

	req := &domain.ExportRequest{
		ID:               uuid.NewString(),
		RequestedBy:      in.RequestedBy,
		TableName:        tableName,
		RowCount:         in.RowCount,
		Destination:      destination,
		SourceIP:         defaultIP(in.SourceIP),
		Status:           "break_glass",
		IsBreakGlass:     true,
		BreakGlassReason: reason,
		CaseID:           &c.ID,
		CreatedAt:        now,
	}
	if err := s.permits.CreateExportRequest(ctx, req); err != nil {
		return nil, err
	}

	_ = s.audit.Log(ctx, &c.ID, in.RequestedBy, string(in.ActorRole), "BREAK_GLASS_INVOKED", map[string]any{
		"request_id":  req.ID,
		"table_name":  tableName,
		"row_count":   in.RowCount,
		"destination": destination,
		"reason":      reason,
	})

	return &ExportResult{
		Allowed: true,
		Status:  "break_glass",
		Reason:  reason,
		Request: req,
		Case:    c,
	}, nil
}

// ListPermits returns all configured export permits.
func (s *GateService) ListPermits(ctx context.Context) ([]domain.ExportPermit, error) {
	return s.permits.List(ctx)
}

// CreatePermit issues a new one-time ExportPermit (restricted to approver roles at handler level).
func (s *GateService) CreatePermit(ctx context.Context, issuedBy, actorRole, tableName, destination string, maxRows int, validHours int) (*domain.ExportPermit, error) {
	tableName = strings.TrimSpace(tableName)
	destination = strings.TrimSpace(destination)
	if tableName == "" || destination == "" || maxRows <= 0 {
		return nil, fmt.Errorf("%w: table_name, destination, dan max_rows (> 0) wajib diisi", ErrInvalidInput)
	}
	if validHours <= 0 {
		validHours = 24
	}
	now := time.Now().UTC()
	p := &domain.ExportPermit{
		ID:          "prm-" + uuid.NewString()[:8],
		TableName:   tableName,
		MaxRows:     maxRows,
		Destination: destination,
		IssuedBy:    issuedBy,
		ValidUntil:  now.Add(time.Duration(validHours) * time.Hour),
		CreatedAt:   now,
	}
	if err := s.permits.Create(ctx, p); err != nil {
		return nil, err
	}
	_ = s.audit.Log(ctx, nil, issuedBy, actorRole, "PERMIT_CREATED", map[string]any{
		"permit_id":   p.ID,
		"table_name":  p.TableName,
		"max_rows":    p.MaxRows,
		"destination": p.Destination,
		"valid_until": p.ValidUntil,
	})
	return p, nil
}

func validatePermitMatch(p *domain.ExportPermit, tableName string, rowCount int, destination string, now time.Time) string {
	if p.UsedAt != nil {
		return fmt.Sprintf("Ekspor ditolak: permit %s sudah pernah digunakan pada %s.", p.ID, p.UsedAt.Format(time.RFC3339))
	}
	if !p.ValidUntil.After(now) {
		return fmt.Sprintf("Ekspor ditolak: permit %s telah kedaluwarsa pada %s.", p.ID, p.ValidUntil.Format(time.RFC3339))
	}
	if !strings.EqualFold(p.TableName, tableName) {
		return fmt.Sprintf("Ekspor ditolak: tabel %s tidak sesuai permit (%s).", tableName, p.TableName)
	}
	if !strings.EqualFold(p.Destination, destination) {
		return fmt.Sprintf("Ekspor ditolak: tujuan %s tidak sesuai permit (%s).", destination, p.Destination)
	}
	if rowCount > p.MaxRows {
		return fmt.Sprintf("Ekspor ditolak: jumlah baris %d melebihi batas permit %d.", rowCount, p.MaxRows)
	}
	return ""
}

func defaultIP(ip string) string {
	trimmed := strings.TrimSpace(ip)
	if trimmed == "" {
		return "127.0.0.1"
	}
	return trimmed
}
