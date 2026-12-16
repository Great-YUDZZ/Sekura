package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"sekura/backend/internal/agent"
	"sekura/backend/internal/domain"
	"sekura/backend/internal/repository"
)

// CaseHandler handles case listing, details, agent investigation triggers, and SSE trace streaming.
type CaseHandler struct {
	stores       *repository.Stores
	orchestrator *agent.Orchestrator
	hub          *agent.SSEHub
}

// ListCases lists all cases ordered by recency, optionally filtered by ?state=.
func (h *CaseHandler) ListCases(w http.ResponseWriter, r *http.Request) {
	cases, err := h.stores.Cases.List(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}

	stateFilter := strings.TrimSpace(r.URL.Query().Get("state"))
	if stateFilter != "" {
		filtered := make([]domain.Case, 0, len(cases))
		for _, c := range cases {
			if strings.EqualFold(string(c.State), stateFilter) {
				filtered = append(filtered, c)
			}
		}
		cases = filtered
	}

	writeJSON(w, http.StatusOK, map[string]any{"cases": cases})
}

// GetCaseDetail returns the full case record together with sanitized evidences,
// match results, manual reports, agent traces, drafts, and audit events.
func (h *CaseHandler) GetCaseDetail(w http.ResponseWriter, r *http.Request) {
	caseID := chi.URLParam(r, "id")
	c, err := h.stores.Cases.GetByID(r.Context(), caseID)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	evidences, _ := h.stores.Cases.ListEvidencesByCase(r.Context(), caseID)
	reports, _ := h.stores.Cases.ListManualReportsByCase(r.Context(), caseID)
	matches, _ := h.stores.Cases.ListMatchResultsByCase(r.Context(), caseID)
	traces, _ := h.stores.Cases.ListAgentTracesByCase(r.Context(), caseID)
	drafts, _ := h.stores.Drafts.ListByCase(r.Context(), caseID)
	exportReq, _ := h.stores.Permits.GetLatestExportRequestByCase(r.Context(), caseID)
	auditEvents, _ := h.stores.Audit.List(r.Context(), &caseID)

	writeJSON(w, http.StatusOK, map[string]any{
		"case":           c,
		"evidences":      evidences,
		"manual_reports": reports,
		"match_results":  matches,
		"traces":         traces,
		"drafts":         drafts,
		"export_request": exportReq,
		"audit_events":   auditEvents,
	})
}

// InvestigateCase starts the bounded agent investigation loop for the given case.
// Pass ?sync=true to wait for completion in tests; default runs asynchronously with SSE streaming.
func (h *CaseHandler) InvestigateCase(w http.ResponseWriter, r *http.Request) {
	caseID := chi.URLParam(r, "id")
	c, err := h.stores.Cases.GetByID(r.Context(), caseID)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	if c.State != domain.StateDugaan && c.State != domain.StateInvestigasi && c.State != domain.StateInsiden {
		writeError(w, http.StatusConflict, fmt.Sprintf("kasus berstatus %s tidak dapat diinvestigasi ulang", c.State))
		return
	}

	if strings.EqualFold(r.URL.Query().Get("sync"), "true") {
		if err := h.orchestrator.InvestigateCase(r.Context(), caseID); err != nil {
			writeServiceError(w, err)
			return
		}
		updated, _ := h.stores.Cases.GetByID(r.Context(), caseID)
		traces, _ := h.stores.Cases.ListAgentTracesByCase(r.Context(), caseID)
		writeJSON(w, http.StatusOK, map[string]any{
			"status": "completed",
			"case":   updated,
			"traces": traces,
		})
		return
	}

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		_ = h.orchestrator.InvestigateCase(ctx, caseID)
	}()

	writeJSON(w, http.StatusAccepted, map[string]any{
		"status":  "started",
		"case_id": caseID,
	})
}

// StreamTraces streams historical and live AgentTrace events via Server-Sent Events (SSE).
func (h *CaseHandler) StreamTraces(w http.ResponseWriter, r *http.Request) {
	caseID := chi.URLParam(r, "id")
	if _, err := h.stores.Cases.GetByID(r.Context(), caseID); err != nil {
		writeServiceError(w, err)
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming SSE tidak didukung server")
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	ch, cancel := h.hub.Subscribe(caseID)
	defer cancel()

	sent := make(map[string]bool)
	existing, err := h.stores.Cases.ListAgentTracesByCase(r.Context(), caseID)
	if err == nil {
		for _, tr := range existing {
			if writeSSETrace(w, tr) {
				sent[tr.ID] = true
				flusher.Flush()
			}
		}
	}

	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case tr, open := <-ch:
			if !open {
				return
			}
			if sent[tr.ID] {
				continue
			}
			if writeSSETrace(w, tr) {
				sent[tr.ID] = true
				flusher.Flush()
			}
		case <-ticker.C:
			_, _ = fmt.Fprint(w, ": keepalive\n\n")
			flusher.Flush()
		}
	}
}

func writeSSETrace(w http.ResponseWriter, tr domain.AgentTrace) bool {
	b, err := json.Marshal(tr)
	if err != nil {
		return false
	}
	_, err = fmt.Fprintf(w, "event: trace\ndata: %s\n\n", string(b))
	return err == nil
}
