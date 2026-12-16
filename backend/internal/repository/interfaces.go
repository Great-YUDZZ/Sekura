package repository

import (
	"context"
	"time"

	"sekura/backend/internal/domain"
)

type UserRepository interface {
	Create(ctx context.Context, u *domain.User) error
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	GetByID(ctx context.Context, id string) (*domain.User, error)
	GetByRole(ctx context.Context, role domain.UserRole) (*domain.User, error)
	List(ctx context.Context) ([]domain.User, error)
}

type PermitRepository interface {
	Create(ctx context.Context, p *domain.ExportPermit) error
	GetByID(ctx context.Context, id string) (*domain.ExportPermit, error)
	List(ctx context.Context) ([]domain.ExportPermit, error)
	MarkUsed(ctx context.Context, id string, usedAt time.Time) error
	CreateExportRequest(ctx context.Context, req *domain.ExportRequest) error
	GetLatestExportRequestByCase(ctx context.Context, caseID string) (*domain.ExportRequest, error)
}

type CaseRepository interface {
	Create(ctx context.Context, c *domain.Case) error
	GetByID(ctx context.Context, id string) (*domain.Case, error)
	List(ctx context.Context) ([]domain.Case, error)
	Update(ctx context.Context, c *domain.Case) error
	CreateManualReport(ctx context.Context, r *domain.ManualReport) error
	FindActiveCaseByFingerprint(ctx context.Context, fingerprint string, since time.Time) (*domain.Case, error)
	ListManualReportsByCase(ctx context.Context, caseID string) ([]domain.ManualReport, error)
	CreateEvidence(ctx context.Context, e *domain.Evidence) error
	GetEvidenceByID(ctx context.Context, id string) (*domain.Evidence, error)
	ListEvidencesByCase(ctx context.Context, caseID string) ([]domain.Evidence, error)
	SaveMatchResult(ctx context.Context, m *domain.MatchResult) error
	GetMatchResultByID(ctx context.Context, id string) (*domain.MatchResult, error)
	ListMatchResultsByCase(ctx context.Context, caseID string) ([]domain.MatchResult, error)
	AppendAgentTrace(ctx context.Context, t *domain.AgentTrace) error
	ListAgentTracesByCase(ctx context.Context, caseID string) ([]domain.AgentTrace, error)
}

type DraftRepository interface {
	Create(ctx context.Context, d *domain.NoticeDraft) error
	GetByID(ctx context.Context, id string) (*domain.NoticeDraft, error)
	ListByCase(ctx context.Context, caseID string) ([]domain.NoticeDraft, error)
	Update(ctx context.Context, d *domain.NoticeDraft) error
	CreateApproval(ctx context.Context, a *domain.Approval) error
	ListApprovalsByDraft(ctx context.Context, draftID string) ([]domain.Approval, error)
	CreateDispatchedNotice(ctx context.Context, n *domain.DispatchedNotice) error
	ListDispatchedNotices(ctx context.Context) ([]domain.DispatchedNotice, error)
}

type AuditRepository interface {
	Append(ctx context.Context, e *domain.AuditEvent) error
	List(ctx context.Context, caseID *string) ([]domain.AuditEvent, error)
	GetLastHash(ctx context.Context) (string, error)
}

type SimRepository interface {
	ListAccessLogsByUser(ctx context.Context, userID string, since time.Time) ([]domain.SimAccessLog, error)
	MatchCustomersByEmailsOrNIKs(ctx context.Context, emails []string, niks []string, phones []string) (matchedCustomerIDs []string, matchedCols []string, totalRows int, err error)
	ListCanaryNames(ctx context.Context, limit int) ([]string, error)
}

type SettingsRepository interface {
	Get(ctx context.Context) (*domain.OrganizationSettings, error)
	Save(ctx context.Context, s *domain.OrganizationSettings) error
}

type Stores struct {
	Users    UserRepository
	Permits  PermitRepository
	Cases    CaseRepository
	Drafts   DraftRepository
	Audit    AuditRepository
	Sim      SimRepository
	Settings SettingsRepository
}
