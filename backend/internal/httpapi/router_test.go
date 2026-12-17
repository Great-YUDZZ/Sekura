package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"sekura/backend/internal/agent"
	"sekura/backend/internal/domain"
	"sekura/backend/internal/repository"
	"sekura/backend/internal/security"
	"sekura/backend/internal/service"
	"sekura/backend/internal/tools"
)

type testToolRunner struct {
	reg *tools.Registry
}

func (r *testToolRunner) Definitions() []agent.ToolDef {
	src := r.reg.Definitions()
	out := make([]agent.ToolDef, 0, len(src))
	for _, td := range src {
		out = append(out, agent.ToolDef{
			Name:        td.Name,
			Description: td.Description,
			Parameters:  td.ParametersSchema,
		})
	}
	return out
}

func (r *testToolRunner) Execute(ctx context.Context, name, argsJSON string) (string, error) {
	return r.reg.Execute(ctx, name, argsJSON)
}

func setupTestRouter() http.Handler {
	stores := repository.NewMemoryStores()
	auth := security.NewAuthManager("test-secret-key-at-least-32-chars", false)
	audit := service.NewAuditLogger(stores.Audit)
	gate := service.NewGateService(stores.Permits, stores.Cases, audit)
	report := service.NewReportService(stores.Cases, audit)
	hitl := service.NewHITLService(stores.Cases, stores.Drafts, audit)
	disp := service.NewDispatcherService(stores.Cases, stores.Drafts, audit)
	hub := agent.NewSSEHub()
	orch := agent.NewOrchestrator(agent.NewMockProvider(), &testToolRunner{reg: tools.NewRegistry(stores)}, stores.Cases, hub)

	return NewRouter(Dependencies{
		Stores:       stores,
		Auth:         auth,
		Gate:         gate,
		Report:       report,
		HITL:         hitl,
		Dispatcher:   disp,
		Audit:        audit,
		Orchestrator: orch,
		SSEHub:       hub,
		CORSOrigin:   "http://localhost:5173",
		StorageMode:  "memory",
		LLMProvider:  "mock-deterministic",
	})
}

