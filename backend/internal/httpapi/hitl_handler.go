package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"sekura/backend/internal/repository"
	"sekura/backend/internal/service"
)

// HITLHandler exposes HITL 1 (case decision) and HITL 2 (draft approve/reject) endpoints.
type HITLHandler struct {
	hitl   *service.HITLService
	drafts repository.DraftRepository
}

type decideCaseRequest struct {
	Decision string `json:"decision"`
	Reason   string `json:"reason"`
}

type draftDecisionRequest struct {
	Reason string `json:"reason"`
}

// DecideCase applies HITL 1 classification (sah, nyaris_bocor, insiden, selidiki_lagi) with SoD enforcement.
func (h *HITLHandler) DecideCase(w http.ResponseWriter, r *http.Request) {
	claims, ok := claimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "autentikasi diperlukan")
		return
	}

	caseID := chi.URLParam(r, "id")
	var req decideCaseRequest
	if err := decodeJSONTolerant(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "format JSON keputusan tidak valid")
		return
	}

	updated, err := h.hitl.DecideCase(r.Context(), caseID, claims.UserID, claims.Role, req.Decision, req.Reason)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"case": updated})
}

// ApproveDraft approves a notice draft bound to its exact SHA-256 content_hash (HITL 2).
func (h *HITLHandler) ApproveDraft(w http.ResponseWriter, r *http.Request) {
	h.handleDraftApproval(w, r, true)
}

// RejectDraft rejects a notice draft and returns the case state to draf_disusun.
func (h *HITLHandler) RejectDraft(w http.ResponseWriter, r *http.Request) {
	h.handleDraftApproval(w, r, false)
}

func (h *HITLHandler) handleDraftApproval(w http.ResponseWriter, r *http.Request, approve bool) {
	claims, ok := claimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "autentikasi diperlukan")
		return
	}

	draftID := chi.URLParam(r, "id")
	var req draftDecisionRequest
	if r.Body != nil {
		_ = decodeJSONTolerant(r, &req)
	}

	draft, approval, err := h.hitl.ApproveOrRejectDraft(r.Context(), draftID, claims.UserID, claims.Role, approve, req.Reason)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	payload := map[string]any{
		"draft":    draft,
		"approval": approval,
	}
	if approve && approval != nil {
		payload["hitl_token"] = approval.ID
	}
	writeJSON(w, http.StatusOK, payload)
}
