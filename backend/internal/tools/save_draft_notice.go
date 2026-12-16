package tools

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

type saveDraftNoticeArgs struct {
	CaseID        string   `json:"case_id"`
	RecipientType string   `json:"recipient_type"`
	RecipientAddr string   `json:"recipient_addr"`
	Subject       string   `json:"subject"`
	BodyMarkdown  string   `json:"body_markdown"`
	EvidenceRefs  []string `json:"evidence_refs"`
	CreatedBy     string   `json:"created_by"`
}

type saveDraftNoticeResult struct {
	DraftID       string    `json:"draft_id"`
	CaseID        string    `json:"case_id"`
	Version       int       `json:"version"`
	RecipientType string    `json:"recipient_type"`
	RecipientAddr string    `json:"recipient_addr"`
	Subject       string    `json:"subject"`
	ContentHash   string    `json:"content_hash"`
	Status        string    `json:"status"`
	EvidenceRefs  []string  `json:"evidence_refs"`
	CreatedBy     string    `json:"created_by"`
	CreatedAt     time.Time `json:"created_at"`
}

func (r *Registry) executeSaveDraftNotice(ctx context.Context, argsJSON string) (*saveDraftNoticeResult, error) {
	var args saveDraftNoticeArgs
	if err := json.Unmarshal([]byte(argsJSON), &args); err != nil {
		return nil, fmt.Errorf("invalid save_draft_notice args: %w", err)
	}

	args.CaseID = strings.TrimSpace(args.CaseID)
	args.RecipientType = strings.ToLower(strings.TrimSpace(args.RecipientType))
	args.RecipientAddr = strings.TrimSpace(args.RecipientAddr)
	args.Subject = strings.TrimSpace(args.Subject)
	args.BodyMarkdown = strings.TrimSpace(args.BodyMarkdown)

	if args.CaseID == "" {
		return nil, fmt.Errorf("case_id is required")
	}
	if args.RecipientType != "regulator" && args.RecipientType != "subject" {
		return nil, fmt.Errorf("recipient_type must be 'regulator' or 'subject'")
	}
	if args.RecipientAddr == "" {
		return nil, fmt.Errorf("recipient_addr is required")
	}
	if args.Subject == "" {
		return nil, fmt.Errorf("subject is required")
	}
	if args.BodyMarkdown == "" {
		return nil, fmt.Errorf("body_markdown is required")
	}

	if _, err := r.stores.Cases.GetByID(ctx, args.CaseID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, fmt.Errorf("case not found: %s", args.CaseID)
		}
		return nil, fmt.Errorf("get case: %w", err)
	}

	createdBy := strings.TrimSpace(args.CreatedBy)
	if createdBy != "" {
		if _, err := r.stores.Users.GetByID(ctx, createdBy); err != nil {
			createdBy = ""
		}
	}
	if createdBy == "" {
		cto, err := r.stores.Users.GetByRole(ctx, domain.RoleCTO)
		if err != nil {
			return nil, fmt.Errorf("resolve default draft creator: %w", err)
		}
		createdBy = cto.ID
	}

	existing, err := r.stores.Drafts.ListByCase(ctx, args.CaseID)
	if err != nil {
		return nil, fmt.Errorf("list existing drafts: %w", err)
	}
	version := len(existing) + 1
	for _, d := range existing {
		if d.Version >= version {
			version = d.Version + 1
		}
	}

	refs := args.EvidenceRefs
	if refs == nil {
		refs = []string{}
	}

	contentHash := security.ComputeDraftHash(args.RecipientType, args.RecipientAddr, args.Subject, args.BodyMarkdown)
	now := time.Now().UTC()

	draft := &domain.NoticeDraft{
		ID:            "drf-" + uuid.NewString()[:8],
		CaseID:        args.CaseID,
		Version:       version,
		RecipientType: args.RecipientType,
		RecipientAddr: args.RecipientAddr,
		Subject:       args.Subject,
		BodyMarkdown:  args.BodyMarkdown,
		EvidenceRefs:  refs,
		ContentHash:   contentHash,
		Status:        string(domain.StateDrafDisusun),
		CreatedBy:     createdBy,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if err := r.stores.Drafts.Create(ctx, draft); err != nil {
		return nil, fmt.Errorf("create notice draft: %w", err)
	}

	return &saveDraftNoticeResult{
		DraftID:       draft.ID,
		CaseID:        draft.CaseID,
		Version:       draft.Version,
		RecipientType: draft.RecipientType,
		RecipientAddr: draft.RecipientAddr,
		Subject:       draft.Subject,
		ContentHash:   draft.ContentHash,
		Status:        draft.Status,
		EvidenceRefs:  draft.EvidenceRefs,
		CreatedBy:     draft.CreatedBy,
		CreatedAt:     draft.CreatedAt,
	}, nil
}
