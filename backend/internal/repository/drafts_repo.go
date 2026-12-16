package repository

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5/pgxpool"

	"sekura/backend/internal/domain"
)

type pgDraftRepo struct {
	pool *pgxpool.Pool
}

func (r *pgDraftRepo) Create(ctx context.Context, d *domain.NoticeDraft) error {
	refs := d.EvidenceRefs
	if refs == nil {
		refs = []string{}
	}
	refsJSON, err := json.Marshal(refs)
	if err != nil {
		return err
	}

	const q = `
		INSERT INTO sekura_app.notice_drafts (
			id, case_id, version, recipient_type, recipient_addr, subject, body_markdown,
			evidence_refs, content_hash, status, created_by, created_at, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8::jsonb,$9,$10,$11,$12,$13)`
	_, err = r.pool.Exec(ctx, q,
		d.ID, d.CaseID, d.Version, d.RecipientType, d.RecipientAddr, d.Subject, d.BodyMarkdown,
		string(refsJSON), d.ContentHash, d.Status, d.CreatedBy, d.CreatedAt, d.UpdatedAt,
	)
	return err
}

func (r *pgDraftRepo) GetByID(ctx context.Context, id string) (*domain.NoticeDraft, error) {
	const q = `
		SELECT id, case_id, version, recipient_type, recipient_addr, subject, body_markdown,
		       evidence_refs, content_hash, status, created_by, created_at, updated_at
		FROM sekura_app.notice_drafts
		WHERE id = $1`
	var d domain.NoticeDraft
	var refsBytes []byte
	err := r.pool.QueryRow(ctx, q, id).Scan(
		&d.ID, &d.CaseID, &d.Version, &d.RecipientType, &d.RecipientAddr, &d.Subject, &d.BodyMarkdown,
		&refsBytes, &d.ContentHash, &d.Status, &d.CreatedBy, &d.CreatedAt, &d.UpdatedAt,
	)
	if err != nil {
		return nil, mapPGError(err)
	}
	if len(refsBytes) > 0 {
		if err := json.Unmarshal(refsBytes, &d.EvidenceRefs); err != nil {
			return nil, err
		}
	}
	return &d, nil
}

func (r *pgDraftRepo) ListByCase(ctx context.Context, caseID string) ([]domain.NoticeDraft, error) {
	const q = `
		SELECT id, case_id, version, recipient_type, recipient_addr, subject, body_markdown,
		       evidence_refs, content_hash, status, created_by, created_at, updated_at
		FROM sekura_app.notice_drafts
		WHERE case_id = $1
		ORDER BY version DESC, created_at DESC`
	rows, err := r.pool.Query(ctx, q, caseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.NoticeDraft
	for rows.Next() {
		var d domain.NoticeDraft
		var refsBytes []byte
		if err := rows.Scan(
			&d.ID, &d.CaseID, &d.Version, &d.RecipientType, &d.RecipientAddr, &d.Subject, &d.BodyMarkdown,
			&refsBytes, &d.ContentHash, &d.Status, &d.CreatedBy, &d.CreatedAt, &d.UpdatedAt,
		); err != nil {
			return nil, err
		}
		if len(refsBytes) > 0 {
			if err := json.Unmarshal(refsBytes, &d.EvidenceRefs); err != nil {
				return nil, err
			}
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (r *pgDraftRepo) Update(ctx context.Context, d *domain.NoticeDraft) error {
	refs := d.EvidenceRefs
	if refs == nil {
		refs = []string{}
	}
	refsJSON, err := json.Marshal(refs)
	if err != nil {
		return err
	}

	const q = `
		UPDATE sekura_app.notice_drafts
		SET recipient_type = $2,
		    recipient_addr = $3,
		    subject = $4,
		    body_markdown = $5,
		    evidence_refs = $6::jsonb,
		    content_hash = $7,
		    status = $8,
		    updated_at = $9
		WHERE id = $1`
	tag, err := r.pool.Exec(ctx, q,
		d.ID, d.RecipientType, d.RecipientAddr, d.Subject, d.BodyMarkdown,
		string(refsJSON), d.ContentHash, d.Status, d.UpdatedAt,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *pgDraftRepo) CreateApproval(ctx context.Context, a *domain.Approval) error {
	const q = `
		INSERT INTO sekura_app.approvals (
			id, case_id, draft_id, approver_id, decision, reason, content_hash, created_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`
	_, err := r.pool.Exec(ctx, q,
		a.ID, a.CaseID, a.DraftID, a.ApproverID, a.Decision, a.Reason, a.ContentHash, a.CreatedAt,
	)
	return err
}

func (r *pgDraftRepo) ListApprovalsByDraft(ctx context.Context, draftID string) ([]domain.Approval, error) {
	const q = `
		SELECT id, case_id, draft_id, approver_id, decision, reason, content_hash, created_at
		FROM sekura_app.approvals
		WHERE draft_id = $1
		ORDER BY created_at ASC`
	rows, err := r.pool.Query(ctx, q, draftID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.Approval
	for rows.Next() {
		var a domain.Approval
		if err := rows.Scan(
			&a.ID, &a.CaseID, &a.DraftID, &a.ApproverID, &a.Decision, &a.Reason, &a.ContentHash, &a.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *pgDraftRepo) CreateDispatchedNotice(ctx context.Context, n *domain.DispatchedNotice) error {
	const q = `
		INSERT INTO sekura_app.dispatched_notices (
			id, case_id, draft_id, recipient_type, recipient_addr, subject, body_markdown,
			content_hash, dispatched_by, dispatched_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`
	_, err := r.pool.Exec(ctx, q,
		n.ID, n.CaseID, n.DraftID, n.RecipientType, n.RecipientAddr, n.Subject, n.BodyMarkdown,
		n.ContentHash, n.DispatchedBy, n.DispatchedAt,
	)
	return err
}

func (r *pgDraftRepo) ListDispatchedNotices(ctx context.Context) ([]domain.DispatchedNotice, error) {
	const q = `
		SELECT id, case_id, draft_id, recipient_type, recipient_addr, subject, body_markdown,
		       content_hash, dispatched_by, dispatched_at
		FROM sekura_app.dispatched_notices
		ORDER BY dispatched_at DESC`
	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.DispatchedNotice
	for rows.Next() {
		var n domain.DispatchedNotice
		if err := rows.Scan(
			&n.ID, &n.CaseID, &n.DraftID, &n.RecipientType, &n.RecipientAddr, &n.Subject, &n.BodyMarkdown,
			&n.ContentHash, &n.DispatchedBy, &n.DispatchedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}
