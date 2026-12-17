package httpapi

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"sekura/backend/internal/repository"
	"sekura/backend/internal/service"
)

// DraftHandler handles notice draft creation, editing, dispatch, and PDF export.
type DraftHandler struct {
	hitl       *service.HITLService
	dispatcher *service.DispatcherService
	cases      repository.CaseRepository
	drafts     repository.DraftRepository
}

type draftPayloadRequest struct {
	RecipientType string   `json:"recipient_type"`
	RecipientAddr string   `json:"recipient_addr"`
	Subject       string   `json:"subject"`
	BodyMarkdown  string   `json:"body_markdown"`
	EvidenceRefs  []string `json:"evidence_refs"`
}

// ListCaseDrafts returns all draft versions for a case.
func (h *DraftHandler) ListCaseDrafts(w http.ResponseWriter, r *http.Request) {
	caseID := chi.URLParam(r, "id")
	if _, err := h.cases.GetByID(r.Context(), caseID); err != nil {
		writeServiceError(w, err)
		return
	}
	drafts, err := h.drafts.ListByCase(r.Context(), caseID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"drafts": drafts})
}

// CreateDraft creates a new notice draft for an incident case.
func (h *DraftHandler) CreateDraft(w http.ResponseWriter, r *http.Request) {
	claims, ok := claimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "autentikasi diperlukan")
		return
	}
	caseID := chi.URLParam(r, "id")

	var req draftPayloadRequest
	if err := decodeJSONTolerant(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "format JSON draf tidak valid")
		return
	}

	draft, err := h.hitl.CreateDraft(
		r.Context(),
		caseID,
		claims.UserID,
		claims.Role,
		req.RecipientType,
		req.RecipientAddr,
		req.Subject,
		req.BodyMarkdown,
		req.EvidenceRefs,
	)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"draft": draft})
}

// GetDraft retrieves a single draft along with its approval history.
func (h *DraftHandler) GetDraft(w http.ResponseWriter, r *http.Request) {
	draftID := chi.URLParam(r, "id")
	draft, err := h.drafts.GetByID(r.Context(), draftID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	approvals, _ := h.drafts.ListApprovalsByDraft(r.Context(), draftID)
	writeJSON(w, http.StatusOK, map[string]any{
		"draft":     draft,
		"approvals": approvals,
	})
}

// EditDraft creates a new draft version, recomputes content_hash, and resets state to draf_disusun.
func (h *DraftHandler) EditDraft(w http.ResponseWriter, r *http.Request) {
	claims, ok := claimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "autentikasi diperlukan")
		return
	}
	draftID := chi.URLParam(r, "id")

	var req draftPayloadRequest
	if err := decodeJSONTolerant(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "format JSON edit draf tidak valid")
		return
	}

	newDraft, err := h.hitl.EditDraft(
		r.Context(),
		draftID,
		claims.UserID,
		claims.Role,
		req.RecipientType,
		req.RecipientAddr,
		req.Subject,
		req.BodyMarkdown,
		req.EvidenceRefs,
	)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"draft": newDraft})
}

type dispatchDraftRequest struct {
	HITLToken string `json:"hitl_token"`
}

// DispatchDraft dispatches an approved draft to the simulated inbox after verifying hitl_token, SoD, and content_hash.
func (h *DraftHandler) DispatchDraft(w http.ResponseWriter, r *http.Request) {
	claims, ok := claimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "autentikasi diperlukan")
		return
	}
	draftID := chi.URLParam(r, "id")

	var req dispatchDraftRequest
	if r.Body != nil {
		_ = decodeJSONTolerant(r, &req)
	}
	hitlToken := strings.TrimSpace(req.HITLToken)
	if hitlToken == "" {
		hitlToken = strings.TrimSpace(r.Header.Get("X-Sekura-HITL-Token"))
	}

	notice, err := h.dispatcher.DispatchNotice(r.Context(), draftID, hitlToken, claims.UserID, claims.Role)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"notice": notice})
}

// DownloadPDF renders the notification draft and case metadata as a downloadable PDF.
func (h *DraftHandler) DownloadPDF(w http.ResponseWriter, r *http.Request) {
	draftID := chi.URLParam(r, "id")
	draft, err := h.drafts.GetByID(r.Context(), draftID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	c, err := h.cases.GetByID(r.Context(), draft.CaseID)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	pdfBytes, err := service.GenerateNoticePDF(draft, c)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="sekura-notice-%s-v%d.pdf"`, draft.ID, draft.Version))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(pdfBytes)
}
