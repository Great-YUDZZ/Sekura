package service

import (
	"context"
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
	ErrDraftHashMismatch = errors.New("content_hash draf tidak cocok dengan isi atau approval")
)

// HITLService implements Human-in-the-Loop gates (HITL 1 decision & HITL 2 draft approval).
type HITLService struct {
	cases  repository.CaseRepository
	drafts repository.DraftRepository
	audit  *AuditLogger
}

// NewHITLService constructs an HITLService.
func NewHITLService(cases repository.CaseRepository, drafts repository.DraftRepository, audit *AuditLogger) *HITLService {
	return &HITLService{
		cases:  cases,
		drafts: drafts,
		audit:  audit,
	}
}

// DecideCase executes HITL 1 human classification:
// sah, nyaris_bocor, insiden, or selidiki_lagi (which transitions back to investigasi).
// When decision is insiden, sets known_at = now and deadline_at = known_at + 72h.
func (s *HITLService) DecideCase(ctx context.Context, caseID, actorID string, actorRole domain.UserRole, decision string, reason string) (*domain.Case, error) {
	c, err := s.cases.GetByID(ctx, caseID)
	if err != nil {
		return nil, err
	}

	if err := domain.CheckSeparationOfDuties(actorID, actorRole, c.InvolvedUserID); err != nil {
		return nil, err
	}

	var targetState domain.CaseState
	switch strings.ToLower(strings.TrimSpace(decision)) {
	case string(domain.StateSah):
		targetState = domain.StateSah
	case string(domain.StateNyarisBocor):
		targetState = domain.StateNyarisBocor
	case string(domain.StateInsiden):
		targetState = domain.StateInsiden
	case "selidiki_lagi", string(domain.StateInvestigasi):
		targetState = domain.StateInvestigasi
	default:
		return nil, fmt.Errorf("%w: keputusan '%s' tidak dikenali (gunakan sah, nyaris_bocor, insiden, atau selidiki_lagi)", ErrInvalidInput, decision)
	}

	if err := domain.ValidateTransition(c.State, targetState); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	c.State = targetState
	c.UpdatedAt = now
	if targetState == domain.StateInsiden {
		deadline := now.Add(72 * time.Hour)
		c.KnownAt = &now
		c.DeadlineAt = &deadline
		c.Priority = "critical"
	}

	if err := s.cases.Update(ctx, c); err != nil {
		return nil, err
	}

	_ = s.audit.Log(ctx, &c.ID, actorID, string(actorRole), "HITL_DECISION", map[string]any{
		"decision":    decision,
		"target_state": string(targetState),
		"reason":      strings.TrimSpace(reason),
		"known_at":    c.KnownAt,
		"deadline_at": c.DeadlineAt,
	})

	return c, nil
}

