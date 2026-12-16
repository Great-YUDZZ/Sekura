package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"sekura/backend/internal/domain"
)

type pgPermitRepo struct {
	pool *pgxpool.Pool
}

func (r *pgPermitRepo) Create(ctx context.Context, p *domain.ExportPermit) error {
	const q = `
		INSERT INTO sekura_app.export_permits (
			id, table_name, max_rows, destination, issued_by, valid_until, used_at, created_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`
	_, err := r.pool.Exec(ctx, q,
		p.ID, p.TableName, p.MaxRows, p.Destination, p.IssuedBy, p.ValidUntil, p.UsedAt, p.CreatedAt,
	)
	return err
}

func (r *pgPermitRepo) GetByID(ctx context.Context, id string) (*domain.ExportPermit, error) {
	const q = `
		SELECT id, table_name, max_rows, destination, issued_by, valid_until, used_at, created_at
		FROM sekura_app.export_permits
		WHERE id = $1`
	var p domain.ExportPermit
	err := r.pool.QueryRow(ctx, q, id).Scan(
		&p.ID, &p.TableName, &p.MaxRows, &p.Destination, &p.IssuedBy, &p.ValidUntil, &p.UsedAt, &p.CreatedAt,
	)
	if err != nil {
		return nil, mapPGError(err)
	}
	return &p, nil
}

func (r *pgPermitRepo) List(ctx context.Context) ([]domain.ExportPermit, error) {
	const q = `
		SELECT id, table_name, max_rows, destination, issued_by, valid_until, used_at, created_at
		FROM sekura_app.export_permits
		ORDER BY created_at DESC`
	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.ExportPermit
	for rows.Next() {
		var p domain.ExportPermit
		if err := rows.Scan(
			&p.ID, &p.TableName, &p.MaxRows, &p.Destination, &p.IssuedBy, &p.ValidUntil, &p.UsedAt, &p.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *pgPermitRepo) MarkUsed(ctx context.Context, id string, usedAt time.Time) error {
	const q = `
		UPDATE sekura_app.export_permits
		SET used_at = $2
		WHERE id = $1`
	tag, err := r.pool.Exec(ctx, q, id, usedAt)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *pgPermitRepo) CreateExportRequest(ctx context.Context, req *domain.ExportRequest) error {
	const q = `
		INSERT INTO sekura_app.export_requests (
			id, permit_id, requested_by, table_name, row_count, destination, source_ip,
			status, is_break_glass, break_glass_reason, case_id, created_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`
	_, err := r.pool.Exec(ctx, q,
		req.ID, req.PermitID, req.RequestedBy, req.TableName, req.RowCount, req.Destination, req.SourceIP,
		req.Status, req.IsBreakGlass, req.BreakGlassReason, req.CaseID, req.CreatedAt,
	)
	return err
}

func (r *pgPermitRepo) GetLatestExportRequestByCase(ctx context.Context, caseID string) (*domain.ExportRequest, error) {
	const q = `
		SELECT id, permit_id, requested_by, table_name, row_count, destination, source_ip,
		       status, is_break_glass, break_glass_reason, case_id, created_at
		FROM sekura_app.export_requests
		WHERE case_id = $1
		ORDER BY created_at DESC
		LIMIT 1`
	var req domain.ExportRequest
	err := r.pool.QueryRow(ctx, q, caseID).Scan(
		&req.ID, &req.PermitID, &req.RequestedBy, &req.TableName, &req.RowCount, &req.Destination, &req.SourceIP,
		&req.Status, &req.IsBreakGlass, &req.BreakGlassReason, &req.CaseID, &req.CreatedAt,
	)
	if err != nil {
		return nil, mapPGError(err)
	}
	return &req, nil
}
