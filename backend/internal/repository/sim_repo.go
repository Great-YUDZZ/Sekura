package repository

import (
	"context"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"sekura/backend/internal/domain"
)

type pgSimRepo struct {
	pool *pgxpool.Pool
}

func (r *pgSimRepo) ListAccessLogsByUser(ctx context.Context, userID string, since time.Time) ([]domain.SimAccessLog, error) {
	const q = `
		SELECT id, user_id, actor_alias, source_ip, geo_label, action, success, created_at
		FROM target_sim.access_logs
		WHERE user_id = $1 AND created_at >= $2
		ORDER BY created_at DESC`
	rows, err := r.pool.Query(ctx, q, userID, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.SimAccessLog
	for rows.Next() {
		var l domain.SimAccessLog
		if err := rows.Scan(
			&l.ID, &l.UserID, &l.ActorAlias, &l.SourceIP, &l.GeoLabel, &l.Action, &l.Success, &l.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func (r *pgSimRepo) MatchCustomersByEmailsOrNIKs(ctx context.Context, emails []string, niks []string, phones []string) ([]string, []string, int, error) {
	normEmails := make([]string, 0, len(emails))
	for _, e := range emails {
		if v := strings.ToLower(strings.TrimSpace(e)); v != "" {
			normEmails = append(normEmails, v)
		}
	}

	normNIKs := make([]string, 0, len(niks))
	for _, n := range niks {
		if d := digitsOnly(n); len(d) == 16 {
			normNIKs = append(normNIKs, d)
		}
	}

	normPhones := make([]string, 0, len(phones))
	for _, p := range phones {
		if np := normalizePhone(p); np != "" {
			normPhones = append(normPhones, np)
		}
	}

	var totalRows int
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM target_sim.customers`).Scan(&totalRows); err != nil {
		return nil, nil, 0, err
	}

	if len(normEmails) == 0 && len(normNIKs) == 0 && len(normPhones) == 0 {
		return nil, nil, totalRows, nil
	}

	const q = `
		SELECT id,
		       (LOWER(TRIM(email)) = ANY($1::text[])) AS email_hit,
		       (regexp_replace(nik, '[^0-9]', '', 'g') = ANY($2::text[])) AS nik_hit,
		       (CASE
		          WHEN regexp_replace(phone, '[^0-9]', '', 'g') LIKE '62%'
		            THEN '0' || substring(regexp_replace(phone, '[^0-9]', '', 'g') from 3)
		          ELSE regexp_replace(phone, '[^0-9]', '', 'g')
		        END = ANY($3::text[])) AS phone_hit
		FROM target_sim.customers
		WHERE LOWER(TRIM(email)) = ANY($1::text[])
		   OR regexp_replace(nik, '[^0-9]', '', 'g') = ANY($2::text[])
		   OR (CASE
		         WHEN regexp_replace(phone, '[^0-9]', '', 'g') LIKE '62%'
		           THEN '0' || substring(regexp_replace(phone, '[^0-9]', '', 'g') from 3)
		         ELSE regexp_replace(phone, '[^0-9]', '', 'g')
		       END) = ANY($3::text[])`

	rows, err := r.pool.Query(ctx, q, normEmails, normNIKs, normPhones)
	if err != nil {
		return nil, nil, 0, err
	}
	defer rows.Close()

	var matchedIDs []string
	colFlags := map[string]bool{}
	for rows.Next() {
		var id string
		var emailHit, nikHit, phoneHit bool
		if err := rows.Scan(&id, &emailHit, &nikHit, &phoneHit); err != nil {
			return nil, nil, 0, err
		}
		matchedIDs = append(matchedIDs, id)
		if emailHit {
			colFlags["email"] = true
		}
		if nikHit {
			colFlags["nik"] = true
		}
		if phoneHit {
			colFlags["phone"] = true
		}
	}
	if err := rows.Err(); err != nil {
		return nil, nil, 0, err
	}

	var matchedCols []string
	for _, col := range []string{"email", "nik", "phone"} {
		if colFlags[col] {
			matchedCols = append(matchedCols, col)
		}
	}

	return matchedIDs, matchedCols, totalRows, nil
}

func (r *pgSimRepo) ListCanaryNames(ctx context.Context, limit int) ([]string, error) {
	if limit <= 0 {
		limit = 250
	}
	const q = `
		SELECT full_name
		FROM target_sim.customers
		ORDER BY id ASC
		LIMIT $1`
	rows, err := r.pool.Query(ctx, q, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	return names, rows.Err()
}
