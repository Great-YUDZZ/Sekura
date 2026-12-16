package tools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"

	"sekura/backend/internal/repository"
)

type getAccessHistoryArgs struct {
	CaseID    string `json:"case_id"`
	UserID    string `json:"user_id"`
	HoursBack int    `json:"hours_back"`
}

type accessLogSummaryItem struct {
	ID        string    `json:"id"`
	SourceIP  string    `json:"source_ip"`
	GeoLabel  string    `json:"geo_label"`
	Action    string    `json:"action"`
	Success   bool      `json:"success"`
	IsForeign bool      `json:"is_foreign"`
	CreatedAt time.Time `json:"created_at"`
}

type getAccessHistoryResult struct {
	CaseID          string                 `json:"case_id,omitempty"`
	UserID          string                 `json:"user_id"`
	WindowHours     int                    `json:"window_hours"`
	TotalEvents     int                    `json:"total_events"`
	FailedLogins    int                    `json:"failed_logins"`
	ForeignIPEvents int                    `json:"foreign_ip_events"`
	UniqueIPs       []string               `json:"unique_ips"`
	SuspiciousFlags []string               `json:"suspicious_flags"`
	RiskLevel       string                 `json:"risk_level"`
	RecentEvents    []accessLogSummaryItem `json:"recent_events"`
	CheckedAt       time.Time              `json:"checked_at"`
}

func (r *Registry) executeGetAccessHistory(ctx context.Context, argsJSON string) (*getAccessHistoryResult, error) {
	var args getAccessHistoryArgs
	if err := json.Unmarshal([]byte(argsJSON), &args); err != nil {
		return nil, fmt.Errorf("invalid get_access_history args: %w", err)
	}

	userID := strings.TrimSpace(args.UserID)
	if userID == "" && strings.TrimSpace(args.CaseID) != "" {
		c, err := r.stores.Cases.GetByID(ctx, args.CaseID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return nil, fmt.Errorf("case not found: %s", args.CaseID)
			}
			return nil, fmt.Errorf("lookup case: %w", err)
		}
		userID = strings.TrimSpace(c.InvolvedUserID)
	}
	if userID == "" {
		return nil, fmt.Errorf("user_id or valid case_id with involved_user_id is required")
	}

	hoursBack := args.HoursBack
	if hoursBack <= 0 {
		hoursBack = 72
	}
	if hoursBack > 720 {
		hoursBack = 720
	}

	now := time.Now().UTC()
	since := now.Add(-time.Duration(hoursBack) * time.Hour)

	logs, err := r.stores.Sim.ListAccessLogsByUser(ctx, userID, since)
	if err != nil {
		return nil, fmt.Errorf("list access logs: %w", err)
	}

	ipSeen := make(map[string]struct{})
	var uniqueIPs []string
	failedCount := 0
	foreignCount := 0
	bulkAttempt := false
	events := make([]accessLogSummaryItem, 0, len(logs))

	for _, l := range logs {
		if _, ok := ipSeen[l.SourceIP]; !ok {
			ipSeen[l.SourceIP] = struct{}{}
			uniqueIPs = append(uniqueIPs, l.SourceIP)
		}
		if !l.Success {
			failedCount++
		}
		foreign := isForeignAccess(l.SourceIP, l.GeoLabel)
		if foreign {
			foreignCount++
		}
		lowerAction := strings.ToLower(l.Action)
		if strings.Contains(lowerAction, "bulk_export") || strings.Contains(lowerAction, "target_sim") {
			bulkAttempt = true
		}

		events = append(events, accessLogSummaryItem{
			ID:        l.ID,
			SourceIP:  l.SourceIP,
			GeoLabel:  l.GeoLabel,
			Action:    l.Action,
			Success:   l.Success,
			IsForeign: foreign,
			CreatedAt: l.CreatedAt,
		})
	}

	flags := []string{}
	if failedCount > 0 {
		flags = append(flags, "failed_login_detected")
	}
	if foreignCount > 0 {
		flags = append(flags, "foreign_ip_activity")
	}
	if bulkAttempt && foreignCount > 0 {
		flags = append(flags, "foreign_sensitive_table_access")
	}

	riskLevel := "normal"
	if foreignCount > 0 && (failedCount > 0 || bulkAttempt) {
		riskLevel = "critical"
	} else if foreignCount > 0 || failedCount >= 2 {
		riskLevel = "high"
	} else if failedCount == 1 {
		riskLevel = "medium"
	}

	if uniqueIPs == nil {
		uniqueIPs = []string{}
	}

	return &getAccessHistoryResult{
		CaseID:          args.CaseID,
		UserID:          userID,
		WindowHours:     hoursBack,
		TotalEvents:     len(logs),
		FailedLogins:    failedCount,
		ForeignIPEvents: foreignCount,
		UniqueIPs:       uniqueIPs,
		SuspiciousFlags: flags,
		RiskLevel:       riskLevel,
		RecentEvents:    events,
		CheckedAt:       now,
	}, nil
}

func isForeignAccess(sourceIP, geoLabel string) bool {
	geoLower := strings.ToLower(geoLabel)
	if strings.Contains(geoLower, ", id") ||
		strings.Contains(geoLower, "indonesia") ||
		strings.Contains(geoLower, "jakarta") ||
		strings.Contains(geoLower, "internal") {
		return false
	}
	ip := net.ParseIP(strings.TrimSpace(sourceIP))
	if ip != nil && (ip.IsPrivate() || ip.IsLoopback()) {
		return false
	}
	return true
}
