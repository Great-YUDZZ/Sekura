package config

import (
	"os"
	"strconv"
	"strings"
)

// Config holds application runtime configuration loaded from environment variables.
type Config struct {
	Port         string
	CORSOrigin   string
	StorageMode  string
	DBURLApp     string
	DBURLSimRO   string
	JWTSecret      string
	CookieSecure   bool
	SetupToken     string
	AllowDemoLogin bool
	GeminiAPIKey   string
	GeminiModel    string
}

// Load reads configuration from environment variables with safe development defaults.
func Load() Config {
	return Config{
		Port:           getEnv("PORT", "8080"),
		CORSOrigin:     getEnv("CORS_ORIGIN", "http://localhost:5173"),
		StorageMode:    getEnv("STORAGE_MODE", "postgres"),
		DBURLApp:       getEnv("DB_URL_APP", "postgres://sekura_app_rw:sekura_app_pass@localhost:5432/sekura_db?sslmode=disable"),
		DBURLSimRO:     getEnv("DB_URL_SIM_RO", "postgres://sekura_sim_ro:sekura_sim_pass@localhost:5432/sekura_db?sslmode=disable"),
		JWTSecret:      getEnv("JWT_SECRET", "sekura-dev-secret-ganti-di-produksi-minimal-32-karakter"),
		CookieSecure:   getEnvBool("COOKIE_SECURE", false),
		SetupToken:     getEnv("SEKURA_SETUP_TOKEN", ""),
		AllowDemoLogin: getEnvBool("ALLOW_DEMO_LOGIN", true),
		GeminiAPIKey:   getEnv("GEMINI_API_KEY", ""),
		GeminiModel:    getEnv("GEMINI_MODEL", "gemini-2.5-flash"),
	}
}

func getEnv(key, fallback string) string {
	val := strings.TrimSpace(os.Getenv(key))
	if val == "" {
		return fallback
	}
	return val
}

func getEnvBool(key string, fallback bool) bool {
	val := strings.TrimSpace(os.Getenv(key))
	if val == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(val)
	if err != nil {
		return fallback
	}
	return parsed
}
