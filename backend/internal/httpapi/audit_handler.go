package httpapi

import (
	"net/http"
	"strings"

	"sekura/backend/internal/repository"
	"sekura/backend/internal/service"
)

// AuditHandler exposes hash-chained audit logs, verification, and the simulated dispatched inbox.
type AuditHandler struct {
	audit  *service.AuditLogger
	drafts repository.DraftRepository
}

// ListAuditEvents returns audit events, optionally filtered by ?case_id=.
func (h *AuditHandler) ListAuditEvents(w http.ResponseWriter, r *http.Request) {
	var caseIDPtr *string
	if cid := strings.TrimSpace(r.URL.Query().Get("case_id")); cid != "" {
		caseIDPtr = &cid
	}

	events, err := h.audit.List(r.Context(), caseIDPtr)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"events": events,
		"count":  len(events),
	})
}

// VerifyAuditChain verifies the SHA-256 hash chain across all audit events.
func (h *AuditHandler) VerifyAuditChain(w http.ResponseWriter, r *http.Request) {
	valid, brokenIdx, reason, total, err := h.audit.VerifyChain(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"valid":        valid,
		"broken_index": brokenIdx,
		"reason":       reason,
		"total_events": total,
	})
}

// ListInbox lists all dispatched notifications in the simulated regulator/subject inbox.
func (h *AuditHandler) ListInbox(w http.ResponseWriter, r *http.Request) {
	notices, err := h.drafts.ListDispatchedNotices(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"notices": notices,
		"count":   len(notices),
	})
}
