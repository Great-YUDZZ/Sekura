package httpapi

import (
	"net/http"
	"strings"
	"time"

	"sekura/backend/internal/domain"
	"sekura/backend/internal/repository"
	"sekura/backend/internal/security"
	"sekura/backend/internal/service"
)

// AuthHandler handles login, demo-login, logout, and current-user endpoints.
type AuthHandler struct {
	users          repository.UserRepository
	auth           *security.AuthManager
	audit          *service.AuditLogger
	allowDemoLogin bool
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type demoLoginRequest struct {
	Role  string `json:"role"`
	Email string `json:"email"`
}

// Login authenticates a user by email and password and issues an HttpOnly JWT cookie.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := decodeJSONTolerant(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "format JSON login tidak valid")
		return
	}

	user, err := h.users.GetByEmail(r.Context(), req.Email)
	if err != nil || !security.CheckPassword(user.PasswordHash, req.Password) {
		writeError(w, http.StatusUnauthorized, "email atau password salah")
		return
	}

	h.issueSession(w, r, user, "AUTH_LOGIN")
}

// DemoLogin signs in directly as one of the seeded demo roles (cto, backup_approver, engineer).
func (h *AuthHandler) DemoLogin(w http.ResponseWriter, r *http.Request) {
	if !h.allowDemoLogin {
		writeError(w, http.StatusForbidden, "login cepat demo dinonaktifkan pada mode produksi; gunakan email dan kata sandi")
		return
	}
	var req demoLoginRequest
	if err := decodeJSONTolerant(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "format JSON demo-login tidak valid")
		return
	}

	var (
		user *domain.User
		err  error
	)
	if strings.TrimSpace(req.Email) != "" {
		user, err = h.users.GetByEmail(r.Context(), req.Email)
	} else {
		role := domain.UserRole(strings.ToLower(strings.TrimSpace(req.Role)))
		if role == "" {
			role = domain.RoleCTO
		}
		user, err = h.users.GetByRole(r.Context(), role)
	}
	if err != nil {
		writeError(w, http.StatusNotFound, "akun demo tidak ditemukan")
		return
	}

	h.issueSession(w, r, user, "AUTH_DEMO_LOGIN")
}

// Logout clears the authentication cookie.
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	h.auth.ClearAuthCookie(w)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// Me returns the authenticated user's profile.
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	claims, ok := claimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "sesi tidak valid")
		return
	}
	user, err := h.users.GetByID(r.Context(), claims.UserID)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"user": map[string]any{
				"id":    claims.UserID,
				"email": claims.Email,
				"name":  claims.Name,
				"role":  claims.Role,
			},
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": user})
}

func (h *AuthHandler) issueSession(w http.ResponseWriter, r *http.Request, user *domain.User, action string) {
	const ttl = 24 * time.Hour
	token, err := h.auth.SignToken(user, ttl)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "gagal membuat token sesi")
		return
	}
	h.auth.SetAuthCookie(w, token, int(ttl.Seconds()))

	if h.audit != nil {
		_ = h.audit.Log(r.Context(), nil, user.ID, string(user.Role), action, map[string]any{
			"email": user.Email,
		})
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"user":  user,
		"token": token,
	})
}
