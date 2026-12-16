package repository

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"sekura/backend/internal/domain"
)

type pgCaseRepo struct {
	pool *pgxpool.Pool
}

func (r *pgCaseRepo) Create(ctx context.Context, c *domain.Case) error {
	const q = `
		INSERT INTO sekura_app.cases (
			id, title, source, state, priority, involved_user_id, assigned_role,
			summary, agent_conclusion, confidence, known_at, deadline_at, created_at, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)`
	_, err := r.pool.Exec(ctx, q,
		c.ID, c.Title, c.Source, string(c.State), c.Priority, c.InvolvedUserID, string(c.AssignedRole),
		c.Summary, c.AgentConclusion, c.Confidence, c.KnownAt, c.DeadlineAt, c.CreatedAt, c.UpdatedAt,
	)
	return err
}

func (r *pgCaseRepo) GetByID(ctx context.Context, id string) (*domain.Case, error) {
	const q = `
		SELECT id, title, source, state, priority, involved_user_id, assigned_role,
		       summary, agent_conclusion, confidence, known_at, deadline_at, created_at, updated_at
		FROM sekura_app.cases
		WHERE id = $1`
	var c domain.Case
	var stateStr, roleStr string
	err := r.pool.QueryRow(ctx, q, id).Scan(
		&c.ID, &c.Title, &c.Source, &stateStr, &c.Priority, &c.InvolvedUserID, &roleStr,
		&c.Summary, &c.AgentConclusion, &c.Confidence, &c.KnownAt, &c.DeadlineAt, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return nil, mapPGError(err)
	}
	c.State = domain.CaseState(stateStr)
	c.AssignedRole = domain.UserRole(roleStr)
	return &c, nil
}

