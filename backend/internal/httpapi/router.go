package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"sekura/backend/internal/agent"
	"sekura/backend/internal/domain"
	"sekura/backend/internal/repository"
	"sekura/backend/internal/security"
	"sekura/backend/internal/service"
)

type claimsContextKey struct{}

// Dependencies bundles all services and repositories required by the HTTP API.
type Dependencies struct {
	Stores       *repository.Stores
	Auth         *security.AuthManager
	Gate         *service.GateService
	Report       *service.ReportService
	HITL         *service.HITLService
	Dispatcher   *service.DispatcherService
	Audit        *service.AuditLogger
	Setup        *service.SetupService
	Orchestrator *agent.Orchestrator
	SSEHub       *agent.SSEHub
	CORSOrigin     string
	StorageMode    string
	LLMProvider    string
	LLMNameFunc    func() string
	SetupToken     string
	AllowDemoLogin *bool
}

// NewRouter builds the Chi router with CORS, logging, auth middleware, and all Sekura API routes.
func NewRouter(deps Dependencies) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(corsMiddleware(deps.CORSOrigin))

	allowDemo := true
	if deps.AllowDemoLogin != nil {
		allowDemo = *deps.AllowDemoLogin
	}

	authH := &AuthHandler{
		users:          deps.Stores.Users,
		auth:           deps.Auth,
		audit:          deps.Audit,
		allowDemoLogin: allowDemo,
	}
	userH := &UserHandler{users: deps.Stores.Users, audit: deps.Audit}
	gateH := &GateHandler{gate: deps.Gate, report: deps.Report}
	caseH := &CaseHandler{
		stores:       deps.Stores,
		orchestrator: deps.Orchestrator,
		hub:          deps.SSEHub,
	}
	hitlH := &HITLHandler{hitl: deps.HITL, drafts: deps.Stores.Drafts}
	draftH := &DraftHandler{
		hitl:       deps.HITL,
		dispatcher: deps.Dispatcher,
		cases:      deps.Stores.Cases,
		drafts:     deps.Stores.Drafts,
	}
	auditH := &AuditHandler{audit: deps.Audit, drafts: deps.Stores.Drafts}
	var setupH *SetupHandler
	if deps.Setup != nil {
		setupH = &SetupHandler{
			setup:          deps.Setup,
			auth:           deps.Auth,
			setupToken:     deps.SetupToken,
			allowDemoLogin: allowDemo,
		}
	}

	r.Route("/api", func(api chi.Router) {
		api.Get("/health", func(w http.ResponseWriter, r *http.Request) {
			llmName := deps.LLMProvider
			if deps.LLMNameFunc != nil {
				llmName = deps.LLMNameFunc()
			}
			writeJSON(w, http.StatusOK, map[string]any{
				"status":       "ok",
				"service":      "sekura-backend",
				"storage_mode": deps.StorageMode,
				"llm_provider": llmName,
				"time":         time.Now().UTC().Format(time.RFC3339),
			})
		})

		if setupH != nil {
			api.Route("/setup", func(setupR chi.Router) {
				setupR.Get("/status", setupH.GetStatus)
				setupR.Post("/test-db", setupH.TestDB)
				setupR.Post("/test-llm", setupH.TestLLM)
				setupR.Post("/complete", setupH.CompleteSetup)
				setupR.With(requireAuth(deps.Auth)).Put("/settings", setupH.UpdateSettings)
			})
		}

		api.Route("/auth", func(authR chi.Router) {
			authR.Post("/login", authH.Login)
			authR.Post("/demo-login", authH.DemoLogin)
			authR.Post("/logout", authH.Logout)
			authR.With(requireAuth(deps.Auth)).Get("/me", authH.Me)
		})

		api.Group(func(protected chi.Router) {
			protected.Use(requireAuth(deps.Auth))

			protected.Get("/permits", gateH.ListPermits)
			protected.With(requireApprover()).Post("/permits", gateH.CreatePermit)
			protected.Post("/gate/export", gateH.EvaluateExport)
			protected.Post("/gate/break-glass", gateH.TriggerBreakGlass)
			protected.Post("/export-gate/check", gateH.EvaluateExport)
			protected.Post("/export-gate/break-glass", gateH.TriggerBreakGlass)

			protected.Post("/reports", gateH.SubmitManualReport)

			protected.Get("/cases", caseH.ListCases)
			protected.Get("/cases/{id}", caseH.GetCaseDetail)
			protected.With(requireApprover()).Post("/cases/{id}/investigate", caseH.InvestigateCase)
			protected.Get("/cases/{id}/traces/stream", caseH.StreamTraces)

			protected.With(requireApprover()).Post("/cases/{id}/decision", hitlH.DecideCase)
			protected.Get("/cases/{id}/drafts", draftH.ListCaseDrafts)
			protected.With(requireApprover()).Post("/cases/{id}/drafts", draftH.CreateDraft)

			protected.Get("/drafts/{id}", draftH.GetDraft)
			protected.With(requireApprover()).Put("/drafts/{id}", draftH.EditDraft)
			protected.With(requireApprover()).Patch("/drafts/{id}", draftH.EditDraft)
			protected.With(requireApprover()).Post("/drafts/{id}/approve", hitlH.ApproveDraft)
			protected.With(requireApprover()).Post("/drafts/{id}/reject", hitlH.RejectDraft)
			protected.With(requireApprover()).Post("/drafts/{id}/dispatch", draftH.DispatchDraft)
			protected.Get("/drafts/{id}/pdf", draftH.DownloadPDF)

			protected.With(requireApprover()).Get("/audit", auditH.ListAuditEvents)
			protected.With(requireApprover()).Get("/audit/verify", auditH.VerifyAuditChain)
			protected.With(requireApprover()).Post("/audit/verify", auditH.VerifyAuditChain)
			protected.With(requireApprover()).Get("/inbox", auditH.ListInbox)

			protected.With(requireApprover()).Get("/users", userH.ListUsers)
			protected.With(requireApprover()).Post("/users", userH.CreateUser)
		})
	})

	return r
}

