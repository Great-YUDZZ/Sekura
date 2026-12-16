package httpapi

import (
	"io"
	"net/http"
	"strings"
	"time"

	"sekura/backend/internal/domain"
	"sekura/backend/internal/service"
)

// GateHandler manages export permits, export gate checks, break-glass overrides, and manual reports.
type GateHandler struct {
	gate   *service.GateService
	report *service.ReportService
}

type createPermitRequest struct {
	TableName   string `json:"table_name"`
	MaxRows     int    `json:"max_rows"`
	Destination string `json:"destination"`
	ValidHours  int    `json:"valid_hours"`
}

type exportGateRequest struct {
	PermitID    string `json:"permit_id"`
	TableName   string `json:"table_name"`
	RowCount    int    `json:"row_count"`
	Destination string `json:"destination"`
	SourceIP    string `json:"source_ip"`
}

type breakGlassRequest struct {
	TableName   string `json:"table_name"`
	RowCount    int    `json:"row_count"`
	Destination string `json:"destination"`
	SourceIP    string `json:"source_ip"`
	Reason      string `json:"reason"`
}

type manualReportJSONRequest struct {
	SourceType   string `json:"source_type"`
	DiscoveredAt string `json:"discovered_at"`
	Description  string `json:"description"`
	Filename     string `json:"filename"`
	FileContent  string `json:"file_content"`
}

// ListPermits returns all export permits.
func (h *GateHandler) ListPermits(w http.ResponseWriter, r *http.Request) {
	permits, err := h.gate.ListPermits(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"permits": permits})
}

// CreatePermit issues a new one-time export permit (restricted to CTO / Backup Approver).
func (h *GateHandler) CreatePermit(w http.ResponseWriter, r *http.Request) {
	claims, ok := claimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "autentikasi diperlukan")
		return
	}
	if !domain.IsApproverRole(claims.Role) {
		writeError(w, http.StatusForbidden, "hanya CTO atau Backup Approver yang dapat menerbitkan permit")
		return
	}

	var req createPermitRequest
	if err := decodeJSONTolerant(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "format JSON permit tidak valid")
		return
	}
	p, err := h.gate.CreatePermit(r.Context(), claims.UserID, string(claims.Role), req.TableName, req.Destination, req.MaxRows, req.ValidHours)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"permit": p})
}

// EvaluateExport evaluates an export attempt against ExportPermit rules.
func (h *GateHandler) EvaluateExport(w http.ResponseWriter, r *http.Request) {
	claims, ok := claimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "autentikasi diperlukan")
		return
	}

	var req exportGateRequest
	if err := decodeJSONTolerant(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "format JSON export gate tidak valid")
		return
	}
	ip := strings.TrimSpace(req.SourceIP)
	if ip == "" {
		ip = r.RemoteAddr
	}

	res, err := h.gate.EvaluateExport(r.Context(), service.ExportInput{
		PermitID:    req.PermitID,
		RequestedBy: claims.UserID,
		ActorRole:   claims.Role,
		TableName:   req.TableName,
		RowCount:    req.RowCount,
		Destination: req.Destination,
		SourceIP:    ip,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// TriggerBreakGlass processes an emergency export override with mandatory >=20 char justification.
func (h *GateHandler) TriggerBreakGlass(w http.ResponseWriter, r *http.Request) {
	claims, ok := claimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "autentikasi diperlukan")
		return
	}

	var req breakGlassRequest
	if err := decodeJSONTolerant(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "format JSON break-glass tidak valid")
		return
	}
	ip := strings.TrimSpace(req.SourceIP)
	if ip == "" {
		ip = r.RemoteAddr
	}

	res, err := h.gate.TriggerBreakGlass(r.Context(), service.BreakGlassInput{
		RequestedBy: claims.UserID,
		ActorRole:   claims.Role,
		TableName:   req.TableName,
		RowCount:    req.RowCount,
		Destination: req.Destination,
		SourceIP:    ip,
		Reason:      req.Reason,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

// SubmitManualReport accepts multipart CSV/TXT uploads (max 5MB) or JSON payloads.
func (h *GateHandler) SubmitManualReport(w http.ResponseWriter, r *http.Request) {
	claims, ok := claimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "autentikasi diperlukan")
		return
	}

	var input service.ManualReportInput
	input.ReporterID = claims.UserID
	input.ActorRole = claims.Role

	ct := strings.ToLower(r.Header.Get("Content-Type"))
	if strings.HasPrefix(ct, "multipart/form-data") {
		r.Body = http.MaxBytesReader(w, r.Body, service.MaxManualReportBytes+1024*1024)
		if err := r.ParseMultipartForm(service.MaxManualReportBytes); err != nil {
			writeError(w, http.StatusBadRequest, "gagal membaca form upload (maks 5MB): "+err.Error())
			return
		}
		input.SourceType = r.FormValue("source_type")
		input.Description = r.FormValue("description")
		if ts := strings.TrimSpace(r.FormValue("discovered_at")); ts != "" {
			if parsed, err := time.Parse(time.RFC3339, ts); err == nil {
				input.DiscoveredAt = parsed
			}
		}

		file, header, err := r.FormFile("file")
		if err == nil {
			defer file.Close()
			data, readErr := io.ReadAll(io.LimitReader(file, service.MaxManualReportBytes+1))
			if readErr != nil {
				writeError(w, http.StatusBadRequest, "gagal membaca file upload")
				return
			}
			input.Filename = header.Filename
			input.FileBytes = data
		}
	} else {
		var req manualReportJSONRequest
		if err := decodeJSONTolerant(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, "format JSON laporan manual tidak valid")
			return
		}
		input.SourceType = req.SourceType
		input.Description = req.Description
		input.Filename = req.Filename
		if req.FileContent != "" {
			input.FileBytes = []byte(req.FileContent)
			if input.Filename == "" {
				input.Filename = "report.csv"
			}
		}
		if ts := strings.TrimSpace(req.DiscoveredAt); ts != "" {
			if parsed, err := time.Parse(time.RFC3339, ts); err == nil {
				input.DiscoveredAt = parsed
			}
		}
	}

	res, err := h.report.SubmitManualReport(r.Context(), input)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	status := http.StatusCreated
	if res.Deduplicated {
		status = http.StatusOK
	}
	writeJSON(w, status, res)
}
