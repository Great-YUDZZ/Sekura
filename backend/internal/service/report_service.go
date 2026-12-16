package service

import (
	"bufio"
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"sekura/backend/internal/domain"
	"sekura/backend/internal/repository"
	"sekura/backend/internal/security"
)

const MaxManualReportBytes = 5 * 1024 * 1024 // 5MB

// ReportService handles manual breach reports and safe CSV/TXT evidence ingestion.
type ReportService struct {
	cases repository.CaseRepository
	audit *AuditLogger
}

// NewReportService constructs a ReportService.
func NewReportService(cases repository.CaseRepository, audit *AuditLogger) *ReportService {
	return &ReportService{
		cases: cases,
		audit: audit,
	}
}

// ManualReportInput contains validated report metadata and optional CSV/TXT upload bytes.
type ManualReportInput struct {
	ReporterID   string
	ActorRole    domain.UserRole
	SourceType   string
	DiscoveredAt time.Time
	Description  string
	Filename     string
	FileBytes    []byte
}

// ManualReportResult summarizes the created or deduplicated case and artifacts.
type ManualReportResult struct {
	Case         *domain.Case         `json:"case"`
	Report       *domain.ManualReport `json:"report"`
	Evidence     *domain.Evidence     `json:"evidence,omitempty"`
	Deduplicated bool                 `json:"deduplicated"`
}

// SubmitManualReport validates CSV/TXT uploads (max 5MB), parses rows safely without
// exposing raw PII to LLM context, and deduplicates matching reports within 24 hours.
func (s *ReportService) SubmitManualReport(ctx context.Context, in ManualReportInput) (*ManualReportResult, error) {
	desc := strings.TrimSpace(in.Description)
	if desc == "" {
		return nil, fmt.Errorf("%w: deskripsi laporan wajib diisi", ErrInvalidInput)
	}
	if strings.TrimSpace(in.ReporterID) == "" {
		return nil, fmt.Errorf("%w: reporter_id wajib diisi", ErrInvalidInput)
	}

	sourceType := strings.TrimSpace(in.SourceType)
	if sourceType == "" {
		sourceType = "whistleblower"
	}
	discoveredAt := in.DiscoveredAt
	if discoveredAt.IsZero() {
		discoveredAt = time.Now().UTC()
	}

	if len(in.FileBytes) > MaxManualReportBytes {
		return nil, fmt.Errorf("%w: ukuran file melebihi batas maksimal 5MB", ErrInvalidInput)
	}

	var headers []string
	var parsedRows [][]string
	var contentHash string
	var safeFilename string

	if len(in.FileBytes) > 0 {
		safeFilename = filepath.Base(strings.TrimSpace(in.Filename))
		ext := strings.ToLower(filepath.Ext(safeFilename))
		if ext != ".csv" && ext != ".txt" {
			return nil, fmt.Errorf("%w: format file harus .csv atau .txt", ErrInvalidInput)
		}
		if bytes.IndexByte(in.FileBytes, 0) >= 0 || !utf8.Valid(in.FileBytes) {
			return nil, fmt.Errorf("%w: file harus berupa teks UTF-8 yang valid", ErrInvalidInput)
		}

		var err error
		headers, parsedRows, err = parseSafeReportFile(ext, in.FileBytes)
		if err != nil {
			return nil, fmt.Errorf("%w: gagal mem-parsing file bukti: %v", ErrInvalidInput, err)
		}
		contentHash = security.SHA256Hex(in.FileBytes)
	} else {
		contentHash = security.SHA256Hex([]byte(strings.ToLower(desc)))
	}

	fingerprint := computeReportFingerprint(sourceType, headers, parsedRows, contentHash, desc)
	now := time.Now().UTC()
	since := now.Add(-24 * time.Hour)

	existingCase, err := s.cases.FindActiveCaseByFingerprint(ctx, fingerprint, since)
	deduplicated := err == nil && existingCase != nil
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return nil, err
	}

	var targetCase *domain.Case
	if deduplicated {
		targetCase = existingCase
		targetCase.UpdatedAt = now
		if err := s.cases.Update(ctx, targetCase); err != nil {
			return nil, err
		}
	} else {
		targetCase = &domain.Case{
			ID:             uuid.NewString(),
			Title:          fmt.Sprintf("Laporan Manual (%s)", sourceType),
			Source:         "manual_report",
			State:          domain.StateDugaan,
			Priority:       "high",
			InvolvedUserID: in.ReporterID,
			AssignedRole:   domain.RoleCTO,
			Summary:        fmt.Sprintf("Laporan dugaan insiden dari sumber %s (ditemukan %s).", sourceType, discoveredAt.Format(time.RFC3339)),
			CreatedAt:      now,
			UpdatedAt:      now,
		}
		if err := s.cases.Create(ctx, targetCase); err != nil {
			return nil, err
		}
	}

	report := &domain.ManualReport{
		ID:           uuid.NewString(),
		CaseID:       targetCase.ID,
		ReporterID:   in.ReporterID,
		SourceType:   sourceType,
		DiscoveredAt: discoveredAt.UTC(),
		Description:  desc,
		Fingerprint:  fingerprint,
		CreatedAt:    now,
	}
	if err := s.cases.CreateManualReport(ctx, report); err != nil {
		return nil, err
	}

	var evidence *domain.Evidence
	if len(in.FileBytes) > 0 {
		// RawPreview deliberately stores only non-PII structural metadata so raw PII never reaches LLM context.
		evidence = &domain.Evidence{
			ID:          uuid.NewString(),
			CaseID:      targetCase.ID,
			Kind:        "leaked_file",
			Filename:    safeFilename,
			ContentHash: contentHash,
			RawPreview:  fmt.Sprintf("[REDACTED_PII_FILE rows=%d cols=%d]", len(parsedRows), len(headers)),
			ParsedRows:  parsedRows,
			Headers:     headers,
			CreatedAt:   now,
		}
		if err := s.cases.CreateEvidence(ctx, evidence); err != nil {
			return nil, err
		}
	}

	action := "MANUAL_REPORT_SUBMITTED"
	if deduplicated {
		action = "REPORT_DEDUPLICATED"
	}
	_ = s.audit.Log(ctx, &targetCase.ID, in.ReporterID, string(in.ActorRole), action, map[string]any{
		"report_id":    report.ID,
		"fingerprint":  fingerprint,
		"deduplicated": deduplicated,
		"has_file":     len(in.FileBytes) > 0,
		"row_count":    len(parsedRows),
	})

	return &ManualReportResult{
		Case:         targetCase,
		Report:       report,
		Evidence:     evidence,
		Deduplicated: deduplicated,
	}, nil
}

