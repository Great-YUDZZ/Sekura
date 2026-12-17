package service

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"sekura/backend/internal/domain"
	"sekura/backend/internal/repository"
	"sekura/backend/internal/security"
)

// ErrInvalidHITLToken menandakan hitl_token kosong, tidak ditemukan di database, atau statusnya bukan approved.
var ErrInvalidHITLToken = errors.New("hitl_token tidak valid atau belum berstatus approved di database")

// DispatcherService performs final external notice dispatch strictly outside the LLM agent.
type DispatcherService struct {
	cases  repository.CaseRepository
	drafts repository.DraftRepository
	audit  *AuditLogger
}

// NewDispatcherService constructs a DispatcherService.
func NewDispatcherService(cases repository.CaseRepository, drafts repository.DraftRepository, audit *AuditLogger) *DispatcherService {
	return &DispatcherService{
		cases:  cases,
		drafts: drafts,
		audit:  audit,
	}
}

// DispatchNotice verifies hitl_token against database approval records (decision == approved),
// case state == disetujui, SoD, and exact SHA-256 hash consistency before dispatching.
func (s *DispatcherService) DispatchNotice(ctx context.Context, draftID, hitlToken, actorID string, actorRole domain.UserRole) (*domain.DispatchedNotice, error) {
	token := strings.TrimSpace(hitlToken)
	if token == "" {
		return nil, fmt.Errorf("%w: hitl_token wajib disertakan sebelum mengirim notifikasi", ErrInvalidHITLToken)
	}

	draft, err := s.drafts.GetByID(ctx, draftID)
	if err != nil {
		return nil, err
	}
	c, err := s.cases.GetByID(ctx, draft.CaseID)
	if err != nil {
		return nil, err
	}

	if err := domain.CheckSeparationOfDuties(actorID, actorRole, c.InvolvedUserID); err != nil {
		return nil, err
	}

	if c.State != domain.StateDisetujui || draft.Status != string(domain.StateDisetujui) {
		return nil, fmt.Errorf("%w: kasus harus berstatus disetujui sebelum dikirim (saat ini: case=%s, draft=%s)", domain.ErrInvalidTransition, c.State, draft.Status)
	}

	recomputed := security.ComputeDraftHash(draft.RecipientType, draft.RecipientAddr, draft.Subject, draft.BodyMarkdown)
	if draft.ContentHash != recomputed {
		return nil, fmt.Errorf("%w: content_hash draf tidak sesuai isi terkini", ErrDraftHashMismatch)
	}

	approvals, err := s.drafts.ListApprovalsByDraft(ctx, draft.ID)
	if err != nil {
		return nil, err
	}
	var matchedApproval *domain.Approval
	for i := range approvals {
		if subtle.ConstantTimeCompare([]byte(approvals[i].ID), []byte(token)) == 1 {
			ap := approvals[i]
			matchedApproval = &ap
			break
		}
	}
	if matchedApproval == nil {
		return nil, fmt.Errorf("%w: hitl_token tidak ditemukan untuk draf ini", ErrInvalidHITLToken)
	}
	if matchedApproval.Decision != "approved" {
		return nil, fmt.Errorf("%w: status approval untuk hitl_token adalah %s (harus approved)", ErrInvalidHITLToken, matchedApproval.Decision)
	}
	if matchedApproval.ContentHash != draft.ContentHash || matchedApproval.ContentHash != recomputed {
		return nil, fmt.Errorf("%w: approval content_hash (%s) tidak cocok dengan draf (%s)", ErrDraftHashMismatch, matchedApproval.ContentHash, recomputed)
	}

	if err := domain.ValidateTransition(c.State, domain.StateTerkirim); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	notice := &domain.DispatchedNotice{
		ID:            uuid.NewString(),
		CaseID:        c.ID,
		DraftID:       draft.ID,
		RecipientType: draft.RecipientType,
		RecipientAddr: draft.RecipientAddr,
		Subject:       draft.Subject,
		BodyMarkdown:  draft.BodyMarkdown,
		ContentHash:   recomputed,
		DispatchedBy:  actorID,
		DispatchedAt:  now,
	}

	if err := s.drafts.CreateDispatchedNotice(ctx, notice); err != nil {
		return nil, err
	}

	draft.Status = string(domain.StateTerkirim)
	draft.UpdatedAt = now
	if err := s.drafts.Update(ctx, draft); err != nil {
		return nil, err
	}

	c.State = domain.StateTerkirim
	c.UpdatedAt = now
	if err := s.cases.Update(ctx, c); err != nil {
		return nil, err
	}

	_ = s.audit.Log(ctx, &c.ID, actorID, string(actorRole), "NOTICE_DISPATCHED", map[string]any{
		"notice_id":      notice.ID,
		"draft_id":       draft.ID,
		"approval_id":    matchedApproval.ID,
		"hitl_token":     matchedApproval.ID,
		"content_hash":   notice.ContentHash,
		"recipient_type": notice.RecipientType,
		"recipient_addr": notice.RecipientAddr,
	})

	return notice, nil
}
