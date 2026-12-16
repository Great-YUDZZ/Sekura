package security

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"sekura/backend/internal/domain"
)

const CookieName = "sekura_token"

var (
	ErrEmptyPassword = errors.New("password tidak boleh kosong")
	ErrMissingToken  = errors.New("token autentikasi tidak ditemukan")
	ErrInvalidToken  = errors.New("token autentikasi tidak valid")
)

// HashPassword hashes a plaintext password with bcrypt.
func HashPassword(password string) (string, error) {
	if password == "" {
		return "", ErrEmptyPassword
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashed), nil
}

// CheckPassword verifies a plaintext password against a stored bcrypt hash.
func CheckPassword(hash, password string) bool {
	if hash == "" || password == "" {
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// Claims represents the JWT payload issued for authenticated Sekura users.
type Claims struct {
	UserID string          `json:"user_id"`
	Email  string          `json:"email"`
	Name   string          `json:"name"`
	Role   domain.UserRole `json:"role"`
	jwt.RegisteredClaims
}

// AuthManager handles JWT signing, verification, and HTTP cookie lifecycle.
type AuthManager struct {
	secret       []byte
	cookieSecure bool
}

// NewAuthManager constructs an AuthManager configured with the HMAC secret and cookie security flag.
func NewAuthManager(secret string, cookieSecure bool) *AuthManager {
	return &AuthManager{
		secret:       []byte(secret),
		cookieSecure: cookieSecure,
	}
}

// SignToken creates a signed HS256 JWT for the given user.
func (m *AuthManager) SignToken(user *domain.User, ttl time.Duration) (string, error) {
	if user == nil {
		return "", errors.New("user wajib diisi")
	}
	if len(m.secret) == 0 {
		return "", errors.New("jwt secret belum dikonfigurasi")
	}
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}

	now := time.Now().UTC()
	claims := Claims{
		UserID: user.ID,
		Email:  user.Email,
		Name:   user.Name,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   user.ID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(m.secret)
}

// VerifyToken parses and validates an HS256 JWT string and returns its Claims.
func (m *AuthManager) VerifyToken(tokenStr string) (*Claims, error) {
	if strings.TrimSpace(tokenStr) == "" {
		return nil, ErrMissingToken
	}

	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("%w: metode signing tidak diizinkan", ErrInvalidToken)
		}
		return m.secret, nil
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}
	if !token.Valid {
		return nil, ErrInvalidToken
	}
	return claims, nil
}

// SetAuthCookie writes the HttpOnly authentication cookie to the HTTP response.
func (m *AuthManager) SetAuthCookie(w http.ResponseWriter, token string, maxAgeSeconds int) {
	if maxAgeSeconds <= 0 {
		maxAgeSeconds = int((24 * time.Hour).Seconds())
	}
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   maxAgeSeconds,
		HttpOnly: true,
		Secure:   m.cookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

// ClearAuthCookie expires the authentication cookie immediately.
func (m *AuthManager) ClearAuthCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		Expires:  time.Unix(0, 0).UTC(),
		HttpOnly: true,
		Secure:   m.cookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

// ExtractClaims extracts and validates JWT claims from the sekura_token cookie or Bearer header.
func (m *AuthManager) ExtractClaims(r *http.Request) (*Claims, error) {
	if cookie, err := r.Cookie(CookieName); err == nil && strings.TrimSpace(cookie.Value) != "" {
		return m.VerifyToken(cookie.Value)
	}

	authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
	if strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
		tokenStr := strings.TrimSpace(authHeader[len("bearer "):])
		if tokenStr != "" {
			return m.VerifyToken(tokenStr)
		}
	}

	return nil, ErrMissingToken
}