// CreateDraft creates a new NoticeDraft version for a confirmed incident case.
func (s *HITLService) CreateDraft(
	ctx context.Context,
	caseID, actorID string,
	actorRole domain.UserRole,
	recipientType, recipientAddr, subject, bodyMarkdown string,
	evidenceRefs []string,
) (*domain.NoticeDraft, error) {
	c, err := s.cases.GetByID(ctx, caseID)
	if err != nil {
		return nil, err
	}
	if !domain.IsApproverRole(actorRole) {
		return nil, fmt.Errorf("%w: role %s tidak berwenang menyusun draf resmi", domain.ErrUnauthorizedRole, actorRole)
	}
	if err := validateDraftFields(recipientType, recipientAddr, subject, bodyMarkdown); err != nil {
		return nil, err
	}

	if c.State != domain.StateDrafDisusun {
		if err := domain.ValidateTransition(c.State, domain.StateDrafDisusun); err != nil {
			return nil, err
		}
		c.State = domain.StateDrafDisusun
		c.UpdatedAt = time.Now().UTC()
		if err := s.cases.Update(ctx, c); err != nil {
			return nil, err
		}
	}

	existing, err := s.drafts.ListByCase(ctx, caseID)
	if err != nil {
		return nil, err
	}
	nextVersion := nextDraftVersion(existing)
	contentHash := security.ComputeDraftHash(recipientType, recipientAddr, subject, bodyMarkdown)
	now := time.Now().UTC()

	draft := &domain.NoticeDraft{
		ID:            uuid.NewString(),
		CaseID:        caseID,
		Version:       nextVersion,
		RecipientType: strings.TrimSpace(recipientType),
		RecipientAddr: strings.TrimSpace(recipientAddr),
		Subject:       strings.TrimSpace(subject),
		BodyMarkdown:  bodyMarkdown,
		EvidenceRefs:  evidenceRefs,
		ContentHash:   contentHash,
		Status:        string(domain.StateDrafDisusun),
		CreatedBy:     actorID,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if err := s.drafts.Create(ctx, draft); err != nil {
		return nil, err
	}

	_ = s.audit.Log(ctx, &caseID, actorID, string(actorRole), "DRAFT_CREATED", map[string]any{
		"draft_id":     draft.ID,
		"version":      draft.Version,
		"content_hash": draft.ContentHash,
	})

	return draft, nil
}

// EditDraft creates a new incremented NoticeDraft version, recomputes content_hash,
// and resets the case state to draf_disusun so prior approvals are invalidated.
func (s *HITLService) EditDraft(
	ctx context.Context,
	draftID, actorID string,
	actorRole domain.UserRole,
	recipientType, recipientAddr, subject, bodyMarkdown string,
	evidenceRefs []string,
) (*domain.NoticeDraft, error) {
	orig, err := s.drafts.GetByID(ctx, draftID)
	if err != nil {
		return nil, err
	}
	c, err := s.cases.GetByID(ctx, orig.CaseID)
	if err != nil {
		return nil, err
	}
	if !domain.IsApproverRole(actorRole) {
		return nil, fmt.Errorf("%w: role %s tidak berwenang mengubah draf", domain.ErrUnauthorizedRole, actorRole)
	}

	if recipientType == "" {
		recipientType = orig.RecipientType
	}
	if recipientAddr == "" {
		recipientAddr = orig.RecipientAddr
	}
	if subject == "" {
		subject = orig.Subject
	}
	if bodyMarkdown == "" {
		bodyMarkdown = orig.BodyMarkdown
	}
	if evidenceRefs == nil {
		evidenceRefs = orig.EvidenceRefs
	}

	if err := validateDraftFields(recipientType, recipientAddr, subject, bodyMarkdown); err != nil {
		return nil, err
	}

	if c.State != domain.StateDrafDisusun {
		if err := domain.ValidateTransition(c.State, domain.StateDrafDisusun); err != nil {
			return nil, err
		}
		c.State = domain.StateDrafDisusun
		c.UpdatedAt = time.Now().UTC()
		if err := s.cases.Update(ctx, c); err != nil {
			return nil, err
		}
	}

	existing, err := s.drafts.ListByCase(ctx, orig.CaseID)
	if err != nil {
		return nil, err
	}
	nextVersion := nextDraftVersion(existing)
	contentHash := security.ComputeDraftHash(recipientType, recipientAddr, subject, bodyMarkdown)
	now := time.Now().UTC()

	newDraft := &domain.NoticeDraft{
		ID:            uuid.NewString(),
		CaseID:        orig.CaseID,
		Version:       nextVersion,
		RecipientType: strings.TrimSpace(recipientType),
		RecipientAddr: strings.TrimSpace(recipientAddr),
		Subject:       strings.TrimSpace(subject),
		BodyMarkdown:  bodyMarkdown,
		EvidenceRefs:  evidenceRefs,
		ContentHash:   contentHash,
		Status:        string(domain.StateDrafDisusun),
		CreatedBy:     actorID,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if err := s.drafts.Create(ctx, newDraft); err != nil {
		return nil, err
	}

	_ = s.audit.Log(ctx, &orig.CaseID, actorID, string(actorRole), "DRAFT_EDITED", map[string]any{
		"previous_draft_id": orig.ID,
		"new_draft_id":      newDraft.ID,
		"version":           newDraft.Version,
		"content_hash":      newDraft.ContentHash,
	})

	return newDraft, nil
}

// ApproveOrRejectDraft executes HITL 2 approval or rejection bound to the draft's exact content_hash.
// Enforces Separation of Duties against Case.InvolvedUserID.
func (s *HITLService) ApproveOrRejectDraft(
	ctx context.Context,
	draftID, actorID string,
	actorRole domain.UserRole,
	approve bool,
	reason string,
) (*domain.NoticeDraft, *domain.Approval, error) {
	draft, err := s.drafts.GetByID(ctx, draftID)
	if err != nil {
		return nil, nil, err
	}
	c, err := s.cases.GetByID(ctx, draft.CaseID)
	if err != nil {
		return nil, nil, err
	}

	if err := domain.CheckSeparationOfDuties(actorID, actorRole, c.InvolvedUserID); err != nil {
		return nil, nil, err
	}

	expectedHash := security.ComputeDraftHash(draft.RecipientType, draft.RecipientAddr, draft.Subject, draft.BodyMarkdown)
	if draft.ContentHash != expectedHash {
		return nil, nil, fmt.Errorf("%w: hash draf berubah sebelum approval", ErrDraftHashMismatch)
	}

	now := time.Now().UTC()
	if c.State == domain.StateDrafDisusun {
		if err := domain.ValidateTransition(c.State, domain.StateMenungguApproval); err != nil {
			return nil, nil, err
		}
		c.State = domain.StateMenungguApproval
	}

	var approvalDecision string
	if approve {
		if err := domain.ValidateTransition(c.State, domain.StateDisetujui); err != nil {
			return nil, nil, err
		}
		c.State = domain.StateDisetujui
		draft.Status = string(domain.StateDisetujui)
		approvalDecision = "approved"
	} else {
		if err := domain.ValidateTransition(c.State, domain.StateDrafDisusun); err != nil {
			return nil, nil, err
		}
		c.State = domain.StateDrafDisusun
		draft.Status = "ditolak"
		approvalDecision = "rejected"
	}

	draft.UpdatedAt = now
	c.UpdatedAt = now

	approval := &domain.Approval{
		ID:          uuid.NewString(),
		CaseID:      c.ID,
		DraftID:     draft.ID,
		ApproverID:  actorID,
		Decision:    approvalDecision,
		Reason:      strings.TrimSpace(reason),
		ContentHash: draft.ContentHash,
		CreatedAt:   now,
	}

	if err := s.drafts.CreateApproval(ctx, approval); err != nil {
		return nil, nil, err
	}
	if err := s.drafts.Update(ctx, draft); err != nil {
		return nil, nil, err
	}
	if err := s.cases.Update(ctx, c); err != nil {
		return nil, nil, err
	}

	action := "DRAFT_REJECTED"
	if approve {
		action = "DRAFT_APPROVED"
	}
	_ = s.audit.Log(ctx, &c.ID, actorID, string(actorRole), action, map[string]any{
		"draft_id":     draft.ID,
		"approval_id":  approval.ID,
		"content_hash": draft.ContentHash,
		"reason":       approval.Reason,
	})

	return draft, approval, nil
}

func validateDraftFields(recipientType, recipientAddr, subject, bodyMarkdown string) error {
	rt := strings.TrimSpace(recipientType)
	if rt != "regulator" && rt != "subject" {
		return fmt.Errorf("%w: recipient_type harus 'regulator' atau 'subject'", ErrInvalidInput)
	}
	if strings.TrimSpace(recipientAddr) == "" || strings.TrimSpace(subject) == "" || strings.TrimSpace(bodyMarkdown) == "" {
		return fmt.Errorf("%w: recipient_addr, subject, dan body_markdown wajib diisi", ErrInvalidInput)
	}
	return nil
}

func nextDraftVersion(existing []domain.NoticeDraft) int {
	maxV := 0
	for _, d := range existing {
		if d.Version > maxV {
			maxV = d.Version
		}
	}
	return maxV + 1
}