func corsMiddleware(allowedOrigin string) func(http.Handler) http.Handler {
	origins := parseOrigins(allowedOrigin)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			reqOrigin := strings.TrimSpace(r.Header.Get("Origin"))
			if reqOrigin != "" && isOriginAllowed(reqOrigin, origins) {
				w.Header().Set("Access-Control-Allow-Origin", reqOrigin)
				w.Header().Set("Vary", "Origin")
				w.Header().Set("Access-Control-Allow-Credentials", "true")
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Sekura-Setup-Token, X-Sekura-HITL-Token")
			}
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func parseOrigins(raw string) []string {
	var out []string
	for _, part := range strings.Split(raw, ",") {
		p := strings.TrimSpace(part)
		if p != "" {
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		out = []string{"http://localhost:5173"}
	}
	return out
}

func isOriginAllowed(origin string, allowed []string) bool {
	for _, a := range allowed {
		if a == "*" || strings.EqualFold(a, origin) {
			return true
		}
	}
	return false
}

func requireAuth(auth *security.AuthManager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, err := auth.ExtractClaims(r)
			if err != nil {
				writeError(w, http.StatusUnauthorized, "autentikasi diperlukan: "+err.Error())
				return
			}
			ctx := context.WithValue(r.Context(), claimsContextKey{}, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func requireApprover() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := claimsFromContext(r.Context())
			if !ok {
				writeError(w, http.StatusUnauthorized, "sesi autentikasi tidak valid")
				return
			}
			if !domain.IsApproverRole(claims.Role) {
				writeError(w, http.StatusForbidden, "akses ditolak: hanya CTO atau Approver Cadangan yang berwenang melakukan aksi ini")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func claimsFromContext(ctx context.Context) (*security.Claims, bool) {
	claims, ok := ctx.Value(claimsContextKey{}).(*security.Claims)
	return claims, ok && claims != nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{
		"error": message,
	})
}

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, domain.ErrSeparationOfDuties), errors.Is(err, domain.ErrUnauthorizedRole), errors.Is(err, service.ErrInvalidHITLToken):
		writeError(w, http.StatusForbidden, err.Error())
	case errors.Is(err, domain.ErrInvalidTransition), errors.Is(err, service.ErrDraftHashMismatch):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, domain.ErrMissingActor), errors.Is(err, service.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, err.Error())
	}
}

func decodeJSONBody(r *http.Request, dst any) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		// Retry without DisallowUnknownFields to stay tolerant of harmless extra client fields.
		return err
	}
	return nil
}

func decodeJSONTolerant(r *http.Request, dst any) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 8<<20))
	return dec.Decode(dst)
}