func doJSON(t *testing.T, handler http.Handler, method, path, token string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode body: %v", err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestEndToEndHTTPWorkflow(t *testing.T) {
	router := setupTestRouter()

	// 1. Health check
	hRec := doJSON(t, router, http.MethodGet, "/api/health", "", nil)
	if hRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on health, got %d", hRec.Code)
	}

	// 2. Demo login as Engineer and CTO
	engLogin := doJSON(t, router, http.MethodPost, "/api/auth/demo-login", "", map[string]string{"role": "engineer"})
	if engLogin.Code != http.StatusOK {
		t.Fatalf("engineer demo login failed: %d %s", engLogin.Code, engLogin.Body.String())
	}
	var engAuth struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(engLogin.Body.Bytes(), &engAuth)

	ctoLogin := doJSON(t, router, http.MethodPost, "/api/auth/demo-login", "", map[string]string{"role": "cto"})
	if ctoLogin.Code != http.StatusOK {
		t.Fatalf("cto demo login failed: %d %s", ctoLogin.Code, ctoLogin.Body.String())
	}
	var ctoAuth struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(ctoLogin.Body.Bytes(), &ctoAuth)

	// 3. Engineer triggers blocked export -> spawns Case
	expRec := doJSON(t, router, http.MethodPost, "/api/gate/export", engAuth.Token, map[string]any{
		"permit_id":   "non-existent",
		"table_name":  "target_sim.customers",
		"row_count":   250,
		"destination": "external-unknown",
	})
	if expRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on export gate, got %d %s", expRec.Code, expRec.Body.String())
	}
	var expRes service.ExportResult
	_ = json.Unmarshal(expRec.Body.Bytes(), &expRes)
	if expRes.Allowed || expRes.Case == nil {
		t.Fatalf("expected blocked export with case, got %+v", expRes)
	}
	caseID := expRes.Case.ID

	// 4. Trigger synchronous agent investigation
	invRec := doJSON(t, router, http.MethodPost, "/api/cases/"+caseID+"/investigate?sync=true", ctoAuth.Token, nil)
	if invRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on investigate, got %d %s", invRec.Code, invRec.Body.String())
	}
	var invRes struct {
		Case   domain.Case         `json:"case"`
		Traces []domain.AgentTrace `json:"traces"`
	}
	_ = json.Unmarshal(invRec.Body.Bytes(), &invRes)
	if invRes.Case.State != domain.StateMenungguKeputusan {
		t.Fatalf("expected menunggu_keputusan after investigation, got %s", invRes.Case.State)
	}
	if len(invRes.Traces) == 0 {
		t.Fatalf("expected recorded agent traces")
	}

	// 5. Engineer tries to decide -> 403 Forbidden
	engDecide := doJSON(t, router, http.MethodPost, "/api/cases/"+caseID+"/decision", engAuth.Token, map[string]string{
		"decision": "insiden",
		"reason":   "Unauthorized self decision",
	})
	if engDecide.Code != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden for engineer decision, got %d %s", engDecide.Code, engDecide.Body.String())
	}

	// 6. CTO decides insiden -> 200 OK
	ctoDecide := doJSON(t, router, http.MethodPost, "/api/cases/"+caseID+"/decision", ctoAuth.Token, map[string]string{
		"decision": "insiden",
		"reason":   "Dikonfirmasi sebagai insiden eksfiltrasi",
	})
	if ctoDecide.Code != http.StatusOK {
		t.Fatalf("expected 200 on CTO decision, got %d %s", ctoDecide.Code, ctoDecide.Body.String())
	}

	// 7. Create draft -> Approve -> Dispatch -> PDF
	draftRec := doJSON(t, router, http.MethodPost, "/api/cases/"+caseID+"/drafts", ctoAuth.Token, map[string]any{
		"recipient_type": "regulator",
		"recipient_addr": "pengawasan@komdigi.go.id",
		"subject":        "Notifikasi Resmi Insiden PDP",
		"body_markdown":  "# Pemberitahuan\n\nInsiden terkonfirmasi.",
		"evidence_refs":  []string{"ev-gate"},
	})
	if draftRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on create draft, got %d %s", draftRec.Code, draftRec.Body.String())
	}
	var draftRes struct {
		Draft domain.NoticeDraft `json:"draft"`
	}
	_ = json.Unmarshal(draftRec.Body.Bytes(), &draftRes)

	appRec := doJSON(t, router, http.MethodPost, "/api/drafts/"+draftRes.Draft.ID+"/approve", ctoAuth.Token, map[string]string{
		"reason": "Disetujui sesuai prosedur",
	})
	if appRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on approve draft, got %d %s", appRec.Code, appRec.Body.String())
	}
	var appRes struct {
		HITLToken string `json:"hitl_token"`
	}
	_ = json.Unmarshal(appRec.Body.Bytes(), &appRes)
	if appRes.HITLToken == "" {
		t.Fatalf("expected non-empty hitl_token in approve response")
	}

	// Forged hitl_token must be rejected with 403 Forbidden
	badDispRec := doJSON(t, router, http.MethodPost, "/api/drafts/"+draftRes.Draft.ID+"/dispatch", ctoAuth.Token, map[string]string{
		"hitl_token": "token-palsu-tidak-terdaftar",
	})
	if badDispRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on forged hitl_token dispatch, got %d %s", badDispRec.Code, badDispRec.Body.String())
	}

	// Valid hitl_token succeeds
	dispRec := doJSON(t, router, http.MethodPost, "/api/drafts/"+draftRes.Draft.ID+"/dispatch", ctoAuth.Token, map[string]string{
		"hitl_token": appRes.HITLToken,
	})
	if dispRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on dispatch draft, got %d %s", dispRec.Code, dispRec.Body.String())
	}

	pdfRec := doJSON(t, router, http.MethodGet, "/api/drafts/"+draftRes.Draft.ID+"/pdf", ctoAuth.Token, nil)
	if pdfRec.Code != http.StatusOK || pdfRec.Header().Get("Content-Type") != "application/pdf" {
		t.Fatalf("expected 200 application/pdf, got %d %s", pdfRec.Code, pdfRec.Header().Get("Content-Type"))
	}

	// 8. Verify audit chain and inbox
	verifyRec := doJSON(t, router, http.MethodGet, "/api/audit/verify", ctoAuth.Token, nil)
	if verifyRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on audit verify, got %d", verifyRec.Code)
	}
	var verifyRes struct {
		Valid       bool `json:"valid"`
		TotalEvents int  `json:"total_events"`
	}
	_ = json.Unmarshal(verifyRec.Body.Bytes(), &verifyRes)
	if !verifyRes.Valid || verifyRes.TotalEvents == 0 {
		t.Fatalf("expected valid audit chain, got %+v", verifyRes)
	}

	inboxRec := doJSON(t, router, http.MethodGet, "/api/inbox", ctoAuth.Token, nil)
	if inboxRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on inbox, got %d", inboxRec.Code)
	}
	var inboxRes struct {
		Count int `json:"count"`
	}
	_ = json.Unmarshal(inboxRec.Body.Bytes(), &inboxRes)
	if inboxRes.Count != 1 {
		t.Fatalf("expected 1 dispatched notice in inbox, got %d", inboxRes.Count)
	}
}

