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

	dispRec := doJSON(t, router, http.MethodPost, "/api/drafts/"+draftRes.Draft.ID+"/dispatch", ctoAuth.Token, nil)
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
