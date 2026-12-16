package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"sekura/backend/internal/domain"
)

// NewPostgresStores menginisialisasi dua pgxpool terpisah:
// pool RW untuk schema sekura_app dan pool RO untuk schema target_sim.
func NewPostgresStores(ctx context.Context, dbURLApp, dbURLSimRO string) (*Stores, func(), error) {
	if strings.TrimSpace(dbURLApp) == "" {
		return nil, nil, errors.New("dbURLApp is required")
	}
	if strings.TrimSpace(dbURLSimRO) == "" {
		return nil, nil, errors.New("dbURLSimRO is required")
	}

	appCfg, err := pgxpool.ParseConfig(dbURLApp)
	if err != nil {
		return nil, nil, fmt.Errorf("parse app db config: %w", err)
	}
	appPool, err := pgxpool.NewWithConfig(ctx, appCfg)
	if err != nil {
		return nil, nil, fmt.Errorf("connect app db: %w", err)
	}
	if err := appPool.Ping(ctx); err != nil {
		appPool.Close()
		return nil, nil, fmt.Errorf("ping app db: %w", err)
	}

	simCfg, err := pgxpool.ParseConfig(dbURLSimRO)
	if err != nil {
		appPool.Close()
		return nil, nil, fmt.Errorf("parse sim db config: %w", err)
	}
	simPool, err := pgxpool.NewWithConfig(ctx, simCfg)
	if err != nil {
		appPool.Close()
		return nil, nil, fmt.Errorf("connect sim db: %w", err)
	}
	if err := simPool.Ping(ctx); err != nil {
		simPool.Close()
		appPool.Close()
		return nil, nil, fmt.Errorf("ping sim db: %w", err)
	}

	cleanup := func() {
		simPool.Close()
		appPool.Close()
	}

	stores := &Stores{
		Users:    &pgUserRepo{pool: appPool},
		Permits:  &pgPermitRepo{pool: appPool},
		Cases:    &pgCaseRepo{pool: appPool},
		Drafts:   &pgDraftRepo{pool: appPool},
		Audit:    &pgAuditRepo{pool: appPool},
		Sim:      NewDynamicSimRepository(&pgSimRepo{pool: simPool}),
		Settings: &pgSettingsRepo{pool: appPool},
	}

	return stores, cleanup, nil
}

func mapPGError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

type pgUserRepo struct {
	pool *pgxpool.Pool
}

func (r *pgUserRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	const q = `
		SELECT id, email, name, role, password_hash, created_at
		FROM sekura_app.users
		WHERE LOWER(email) = LOWER($1)
		LIMIT 1`
	var u domain.User
	var role string
	err := r.pool.QueryRow(ctx, q, strings.TrimSpace(email)).Scan(
		&u.ID, &u.Email, &u.Name, &role, &u.PasswordHash, &u.CreatedAt,
	)
	if err != nil {
		return nil, mapPGError(err)
	}
	u.Role = domain.UserRole(role)
	return &u, nil
}

func (r *pgUserRepo) GetByID(ctx context.Context, id string) (*domain.User, error) {
	const q = `
		SELECT id, email, name, role, password_hash, created_at
		FROM sekura_app.users
		WHERE id = $1`
	var u domain.User
	var role string
	err := r.pool.QueryRow(ctx, q, id).Scan(
		&u.ID, &u.Email, &u.Name, &role, &u.PasswordHash, &u.CreatedAt,
	)
	if err != nil {
		return nil, mapPGError(err)
	}
	u.Role = domain.UserRole(role)
	return &u, nil
}

func (r *pgUserRepo) GetByRole(ctx context.Context, role domain.UserRole) (*domain.User, error) {
	const q = `
		SELECT id, email, name, role, password_hash, created_at
		FROM sekura_app.users
		WHERE role = $1
		ORDER BY id ASC
		LIMIT 1`
	var u domain.User
	var roleStr string
	err := r.pool.QueryRow(ctx, q, string(role)).Scan(
		&u.ID, &u.Email, &u.Name, &roleStr, &u.PasswordHash, &u.CreatedAt,
	)
	if err != nil {
		return nil, mapPGError(err)
	}
	u.Role = domain.UserRole(roleStr)
	return &u, nil
}

func (r *pgUserRepo) List(ctx context.Context) ([]domain.User, error) {
	const q = `
		SELECT id, email, name, role, password_hash, created_at
		FROM sekura_app.users
		ORDER BY id ASC`
	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.User
	for rows.Next() {
		var u domain.User
		var role string
		if err := rows.Scan(&u.ID, &u.Email, &u.Name, &role, &u.PasswordHash, &u.CreatedAt); err != nil {
			return nil, err
		}
		u.Role = domain.UserRole(role)
		out = append(out, u)
	}
	return out, rows.Err()
}
