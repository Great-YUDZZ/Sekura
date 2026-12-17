package httpapi

import (
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"sekura/backend/internal/domain"
	"sekura/backend/internal/repository"
	"sekura/backend/internal/security"
	"sekura/backend/internal/service"
)

// UserHandler mengelola daftar dan pembuatan akun anggota tim (khusus CTO / Approver Cadangan).
type UserHandler struct {
	users repository.UserRepository
	audit *service.AuditLogger
}

type createUserRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	Password string `json:"password"`
}

// ListUsers mengembalikan seluruh pengguna organisasi tanpa hash kata sandi.
func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.users.List(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"users": users})
}

// CreateUser membuat akun anggota tim baru dengan validasi role, email unik, dan audit log.
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	claims, ok := claimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "sesi autentikasi tidak valid")
		return
	}

	var req createUserRequest
	if err := decodeJSONTolerant(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "format JSON pengguna tidak valid")
		return
	}

	name := strings.TrimSpace(req.Name)
	email := strings.ToLower(strings.TrimSpace(req.Email))
	role := domain.UserRole(strings.ToLower(strings.TrimSpace(req.Role)))

	if name == "" {
		writeError(w, http.StatusBadRequest, "nama lengkap wajib diisi")
		return
	}
	if email == "" || !strings.Contains(email, "@") {
		writeError(w, http.StatusBadRequest, "format email tidak valid")
		return
	}
	if role != domain.RoleCTO && role != domain.RoleBackupApprover && role != domain.RoleEngineer {
		writeError(w, http.StatusBadRequest, "role harus salah satu dari: cto, backup_approver, engineer")
		return
	}
	if len(req.Password) < 8 {
		writeError(w, http.StatusBadRequest, "kata sandi minimal 8 karakter")
		return
	}

	if existing, err := h.users.GetByEmail(r.Context(), email); err == nil && existing != nil {
		writeError(w, http.StatusConflict, "email sudah terdaftar pada organisasi ini")
		return
	}

	hash, err := security.HashPassword(req.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "gagal memproses kata sandi")
		return
	}

	newUser := &domain.User{
		ID:           "usr-" + string(role) + "-" + uuid.NewString()[:8],
		Email:        email,
		Name:         name,
		Role:         role,
		PasswordHash: hash,
		CreatedAt:    time.Now().UTC(),
	}
	if err := h.users.Create(r.Context(), newUser); err != nil {
		writeServiceError(w, err)
		return
	}

	if h.audit != nil {
		_ = h.audit.Log(r.Context(), nil, claims.UserID, string(claims.Role), "USER_CREATED", map[string]any{
			"new_user_id": newUser.ID,
			"email":       newUser.Email,
			"role":        string(newUser.Role),
		})
	}

	writeJSON(w, http.StatusCreated, map[string]any{"user": newUser})
}
