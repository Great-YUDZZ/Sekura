package tools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"

	"sekura/backend/internal/domain"
	"sekura/backend/internal/repository"
)

var (
	reEmail = regexp.MustCompile(`[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}`)
	reNIK   = regexp.MustCompile(`\b\d{16}\b`)
	rePhone = regexp.MustCompile(`(?:\+?62|0)8[1-9][0-9\-\s]{6,13}[0-9]`)
)

type matchLeakedDataArgs struct {
	CaseID     string `json:"case_id"`
	EvidenceID string `json:"evidence_id"`
}

type matchLeakedDataResult struct {
	MatchResultID      string    `json:"match_result_id"`
	CaseID             string    `json:"case_id"`
	EvidenceID         string    `json:"evidence_id"`
	MatchedTable       string    `json:"matched_table"`
	MatchedColumns     []string  `json:"matched_columns"`
	MatchPercentage    float64   `json:"match_percentage"`
	SampleRowCount     int       `json:"sample_row_count"`
	UniqueSubjectCount int       `json:"unique_subject_count"`
	TargetTableRows    int       `json:"target_table_rows"`
	DataCategories     []string  `json:"data_categories"`
	IsSpecificData     bool      `json:"is_specific_data"`
	ConfidenceLevel    string    `json:"confidence_level"`
	CreatedAt          time.Time `json:"created_at"`
}

type extractedIdentifiers struct {
	Emails         []string
	NIKs           []string
	Phones         []string
	SampleRowCount int
	Categories     []string
	IsSpecificData bool
}

func (r *Registry) executeMatchLeakedData(ctx context.Context, argsJSON string) (*matchLeakedDataResult, error) {
	var args matchLeakedDataArgs
	if err := json.Unmarshal([]byte(argsJSON), &args); err != nil {
		return nil, fmt.Errorf("invalid match_leaked_data args: %w", err)
	}
	if strings.TrimSpace(args.CaseID) == "" {
		return nil, fmt.Errorf("case_id is required")
	}

	if _, err := r.stores.Cases.GetByID(ctx, args.CaseID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, fmt.Errorf("case not found: %s", args.CaseID)
		}
		return nil, fmt.Errorf("get case: %w", err)
	}

	ev, err := r.resolveEvidence(ctx, args.CaseID, args.EvidenceID)
	if err != nil {
		return nil, err
	}

	ext := extractFromEvidence(ev)

	matchedIDs, matchedCols, totalTargetRows, err := r.stores.Sim.MatchCustomersByEmailsOrNIKs(
		ctx, ext.Emails, ext.NIKs, ext.Phones,
	)
	if err != nil {
		return nil, fmt.Errorf("match customers: %w", err)
	}

	uniqueSubjects := len(matchedIDs)
	var matchPct float64
	if ext.SampleRowCount > 0 && uniqueSubjects > 0 {
		pct := float64(uniqueSubjects) / float64(ext.SampleRowCount) * 100.0
		if pct > 100.0 {
			pct = 100.0
		}
		matchPct = math.Round(pct*100) / 100
	}

	confidence := "none"
	switch {
	case matchPct >= 80 && uniqueSubjects > 0:
		confidence = "high"
	case matchPct >= 30 && uniqueSubjects > 0:
		confidence = "medium"
	case uniqueSubjects > 0:
		confidence = "low"
	}

	if matchedCols == nil {
		matchedCols = []string{}
	}
	if ext.Categories == nil {
		ext.Categories = []string{}
	}

	now := time.Now().UTC()
	mr := &domain.MatchResult{
		ID:                 "mr-" + uuid.NewString()[:8],
		CaseID:             args.CaseID,
		EvidenceID:         ev.ID,
		MatchedTable:       "target_sim.customers",
		MatchedColumns:     matchedCols,
		MatchPercentage:    matchPct,
		SampleRowCount:     ext.SampleRowCount,
		UniqueSubjectCount: uniqueSubjects,
		DataCategories:     ext.Categories,
		IsSpecificData:     ext.IsSpecificData,
		ConfidenceLevel:    confidence,
		CreatedAt:          now,
	}
	if err := r.stores.Cases.SaveMatchResult(ctx, mr); err != nil {
		return nil, fmt.Errorf("save match result: %w", err)
	}

	return &matchLeakedDataResult{
		MatchResultID:      mr.ID,
		CaseID:             mr.CaseID,
		EvidenceID:         mr.EvidenceID,
		MatchedTable:       mr.MatchedTable,
		MatchedColumns:     mr.MatchedColumns,
		MatchPercentage:    mr.MatchPercentage,
		SampleRowCount:     mr.SampleRowCount,
		UniqueSubjectCount: mr.UniqueSubjectCount,
		TargetTableRows:    totalTargetRows,
		DataCategories:     mr.DataCategories,
		IsSpecificData:     mr.IsSpecificData,
		ConfidenceLevel:    mr.ConfidenceLevel,
		CreatedAt:          mr.CreatedAt,
	}, nil
}

func (r *Registry) resolveEvidence(ctx context.Context, caseID, evidenceID string) (*domain.Evidence, error) {
	if strings.TrimSpace(evidenceID) != "" {
		ev, err := r.stores.Cases.GetEvidenceByID(ctx, evidenceID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return nil, fmt.Errorf("evidence not found: %s", evidenceID)
			}
			return nil, fmt.Errorf("get evidence: %w", err)
		}
		if ev.CaseID != caseID {
			return nil, fmt.Errorf("evidence %s does not belong to case %s", evidenceID, caseID)
		}
		return ev, nil
	}

	evidences, err := r.stores.Cases.ListEvidencesByCase(ctx, caseID)
	if err != nil {
		return nil, fmt.Errorf("list evidences: %w", err)
	}
	if len(evidences) == 0 {
		return nil, fmt.Errorf("no evidence found for case %s", caseID)
	}
	for i := range evidences {
		if evidences[i].Kind == "leaked_file" {
			return &evidences[i], nil
		}
	}
	return &evidences[0], nil
}