func (r *pgCaseRepo) List(ctx context.Context) ([]domain.Case, error) {
	const q = `
		SELECT id, title, source, state, priority, involved_user_id, assigned_role,
		       summary, agent_conclusion, confidence, known_at, deadline_at, created_at, updated_at
		FROM sekura_app.cases
		ORDER BY created_at DESC`
	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.Case
	for rows.Next() {
		var c domain.Case
		var stateStr, roleStr string
		if err := rows.Scan(
			&c.ID, &c.Title, &c.Source, &stateStr, &c.Priority, &c.InvolvedUserID, &roleStr,
			&c.Summary, &c.AgentConclusion, &c.Confidence, &c.KnownAt, &c.DeadlineAt, &c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			return nil, err
		}
		c.State = domain.CaseState(stateStr)
		c.AssignedRole = domain.UserRole(roleStr)
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *pgCaseRepo) Update(ctx context.Context, c *domain.Case) error {
	const q = `
		UPDATE sekura_app.cases
		SET title = $2,
		    source = $3,
		    state = $4,
		    priority = $5,
		    involved_user_id = $6,
		    assigned_role = $7,
		    summary = $8,
		    agent_conclusion = $9,
		    confidence = $10,
		    known_at = $11,
		    deadline_at = $12,
		    updated_at = $13
		WHERE id = $1`
	tag, err := r.pool.Exec(ctx, q,
		c.ID, c.Title, c.Source, string(c.State), c.Priority, c.InvolvedUserID, string(c.AssignedRole),
		c.Summary, c.AgentConclusion, c.Confidence, c.KnownAt, c.DeadlineAt, c.UpdatedAt,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *pgCaseRepo) CreateManualReport(ctx context.Context, mr *domain.ManualReport) error {
	const q = `
		INSERT INTO sekura_app.manual_reports (
			id, case_id, reporter_id, source_type, discovered_at, description, fingerprint, created_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`
	_, err := r.pool.Exec(ctx, q,
		mr.ID, mr.CaseID, mr.ReporterID, mr.SourceType, mr.DiscoveredAt, mr.Description, mr.Fingerprint, mr.CreatedAt,
	)
	return err
}

func (r *pgCaseRepo) FindActiveCaseByFingerprint(ctx context.Context, fingerprint string, since time.Time) (*domain.Case, error) {
	const q = `
		SELECT c.id, c.title, c.source, c.state, c.priority, c.involved_user_id, c.assigned_role,
		       c.summary, c.agent_conclusion, c.confidence, c.known_at, c.deadline_at, c.created_at, c.updated_at
		FROM sekura_app.manual_reports mr
		JOIN sekura_app.cases c ON c.id = mr.case_id
		WHERE mr.fingerprint = $1
		  AND mr.created_at >= $2
		  AND c.state NOT IN ('sah', 'nyaris_bocor', 'terkirim')
		ORDER BY c.created_at DESC
		LIMIT 1`
	var c domain.Case
	var stateStr, roleStr string
	err := r.pool.QueryRow(ctx, q, fingerprint, since).Scan(
		&c.ID, &c.Title, &c.Source, &stateStr, &c.Priority, &c.InvolvedUserID, &roleStr,
		&c.Summary, &c.AgentConclusion, &c.Confidence, &c.KnownAt, &c.DeadlineAt, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return nil, mapPGError(err)
	}
	c.State = domain.CaseState(stateStr)
	c.AssignedRole = domain.UserRole(roleStr)
	return &c, nil
}

func (r *pgCaseRepo) ListManualReportsByCase(ctx context.Context, caseID string) ([]domain.ManualReport, error) {
	const q = `
		SELECT id, case_id, reporter_id, source_type, discovered_at, description, fingerprint, created_at
		FROM sekura_app.manual_reports
		WHERE case_id = $1
		ORDER BY created_at ASC`
	rows, err := r.pool.Query(ctx, q, caseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.ManualReport
	for rows.Next() {
		var mr domain.ManualReport
		if err := rows.Scan(
			&mr.ID, &mr.CaseID, &mr.ReporterID, &mr.SourceType, &mr.DiscoveredAt, &mr.Description, &mr.Fingerprint, &mr.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, mr)
	}
	return out, rows.Err()
}

func (r *pgCaseRepo) CreateEvidence(ctx context.Context, e *domain.Evidence) error {
	parsedRows := e.ParsedRows
	if parsedRows == nil {
		parsedRows = [][]string{}
	}
	headers := e.Headers
	if headers == nil {
		headers = []string{}
	}
	rowsJSON, err := json.Marshal(parsedRows)
	if err != nil {
		return err
	}
	headersJSON, err := json.Marshal(headers)
	if err != nil {
		return err
	}

	const q = `
		INSERT INTO sekura_app.evidences (
			id, case_id, kind, filename, content_hash, raw_preview, parsed_rows, headers, created_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7::jsonb,$8::jsonb,$9)`
	_, err = r.pool.Exec(ctx, q,
		e.ID, e.CaseID, e.Kind, e.Filename, e.ContentHash, e.RawPreview, string(rowsJSON), string(headersJSON), e.CreatedAt,
	)
	return err
}

func (r *pgCaseRepo) GetEvidenceByID(ctx context.Context, id string) (*domain.Evidence, error) {
	const q = `
		SELECT id, case_id, kind, filename, content_hash, raw_preview, parsed_rows, headers, created_at
		FROM sekura_app.evidences
		WHERE id = $1`
	var e domain.Evidence
	var rowsBytes, headersBytes []byte
	err := r.pool.QueryRow(ctx, q, id).Scan(
		&e.ID, &e.CaseID, &e.Kind, &e.Filename, &e.ContentHash, &e.RawPreview, &rowsBytes, &headersBytes, &e.CreatedAt,
	)
	if err != nil {
		return nil, mapPGError(err)
	}
	if len(rowsBytes) > 0 {
		if err := json.Unmarshal(rowsBytes, &e.ParsedRows); err != nil {
			return nil, err
		}
	}
	if len(headersBytes) > 0 {
		if err := json.Unmarshal(headersBytes, &e.Headers); err != nil {
			return nil, err
		}
	}
	return &e, nil
}

func (r *pgCaseRepo) ListEvidencesByCase(ctx context.Context, caseID string) ([]domain.Evidence, error) {
	const q = `
		SELECT id, case_id, kind, filename, content_hash, raw_preview, parsed_rows, headers, created_at
		FROM sekura_app.evidences
		WHERE case_id = $1
		ORDER BY created_at DESC`
	rows, err := r.pool.Query(ctx, q, caseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.Evidence
	for rows.Next() {
		var e domain.Evidence
		var rowsBytes, headersBytes []byte
		if err := rows.Scan(
			&e.ID, &e.CaseID, &e.Kind, &e.Filename, &e.ContentHash, &e.RawPreview, &rowsBytes, &headersBytes, &e.CreatedAt,
		); err != nil {
			return nil, err
		}
		if len(rowsBytes) > 0 {
			if err := json.Unmarshal(rowsBytes, &e.ParsedRows); err != nil {
				return nil, err
			}
		}
		if len(headersBytes) > 0 {
			if err := json.Unmarshal(headersBytes, &e.Headers); err != nil {
				return nil, err
			}
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *pgCaseRepo) SaveMatchResult(ctx context.Context, m *domain.MatchResult) error {
	cols := m.MatchedColumns
	if cols == nil {
		cols = []string{}
	}
	cats := m.DataCategories
	if cats == nil {
		cats = []string{}
	}
	colsJSON, err := json.Marshal(cols)
	if err != nil {
		return err
	}
	catsJSON, err := json.Marshal(cats)
	if err != nil {
		return err
	}

	const q = `
		INSERT INTO sekura_app.match_results (
			id, case_id, evidence_id, matched_table, matched_columns, match_percentage,
			sample_row_count, unique_subject_count, data_categories, is_specific_data, confidence_level, created_at
		) VALUES ($1,$2,$3,$4,$5::jsonb,$6,$7,$8,$9::jsonb,$10,$11,$12)`
	_, err = r.pool.Exec(ctx, q,
		m.ID, m.CaseID, m.EvidenceID, m.MatchedTable, string(colsJSON), m.MatchPercentage,
		m.SampleRowCount, m.UniqueSubjectCount, string(catsJSON), m.IsSpecificData, m.ConfidenceLevel, m.CreatedAt,
	)
	return err
}

func (r *pgCaseRepo) GetMatchResultByID(ctx context.Context, id string) (*domain.MatchResult, error) {
	const q = `
		SELECT id, case_id, evidence_id, matched_table, matched_columns, match_percentage,
		       sample_row_count, unique_subject_count, data_categories, is_specific_data, confidence_level, created_at
		FROM sekura_app.match_results
		WHERE id = $1`
	var m domain.MatchResult
	var colsBytes, catsBytes []byte
	err := r.pool.QueryRow(ctx, q, id).Scan(
		&m.ID, &m.CaseID, &m.EvidenceID, &m.MatchedTable, &colsBytes, &m.MatchPercentage,
		&m.SampleRowCount, &m.UniqueSubjectCount, &catsBytes, &m.IsSpecificData, &m.ConfidenceLevel, &m.CreatedAt,
	)
	if err != nil {
		return nil, mapPGError(err)
	}
	if len(colsBytes) > 0 {
		if err := json.Unmarshal(colsBytes, &m.MatchedColumns); err != nil {
			return nil, err
		}
	}
	if len(catsBytes) > 0 {
		if err := json.Unmarshal(catsBytes, &m.DataCategories); err != nil {
			return nil, err
		}
	}
	return &m, nil
}

func (r *pgCaseRepo) ListMatchResultsByCase(ctx context.Context, caseID string) ([]domain.MatchResult, error) {
	const q = `
		SELECT id, case_id, evidence_id, matched_table, matched_columns, match_percentage,
		       sample_row_count, unique_subject_count, data_categories, is_specific_data, confidence_level, created_at
		FROM sekura_app.match_results
		WHERE case_id = $1
		ORDER BY created_at DESC`
	rows, err := r.pool.Query(ctx, q, caseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.MatchResult
	for rows.Next() {
		var m domain.MatchResult
		var colsBytes, catsBytes []byte
		if err := rows.Scan(
			&m.ID, &m.CaseID, &m.EvidenceID, &m.MatchedTable, &colsBytes, &m.MatchPercentage,
			&m.SampleRowCount, &m.UniqueSubjectCount, &catsBytes, &m.IsSpecificData, &m.ConfidenceLevel, &m.CreatedAt,
		); err != nil {
			return nil, err
		}
		if len(colsBytes) > 0 {
			if err := json.Unmarshal(colsBytes, &m.MatchedColumns); err != nil {
				return nil, err
			}
		}
		if len(catsBytes) > 0 {
			if err := json.Unmarshal(catsBytes, &m.DataCategories); err != nil {
				return nil, err
			}
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *pgCaseRepo) AppendAgentTrace(ctx context.Context, t *domain.AgentTrace) error {
	const q = `
		INSERT INTO sekura_app.agent_traces (
			id, case_id, step_number, event_type, tool_name, input_json, output_json, message, created_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`
	_, err := r.pool.Exec(ctx, q,
		t.ID, t.CaseID, t.StepNumber, t.EventType, t.ToolName, t.InputJSON, t.OutputJSON, t.Message, t.CreatedAt,
	)
	return err
}

func (r *pgCaseRepo) ListAgentTracesByCase(ctx context.Context, caseID string) ([]domain.AgentTrace, error) {
	const q = `
		SELECT id, case_id, step_number, event_type, tool_name, input_json, output_json, message, created_at
		FROM sekura_app.agent_traces
		WHERE case_id = $1
		ORDER BY step_number ASC, created_at ASC`
	rows, err := r.pool.Query(ctx, q, caseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.AgentTrace
	for rows.Next() {
		var t domain.AgentTrace
		if err := rows.Scan(
			&t.ID, &t.CaseID, &t.StepNumber, &t.EventType, &t.ToolName, &t.InputJSON, &t.OutputJSON, &t.Message, &t.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}
