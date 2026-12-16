package tools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"sekura/backend/internal/repository"
)

type countAffectedSubjectsArgs struct {
	CaseID string `json:"case_id"`
}

type countAffectedSubjectsResult struct {
	CaseID                    string    `json:"case_id"`
	VerifiedUniqueSubjects    int       `json:"verified_unique_subjects"`
	EstimatedExposedRows      int       `json:"estimated_exposed_rows"`
	EvidenceCount             int       `json:"evidence_count"`
	MatchResultCount          int       `json:"match_result_count"`
	HasSpecificData           bool      `json:"has_specific_data"`
	UUPDPNotificationRequired bool      `json:"uu_pdp_notification_required"`
	DeadlineHours             int       `json:"deadline_hours"`
	SeverityTier              string    `json:"severity_tier"`
	CheckedAt                 time.Time `json:"checked_at"`
}

func (r *Registry) executeCountAffectedSubjects(ctx context.Context, argsJSON string) (*countAffectedSubjectsResult, error) {
	var args countAffectedSubjectsArgs
	if err := json.Unmarshal([]byte(argsJSON), &args); err != nil {
		return nil, fmt.Errorf("invalid count_affected_subjects args: %w", err)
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

	evidences, err := r.stores.Cases.ListEvidencesByCase(ctx, args.CaseID)
	if err != nil {
		return nil, fmt.Errorf("list evidences: %w", err)
	}

	matchResults, err := r.stores.Cases.ListMatchResultsByCase(ctx, args.CaseID)
	if err != nil {
		return nil, fmt.Errorf("list match results: %w", err)
	}

	emailSet := make(map[string]struct{})
	nikSet := make(map[string]struct{})
	phoneSet := make(map[string]struct{})
	hasSpecific := false

	for i := range evidences {
		ext := extractFromEvidence(&evidences[i])
		for _, e := range ext.Emails {
			emailSet[e] = struct{}{}
		}
		for _, n := range ext.NIKs {
			nikSet[n] = struct{}{}
		}
		for _, p := range ext.Phones {
			phoneSet[p] = struct{}{}
		}
		if ext.IsSpecificData {
			hasSpecific = true
		}
	}

	verifiedUnique := 0
	if len(emailSet) > 0 || len(nikSet) > 0 || len(phoneSet) > 0 {
		matchedIDs, _, _, err := r.stores.Sim.MatchCustomersByEmailsOrNIKs(
			ctx, setToSlice(emailSet), setToSlice(nikSet), setToSlice(phoneSet),
		)
		if err != nil {
			return nil, fmt.Errorf("count unique matched customers: %w", err)
		}
		verifiedUnique = len(matchedIDs)
	}

	for _, mr := range matchResults {
		if mr.IsSpecificData {
			hasSpecific = true
		}
		if mr.UniqueSubjectCount > verifiedUnique {
			verifiedUnique = mr.UniqueSubjectCount
		}
	}

	estimatedExposed := verifiedUnique
	exportReq, err := r.stores.Permits.GetLatestExportRequestByCase(ctx, args.CaseID)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return nil, fmt.Errorf("lookup export request: %w", err)
	}
	if err == nil && exportReq != nil && exportReq.Status != "blocked" && exportReq.RowCount > estimatedExposed {
		estimatedExposed = exportReq.RowCount
	}

	notificationRequired := verifiedUnique > 0 || (exportReq != nil && exportReq.Status != "blocked" && exportReq.RowCount > 0)

	severity := "low"
	switch {
	case verifiedUnique >= 100 || (verifiedUnique > 0 && hasSpecific):
		severity = "critical"
	case verifiedUnique >= 10 || estimatedExposed >= 50:
		severity = "high"
	case verifiedUnique > 0 || estimatedExposed > 0:
		severity = "medium"
	}

	return &countAffectedSubjectsResult{
		CaseID:                    args.CaseID,
		VerifiedUniqueSubjects:    verifiedUnique,
		EstimatedExposedRows:      estimatedExposed,
		EvidenceCount:             len(evidences),
		MatchResultCount:          len(matchResults),
		HasSpecificData:           hasSpecific,
		UUPDPNotificationRequired: notificationRequired,
		DeadlineHours:             72,
		SeverityTier:              severity,
		CheckedAt:                 time.Now().UTC(),
	}, nil
}