func extractFromEvidence(ev *domain.Evidence) extractedIdentifiers {
	emailSet := make(map[string]struct{})
	nikSet := make(map[string]struct{})
	phoneSet := make(map[string]struct{})
	catFlags := make(map[string]bool)
	isSpecific := false

	scanHeaders := func(headers []string) {
		for _, h := range headers {
			lh := strings.ToLower(strings.TrimSpace(h))
			switch {
			case strings.Contains(lh, "nik") || strings.Contains(lh, "ktp"):
				catFlags["identitas_kependudukan_nik"] = true
			case strings.Contains(lh, "email"):
				catFlags["kontak_email"] = true
			case strings.Contains(lh, "phone") || strings.Contains(lh, "hp") || strings.Contains(lh, "telepon") || strings.Contains(lh, "telp"):
				catFlags["kontak_telepon"] = true
			case strings.Contains(lh, "name") || strings.Contains(lh, "nama"):
				catFlags["nama_lengkap"] = true
			case strings.Contains(lh, "rekening") || strings.Contains(lh, "saldo") || strings.Contains(lh, "gaji") || strings.Contains(lh, "kartu") || strings.Contains(lh, "keuangan") || strings.Contains(lh, "amount"):
				catFlags["data_keuangan_pribadi"] = true
				isSpecific = true
			case strings.Contains(lh, "medis") || strings.Contains(lh, "kesehatan") || strings.Contains(lh, "diagnosis"):
				catFlags["data_kesehatan"] = true
				isSpecific = true
			case strings.Contains(lh, "biometrik") || strings.Contains(lh, "sidik_jari"):
				catFlags["data_biometrik"] = true
				isSpecific = true
			case strings.Contains(lh, "anak") || strings.Contains(lh, "child"):
				catFlags["data_anak"] = true
				isSpecific = true
			}
		}
	}

	scanHeaders(ev.Headers)

	rows := ev.ParsedRows
	startIdx := 0
	if len(rows) > 0 && looksLikeHeaderRow(rows[0]) {
		scanHeaders(rows[0])
		startIdx = 1
	}

	sampleCount := 0
	if len(rows) > startIdx {
		for _, row := range rows[startIdx:] {
			if isEmptyRow(row) {
				continue
			}
			sampleCount++
			for _, cell := range row {
				extractTokensFromText(cell, emailSet, nikSet, phoneSet, catFlags)
			}
		}
	} else if strings.TrimSpace(ev.RawPreview) != "" {
		lines := strings.Split(ev.RawPreview, "\n")
		for idx, line := range lines {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" {
				continue
			}
			if idx == 0 && looksLikeHeaderRow(strings.Split(trimmed, ",")) {
				scanHeaders(strings.Split(trimmed, ","))
				continue
			}
			sampleCount++
			extractTokensFromText(trimmed, emailSet, nikSet, phoneSet, catFlags)
		}
	}

	emails := setToSlice(emailSet)
	niks := setToSlice(nikSet)
	phones := setToSlice(phoneSet)

	var categories []string
	for _, cat := range []string{
		"identitas_kependudukan_nik",
		"nama_lengkap",
		"kontak_email",
		"kontak_telepon",
		"data_keuangan_pribadi",
		"data_kesehatan",
		"data_biometrik",
		"data_anak",
	} {
		if catFlags[cat] {
			categories = append(categories, cat)
		}
	}

	return extractedIdentifiers{
		Emails:         emails,
		NIKs:           niks,
		Phones:         phones,
		SampleRowCount: sampleCount,
		Categories:     categories,
		IsSpecificData: isSpecific,
	}
}

func extractTokensFromText(text string, emailSet, nikSet, phoneSet map[string]struct{}, catFlags map[string]bool) {
	for _, m := range reEmail.FindAllString(text, -1) {
		emailSet[strings.ToLower(strings.TrimSpace(m))] = struct{}{}
		catFlags["kontak_email"] = true
	}
	for _, m := range reNIK.FindAllString(text, -1) {
		nikSet[m] = struct{}{}
		catFlags["identitas_kependudukan_nik"] = true
	}
	for _, m := range rePhone.FindAllString(text, -1) {
		norm := normalizePhoneToken(m)
		if norm != "" {
			phoneSet[norm] = struct{}{}
			catFlags["kontak_telepon"] = true
		}
	}
}

func looksLikeHeaderRow(row []string) bool {
	if len(row) == 0 {
		return false
	}
	joined := strings.ToLower(strings.Join(row, " "))
	if reEmail.MatchString(joined) || reNIK.MatchString(joined) {
		return false
	}
	headerHints := []string{"email", "nik", "ktp", "phone", "hp", "telepon", "nama", "name", "full_name", "segment"}
	hits := 0
	for _, h := range headerHints {
		if strings.Contains(joined, h) {
			hits++
		}
	}
	return hits >= 1
}

func isEmptyRow(row []string) bool {
	for _, cell := range row {
		if strings.TrimSpace(cell) != "" {
			return false
		}
	}
	return true
}

func normalizePhoneToken(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	d := b.String()
	if strings.HasPrefix(d, "62") {
		d = "0" + d[2:]
	}
	if !strings.HasPrefix(d, "08") || len(d) < 9 || len(d) > 15 {
		return ""
	}
	return d
}

func setToSlice(m map[string]struct{}) []string {
	if len(m) == 0 {
		return nil
	}
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}