func TestSecurityHardeningAndTeamManagement(t *testing.T) {
	stores := repository.NewMemoryStores()
	// Reset setup_completed to false to test first-run setup token guard.
	_ = stores.Settings.Save(context.Background(), repository.DefaultOrganizationSettings(false))

	auth := security.NewAuthManager("test-secret-key-at-least-32-chars", false)
	audit := service.NewAuditLogger(stores.Audit)
	gate := service.NewGateService(stores.Permits, stores.Cases, audit)
	report := service.NewReportService(stores.Cases, audit)
	hitl := service.NewHITLService(stores.Cases, stores.Drafts, audit)
	disp := service.NewDispatcherService(stores.Cases, stores.Drafts, audit)
	hub := agent.NewSSEHub()
	dynProv := agent.NewDynamicProvider(agent.NewMockProvider())
	orch := agent.NewOrchestrator(dynProv, &testToolRunner{reg: tools.NewRegistry(stores)}, stores.Cases, hub)
	secretBox := security.NewSecretBox("test-secret-key-at-least-32-chars")
	setupSvc := service.NewSetupService(stores.Settings, stores.Users, stores.Sim, dynProv, secretBox, audit)

	allowDemoFalse := false
	router := NewRouter(Dependencies{
		Stores:         stores,
		Auth:           auth,
		Gate:           gate,
		Report:         report,
		HITL:           hitl,
		Dispatcher:     disp,
		Audit:          audit,
		Setup:          setupSvc,
		Orchestrator:   orch,
		SSEHub:         hub,
		CORSOrigin:     "http://localhost:5173",
		StorageMode:    "memory",
		LLMProvider:    "mock-deterministic",
		SetupToken:     "rahasia-setup-awal-2026",
		AllowDemoLogin: &allowDemoFalse,
	})

	// 1. Demo login must be blocked when AllowDemoLogin=false
	demoRec := doJSON(t, router, http.MethodPost, "/api/auth/demo-login", "", map[string]string{"role": "cto"})
	if demoRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when demo-login disabled, got %d %s", demoRec.Code, demoRec.Body.String())
	}

	// 2. Setup status exposes setup_token_required=true and demo_login_enabled=false
	statusRec := doJSON(t, router, http.MethodGet, "/api/setup/status", "", nil)
	if statusRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on setup status, got %d", statusRec.Code)
	}
	var st struct {
		SetupTokenRequired bool `json:"setup_token_required"`
		DemoLoginEnabled   bool `json:"demo_login_enabled"`
	}
	_ = json.Unmarshal(statusRec.Body.Bytes(), &st)
	if !st.SetupTokenRequired || st.DemoLoginEnabled {
		t.Fatalf("unexpected setup status flags: %+v", st)
	}

	// 3. First-run setup without token must fail 403
	noTokenRec := doJSON(t, router, http.MethodPost, "/api/setup/complete", "", map[string]any{"use_demo_preset": true})
	if noTokenRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 without setup token, got %d", noTokenRec.Code)
	}

	// 4. First-run setup with valid token succeeds
	var buf bytes.Buffer
	_ = json.NewEncoder(&buf).Encode(map[string]any{"use_demo_preset": true})
	req := httptest.NewRequest(http.MethodPost, "/api/setup/complete", &buf)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Sekura-Setup-Token", "rahasia-setup-awal-2026")
	okRec := httptest.NewRecorder()
	router.ServeHTTP(okRec, req)
	if okRec.Code != http.StatusOK {
		t.Fatalf("expected 200 with valid setup token, got %d %s", okRec.Code, okRec.Body.String())
	}

	// 5. Login with real email/password for CTO and Engineer
	ctoLogin := doJSON(t, router, http.MethodPost, "/api/auth/login", "", map[string]string{
		"email":    "cto@sekura.demo",
		"password": "sekura123",
	})
	if ctoLogin.Code != http.StatusOK {
		t.Fatalf("cto login failed: %d %s", ctoLogin.Code, ctoLogin.Body.String())
	}
	var ctoAuth struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(ctoLogin.Body.Bytes(), &ctoAuth)

	engLogin := doJSON(t, router, http.MethodPost, "/api/auth/login", "", map[string]string{
		"email":    "eng@sekura.demo",
		"password": "sekura123",
	})
	if engLogin.Code != http.StatusOK {
		t.Fatalf("engineer login failed: %d %s", engLogin.Code, engLogin.Body.String())
	}
	var engAuth struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(engLogin.Body.Bytes(), &engAuth)

	// 6. RBAC: Engineer must be forbidden from approver-only endpoints
	forbiddenChecks := []struct {
		method string
		path   string
		body   any
	}{
		{http.MethodPost, "/api/permits", map[string]any{"table_name": "customers", "max_rows": 100, "destination": "internal"}},
		{http.MethodGet, "/api/audit", nil},
		{http.MethodGet, "/api/inbox", nil},
		{http.MethodGet, "/api/users", nil},
		{http.MethodPost, "/api/users", map[string]any{"name": "Illegal", "email": "x@sekura.id", "role": "cto", "password": "password123"}},
	}
	for _, tc := range forbiddenChecks {
		rec := doJSON(t, router, tc.method, tc.path, engAuth.Token, tc.body)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("expected 403 for engineer on %s %s, got %d %s", tc.method, tc.path, rec.Code, rec.Body.String())
		}
	}

	// 7. Team Management: CTO lists users, creates a new engineer, and new engineer can log in
	listRec := doJSON(t, router, http.MethodGet, "/api/users", ctoAuth.Token, nil)
	if listRec.Code != http.StatusOK {
		t.Fatalf("expected 200 listing users as CTO, got %d", listRec.Code)
	}

	createRec := doJSON(t, router, http.MethodPost, "/api/users", ctoAuth.Token, map[string]string{
		"name":     "Rina DevOps",
		"email":    "rina@perusahaan.id",
		"role":     "engineer",
		"password": "password-kuat-2026",
	})
	if createRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating user as CTO, got %d %s", createRec.Code, createRec.Body.String())
	}

	// Duplicate email must return 409 Conflict
	dupRec := doJSON(t, router, http.MethodPost, "/api/users", ctoAuth.Token, map[string]string{
		"name":     "Rina Duplicate",
		"email":    "rina@perusahaan.id",
		"role":     "engineer",
		"password": "password-kuat-2026",
	})
	if dupRec.Code != http.StatusConflict {
		t.Fatalf("expected 409 on duplicate email, got %d", dupRec.Code)
	}

	// Newly created user can sign in
	newLogin := doJSON(t, router, http.MethodPost, "/api/auth/login", "", map[string]string{
		"email":    "rina@perusahaan.id",
		"password": "password-kuat-2026",
	})
	if newLogin.Code != http.StatusOK {
		t.Fatalf("expected newly created user to login, got %d %s", newLogin.Code, newLogin.Body.String())
	}
}
