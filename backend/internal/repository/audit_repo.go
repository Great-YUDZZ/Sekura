package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"sekura/backend/internal/domain"
)

type pgAuditRepo struct {
	pool *pgxpool.Pool
}

func (r *pgAuditRepo) Append(ctx context.Context, e *domain.AuditEvent) error {
	const q = `
		INSERT INTO sekura_app.audit_events (
			id, case_id, actor_id, actor_role, action, payload_json, prev_hash, event_hash, created_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`
	_, err := r.pool.Exec(ctx, q,
		e.ID, e.CaseID, e.ActorID, e.ActorRole, e.Action, e.PayloadJSON, e.PrevHash, e.EventHash, e.CreatedAt,
	)
	return err
}

func (r *pgAuditRepo) List(ctx context.Context, caseID *string) ([]domain.AuditEvent, error) {
	var (
		rows pgx.Rows
		err  error
	)
	if caseID != nil {
		const q = `
			SELECT id, case_id, actor_id, actor_role, action, payload_json, prev_hash, event_hash, created_at
			FROM sekura_app.audit_events
			WHERE case_id = $1
			ORDER BY created_at ASC`
		rows, err = r.pool.Query(ctx, q, *caseID)
	} else {
		const q = `
			SELECT id, case_id, actor_id, actor_role, action, payload_json, prev_hash, event_hash, created_at
			FROM sekura_app.audit_events
			ORDER BY created_at ASC`
		rows, err = r.pool.Query(ctx, q)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.AuditEvent
	for rows.Next() {
		var e domain.AuditEvent
		if err := rows.Scan(
			&e.ID, &e.CaseID, &e.ActorID, &e.ActorRole, &e.Action, &e.PayloadJSON, &e.PrevHash, &e.EventHash, &e.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *pgAuditRepo) GetLastHash(ctx context.Context) (string, error) {
	const q = `
		SELECT event_hash
		FROM sekura_app.audit_events
		ORDER BY created_at DESC, id DESC
		LIMIT 1`
	var hash string
	err := r.pool.QueryRow(ctx, q).Scan(&hash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil
		}
		return "", err
	}
	return hash, nil
}
