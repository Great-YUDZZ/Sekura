package httpapi

import (
	"crypto/subtle"
	"errors"
	"net/http"
	"strings"

	"sekura/backend/internal/domain"
	"sekura/backend/internal/security"
	"sekura/backend/internal/service"
)

type SetupHandler struct {
	setup          *service.SetupService
	auth           *security.AuthManager
	setupToken     string
	allowDemoLogin bool
}

type testDBRequest struct {
	DBMode      string `json:"db_mode"`
	TargetDBURL string `json:"target_db_url"`
}

type testLLMRequest struct {
	AIProvider string `json:"ai_provider"`
	AIBaseURL  string `json:"ai_base_url"`
	AIModel    string `json:"ai_model"`
	AIAPIKey   string `json:"ai_api_key"`
}

// GetStatus mengembalikan status setup organisasi (aman dipanggil sebelum login).
func (h *SetupHandler) GetStatus(w http.ResponseWriter, r *http.Request) {
	status, err := h.setup.GetStatus(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	status.SetupTokenRequired = strings.TrimSpace(h.setupToken) != ""
	status.DemoLoginEnabled = h.allowDemoLogin
	writeJSON(w, http.StatusOK, status)
}

func (h *SetupHandler) verifyFirstRunToken(r *http.Request) (int, string) {
	expected := strings.TrimSpace(h.setupToken)
	if expected == "" {
		return 0, ""
	}
	provided := strings.TrimSpace(r.Header.Get("X-Sekura-Setup-Token"))
	if provided == "" {
		return http.StatusForbidden, "token setup awal (X-Sekura-Setup-Token) wajib diisi"
	}
	if subtle.ConstantTimeCompare([]byte(provided), []byte(expected)) != 1 {
		return http.StatusForbidden, "token setup awal tidak valid"
	}
	return 0, ""
}

// authorizeSetupMutation memastikan mutasi setup hanya diizinkan saat first-run
// (setup_completed == false dengan setup token jika dikonfigurasi) atau oleh pengguna login ber-role CTO / Approver Cadangan.
func (h *SetupHandler) authorizeSetupMutation(r *http.Request) (*security.Claims, int, string) {
	status, err := h.setup.GetStatus(r.Context())
	if err != nil {
		return nil, http.StatusInternalServerError, err.Error()
	}
	if !status.SetupCompleted {
		if code, msg := h.verifyFirstRunToken(r); code != 0 {
			return nil, code, msg
		}
		return nil, 0, ""
	}
	claims, err := h.auth.ExtractClaims(r)
	if err != nil {
		return nil, http.StatusUnauthorized, "login sebagai CTO atau Approver Cadangan diperlukan untuk menguji atau mengubah integrasi"
	}
	if !domain.IsApproverRole(claims.Role) {
		return nil, http.StatusForbidden, "hanya CTO atau Approver Cadangan yang dapat mengakses konfigurasi integrasi"
	}
	return claims, 0, ""
}

// TestDB menguji koneksi database target dan memverifikasi status Read-Only.
func (h *SetupHandler) TestDB(w http.ResponseWriter, r *http.Request) {
	if _, code, msg := h.authorizeSetupMutation(r); code != 0 {
		writeError(w, code, msg)
		return
	}
	var req testDBRequest
	if err := decodeJSONTolerant(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "format JSON tidak valid")
		return
	}
	res, err := h.setup.TestTargetDB(r.Context(), req.DBMode, req.TargetDBURL)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// TestLLM menguji koneksi ke Gemini API, OpenAI-Compatible, atau MockProvider.
func (h *SetupHandler) TestLLM(w http.ResponseWriter, r *http.Request) {
	if _, code, msg := h.authorizeSetupMutation(r); code != 0 {
		writeError(w, code, msg)
		return
	}
	var req testLLMRequest
	if err := decodeJSONTolerant(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "format JSON tidak valid")
		return
	}
	res, err := h.setup.TestAIProvider(r.Context(), req.AIProvider, req.AIBaseURL, req.AIModel, req.AIAPIKey)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// CompleteSetup menyelesaikan onboarding pertama kali (hanya saat setup_completed == false).
func (h *SetupHandler) CompleteSetup(w http.ResponseWriter, r *http.Request) {
	if code, msg := h.verifyFirstRunToken(r); code != 0 {
		writeError(w, code, msg)
		return
	}
	var req service.SetupUpdateInput
	if err := decodeJSONTolerant(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "format JSON setup tidak valid")
		return
	}
	res, err := h.setup.CompleteSetup(r.Context(), req)
	if err != nil {
		if errors.Is(err, service.ErrSetupAlreadyCompleted) {
			writeError(w, http.StatusConflict, err.Error())
			return
		}
		if errors.Is(err, service.ErrSetupValidation) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// UpdateSettings memperbarui pengaturan organisasi dan melakukan hot-reload runtime (khusus CTO / Backup Approver).
func (h *SetupHandler) UpdateSettings(w http.ResponseWriter, r *http.Request) {
	claims, ok := claimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "sesi autentikasi tidak valid")
		return
	}
	var req service.SetupUpdateInput
	if err := decodeJSONTolerant(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "format JSON pengaturan tidak valid")
		return
	}
	res, err := h.setup.UpdateSettings(r.Context(), claims.UserID, claims.Role, req)
	if err != nil {
		if errors.Is(err, service.ErrSetupForbidden) {
			writeError(w, http.StatusForbidden, err.Error())
			return
		}
		if errors.Is(err, service.ErrSetupValidation) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}
