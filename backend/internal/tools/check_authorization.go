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

type checkAuthorizationArgs struct {
	CaseID         string `json:"case_id"`
	PermitID       string `json:"permit_id"`
	RequestedTable string `json:"requested_table"`
	RowCount       int    `json:"row_count"`
	Destination    string `json:"destination"`
	IsBreakGlass   bool   `json:"is_break_glass"`
}

type checkAuthorizationResult struct {
	CaseID               string     `json:"case_id,omitempty"`
	PermitID             string     `json:"permit_id,omitempty"`
	Authorized           bool       `json:"authorized"`
	Verdict              string     `json:"verdict"`
	Status               string     `json:"status"`
	Violations           []string   `json:"violations"`
	RequestedTable       string     `json:"requested_table,omitempty"`
	PermittedTable       string     `json:"permitted_table,omitempty"`
	RequestedRows        int        `json:"requested_rows"`
	PermittedMaxRows     int        `json:"permitted_max_rows"`
	RequestedDestination string     `json:"requested_destination,omitempty"`
	PermittedDestination string     `json:"permitted_destination,omitempty"`
	ValidUntil           *time.Time `json:"valid_until,omitempty"`
	UsedAt               *time.Time `json:"used_at,omitempty"`
	IsBreakGlass         bool       `json:"is_break_glass"`
	HasBreakGlassReason  bool       `json:"has_break_glass_reason"`
	CheckedAt            time.Time  `json:"checked_at"`
}

func (r *Registry) executeCheckAuthorization(ctx context.Context, argsJSON string) (*checkAuthorizationResult, error) {
	var args checkAuthorizationArgs
	if err := json.Unmarshal([]byte(argsJSON), &args); err != nil {
		return nil, fmt.Errorf("invalid check_authorization args: %w", err)
	}

	now := time.Now().UTC()
	hasBreakGlassReason := false

	if args.CaseID != "" {
		req, err := r.stores.Permits.GetLatestExportRequestByCase(ctx, args.CaseID)
		if err == nil && req != nil {
			if args.PermitID == "" && req.PermitID != nil {
				args.PermitID = *req.PermitID
			}
			if args.RequestedTable == "" {
				args.RequestedTable = req.TableName
			}
			if args.RowCount == 0 {
				args.RowCount = req.RowCount
			}
			if args.Destination == "" {
				args.Destination = req.Destination
			}
			if !args.IsBreakGlass {
				args.IsBreakGlass = req.IsBreakGlass
			}
			hasBreakGlassReason = strings.TrimSpace(req.BreakGlassReason) != ""
		} else if err != nil && !errors.Is(err, repository.ErrNotFound) {
			return nil, fmt.Errorf("lookup export request for case: %w", err)
		}
	}

	res := &checkAuthorizationResult{
		CaseID:               args.CaseID,
		PermitID:             args.PermitID,
		RequestedTable:       args.RequestedTable,
		RequestedRows:        args.RowCount,
		RequestedDestination: args.Destination,
		IsBreakGlass:         args.IsBreakGlass,
		HasBreakGlassReason:  hasBreakGlassReason,
		Violations:           []string{},
		CheckedAt:            now,
	}

	if strings.TrimSpace(args.PermitID) == "" {
		res.Authorized = false
		res.Verdict = "unauthorized"
		if args.IsBreakGlass {
			res.Status = "break_glass_without_permit"
			res.Violations = append(res.Violations, "no_export_permit_break_glass")
		} else {
			res.Status = "no_permit"
			res.Violations = append(res.Violations, "missing_permit_id")
		}
		return res, nil
	}

	permit, err := r.stores.Permits.GetByID(ctx, args.PermitID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			res.Authorized = false
			res.Verdict = "unauthorized"
			res.Status = "permit_not_found"
			res.Violations = append(res.Violations, "permit_not_found")
			return res, nil
		}
		return nil, fmt.Errorf("get permit %s: %w", args.PermitID, err)
	}

	validUntil := permit.ValidUntil
	res.PermittedTable = permit.TableName
	res.PermittedMaxRows = permit.MaxRows
	res.PermittedDestination = permit.Destination
	res.ValidUntil = &validUntil
	res.UsedAt = permit.UsedAt

	if now.After(permit.ValidUntil) {
		res.Violations = append(res.Violations, "permit_expired")
	}
	if permit.UsedAt != nil {
		res.Violations = append(res.Violations, "permit_already_used")
	}
	if args.RequestedTable != "" && !strings.EqualFold(strings.TrimSpace(permit.TableName), strings.TrimSpace(args.RequestedTable)) {
		res.Violations = append(res.Violations, "table_mismatch")
	}
	if args.Destination != "" && !strings.EqualFold(strings.TrimSpace(permit.Destination), strings.TrimSpace(args.Destination)) {
		res.Violations = append(res.Violations, "destination_mismatch")
	}
	if args.RowCount > permit.MaxRows {
		res.Violations = append(res.Violations, "row_limit_exceeded")
	}

	if len(res.Violations) == 0 {
		res.Authorized = true
		res.Verdict = "authorized"
		res.Status = "valid"
	} else {
		res.Authorized = false
		res.Verdict = "unauthorized"
		res.Status = res.Violations[0]
	}

	return res, nil
}