func parseSafeReportFile(ext string, raw []byte) ([]string, [][]string, error) {
	if ext == ".csv" {
		reader := csv.NewReader(bytes.NewReader(raw))
		reader.FieldsPerRecord = -1
		reader.TrimLeadingSpace = true

		var allRows [][]string
		for {
			rec, err := reader.Read()
			if err == io.EOF {
				break
			}
			if err != nil {
				return nil, nil, err
			}
			if len(rec) == 0 {
				continue
			}
			cleaned := make([]string, len(rec))
			for i, cell := range rec {
				cleaned[i] = sanitizeCell(cell)
			}
			allRows = append(allRows, cleaned)
		}
		if len(allRows) == 0 {
			return nil, nil, errors.New("file CSV kosong")
		}
		headers := allRows[0]
		rows := allRows[1:]
		return headers, rows, nil
	}

	// TXT parser: supports delimited lines (comma/tab/pipe) or plain text lines.
	scanner := bufio.NewScanner(bytes.NewReader(raw))
	scanner.Buffer(make([]byte, 0, 64*1024), MaxManualReportBytes)
	var rows [][]string
	var headers []string

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var parts []string
		switch {
		case strings.Contains(line, "\t"):
			parts = strings.Split(line, "\t")
		case strings.Contains(line, "|"):
			parts = strings.Split(line, "|")
		case strings.Contains(line, ","):
			parts = strings.Split(line, ",")
		default:
			parts = []string{line}
		}
		for i := range parts {
			parts[i] = sanitizeCell(parts[i])
		}
		if headers == nil && len(parts) > 1 {
			headers = parts
			continue
		}
		rows = append(rows, parts)
	}
	if err := scanner.Err(); err != nil {
		return nil, nil, err
	}
	if headers == nil {
		headers = []string{"line"}
	}
	if len(rows) == 0 && len(headers) == 0 {
		return nil, nil, errors.New("file TXT kosong")
	}
	return headers, rows, nil
}

func sanitizeCell(s string) string {
	trimmed := strings.TrimSpace(s)
	// Neutralize potential spreadsheet formula prefixes without altering standard emails/phones.
	if len(trimmed) > 0 && (trimmed[0] == '=' || trimmed[0] == '@' || trimmed[0] == '\t' || trimmed[0] == '\r') {
		return "'" + trimmed
	}
	return trimmed
}

func computeReportFingerprint(sourceType string, headers []string, rows [][]string, contentHash, desc string) string {
	if len(rows) > 0 || len(headers) > 0 {
		var b strings.Builder
		b.WriteString("file:")
		b.WriteString(strings.ToLower(strings.Join(headers, "|")))
		b.WriteString(":")
		b.WriteString(contentHash)
		return security.SHA256Hex([]byte(b.String()))
	}
	normalizedDesc := strings.Join(strings.Fields(strings.ToLower(desc)), " ")
	return security.SHA256Hex([]byte(fmt.Sprintf("text:%s:%s", strings.ToLower(sourceType), normalizedDesc)))
}
