package security

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"sekura/backend/internal/domain"
)

func TestSanitizeStringZeroPIILeak(t *testing.T) {
	canaries := []string{"Ahmad Fauzi", "Dewi Lestari", "Budi"}
	input := "Subjek Ahmad Fauzi (NIK 3201010101010001, formatted 3273-0102-0304-0009) email ahmad.fauzi@example.id " +
		"dan Dewi Lestari dengan nomor +62 812-3456-7890 serta cadangan 081398765432 dan 6285211223344. " +
		"Log sistem pada 2026-08-15 tetap aman, sedangkan BUDI muncul juga."

	cleaned, count := SanitizeString(input, canaries)
	if count < 7 {
		t.Fatalf("expected at least 7 redactions, got %d; cleaned=%s", count, cleaned)
	}

	forbidden := []string{
		"3201010101010001",
		"3273-0102-0304-0009",
		"ahmad.fauzi@example.id",
		"+62 812-3456-7890",
		"081398765432",
		"6285211223344",
		"Ahmad Fauzi",
		"Dewi Lestari",
		"BUDI",
	}
	for _, secret := range forbidden {
		if strings.Contains(cleaned, secret) {
			t.Errorf("PII leak detected: %q still present in %q", secret, cleaned)
		}
	}

	// Ensure non-PII date was not falsely redacted as phone.
	if !strings.Contains(cleaned, "2026-08-15") {
		t.Errorf("non-PII date 2026-08-15 should remain intact, got %q", cleaned)
	}
}

func TestMaskAndValidateJSONZeroPIILeak(t *testing.T) {
	type evidencePayload struct {
		Table   string   `json:"table"`
		Samples []string `json:"samples"`
		Note    string   `json:"note"`
	}

	payload := evidencePayload{
		Table: "target_sim.customers",
		Samples: []string{
			"Siti Aminah,3201014506900002,siti.aminah@sim.sekura.local,+6281122334455",
			"Rendra Kusuma,3271021208850007,rendra@sim.sekura.local,0812-9988-7766",
		},
		Note: "Terdeteksi data milik Siti Aminah dan Rendra Kusuma",
	}

	canaries := []string{"Siti Aminah", "Rendra Kusuma"}
	cleanedJSON, err := MaskAndValidateJSON(payload, canaries)
	if err != nil {
		t.Fatalf("MaskAndValidateJSON returned error: %v", err)
	}

	forbidden := []string{
		"3201014506900002",
		"3271021208850007",
		"siti.aminah@sim.sekura.local",
		"rendra@sim.sekura.local",
		"+6281122334455",
		"0812-9988-7766",
		"Siti Aminah",
		"Rendra Kusuma",
	}
	for _, secret := range forbidden {
		if strings.Contains(cleanedJSON, secret) {
			t.Errorf("PII leak in JSON: %q found in %s", secret, cleanedJSON)
		}
	}

	for _, marker := range []string{"[REDACTED_NIK]", "[REDACTED_EMAIL]", "[REDACTED_PHONE]", "[REDACTED_NAME]"} {
		if !strings.Contains(cleanedJSON, marker) {
			t.Errorf("expected marker %s in %s", marker, cleanedJSON)
		}
	}
}

func TestVerifyAuditChainTamperDetection(t *testing.T) {
	baseTime := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	caseID := "case-001"

	buildChain := func() []domain.AuditEvent {
		e0 := domain.AuditEvent{
			ID:          "aud-1",
			CaseID:      nil,
			ActorID:     "usr-eng",
			ActorRole:   string(domain.RoleEngineer),
			Action:      "export_requested",
			PayloadJSON: `{"rows":1200}`,
			PrevHash:    "",
			CreatedAt:   baseTime,
		}
		e0.EventHash = ComputeAuditEventHash(e0.PrevHash, e0.CaseID, e0.ActorID, e0.ActorRole, e0.Action, e0.PayloadJSON, e0.CreatedAt)

		e1 := domain.AuditEvent{
			ID:          "aud-2",
			CaseID:      &caseID,
			ActorID:     "agent-sekura",
			ActorRole:   "system",
			Action:      "investigation_completed",
			PayloadJSON: `{"confidence":"high"}`,
			PrevHash:    e0.EventHash,
			CreatedAt:   baseTime.Add(1 * time.Minute),
		}
		e1.EventHash = ComputeAuditEventHash(e1.PrevHash, e1.CaseID, e1.ActorID, e1.ActorRole, e1.Action, e1.PayloadJSON, e1.CreatedAt)

		e2 := domain.AuditEvent{
			ID:          "aud-3",
			CaseID:      &caseID,
			ActorID:     "usr-cto",
			ActorRole:   string(domain.RoleCTO),
			Action:      "notice_approved",
			PayloadJSON: `{"decision":"approved"}`,
			PrevHash:    e1.EventHash,
			CreatedAt:   baseTime.Add(2 * time.Minute),
		}
		e2.EventHash = ComputeAuditEventHash(e2.PrevHash, e2.CaseID, e2.ActorID, e2.ActorRole, e2.Action, e2.PayloadJSON, e2.CreatedAt)

		return []domain.AuditEvent{e0, e1, e2}
	}

	// Valid empty chain
	if ok, idx, reason := VerifyAuditChain(nil); !ok || idx != -1 || reason != "" {
		t.Fatalf("expected empty chain valid, got ok=%v idx=%d reason=%s", ok, idx, reason)
	}

	// Valid chain
	valid := buildChain()
	if ok, idx, reason := VerifyAuditChain(valid); !ok || idx != -1 || reason != "" {
		t.Fatalf("expected valid chain, got ok=%v idx=%d reason=%s", ok, idx, reason)
	}

	// Tamper payload on event 1
	tamperPayload := buildChain()
	tamperPayload[1].PayloadJSON = `{"confidence":"low"}`
	if ok, idx, _ := VerifyAuditChain(tamperPayload); ok || idx != 1 {
		t.Fatalf("expected payload tamper detected at index 1, got ok=%v idx=%d", ok, idx)
	}

	// Tamper payload AND recompute event 1 hash without fixing event 2 prev_hash
	tamperRehash := buildChain()
	tamperRehash[1].PayloadJSON = `{"confidence":"low"}`
	tamperRehash[1].EventHash = ComputeAuditEventHash(
		tamperRehash[1].PrevHash,
		tamperRehash[1].CaseID,
		tamperRehash[1].ActorID,
		tamperRehash[1].ActorRole,
		tamperRehash[1].Action,
		tamperRehash[1].PayloadJSON,
		tamperRehash[1].CreatedAt,
	)
	if ok, idx, _ := VerifyAuditChain(tamperRehash); ok || idx != 2 {
		t.Fatalf("expected broken link detected at index 2, got ok=%v idx=%d", ok, idx)
	}

	// Delete middle event
	deletedMiddle := []domain.AuditEvent{valid[0], valid[2]}
	if ok, idx, _ := VerifyAuditChain(deletedMiddle); ok || idx != 1 {
		t.Fatalf("expected deleted link detected at index 1, got ok=%v idx=%d", ok, idx)
	}
}

func TestPasswordAndAuthManager(t *testing.T) {
	hash, err := HashPassword("sekura123")
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}
	if !CheckPassword(hash, "sekura123") {
		t.Fatal("expected CheckPassword to return true for matching password")
	}
	if CheckPassword(hash, "wrongpass") {
		t.Fatal("expected CheckPassword to return false for wrong password")
	}

	mgr := NewAuthManager("test-secret-key-minimum-32-chars-long", false)
	user := &domain.User{
		ID:    "usr-cto",
		Email: "cto@sekura.demo",
		Name:  "Raka Pratama (CTO)",
		Role:  domain.RoleCTO,
	}

	token, err := mgr.SignToken(user, time.Hour)
	if err != nil {
		t.Fatalf("SignToken failed: %v", err)
	}

	claims, err := mgr.VerifyToken(token)
	if err != nil {
		t.Fatalf("VerifyToken failed: %v", err)
	}
	if claims.UserID != user.ID || claims.Email != user.Email || claims.Role != user.Role {
		t.Fatalf("unexpected claims: %+v", claims)
	}

	// Cookie round-trip
	rec := httptest.NewRecorder()
	mgr.SetAuthCookie(rec, token, 3600)
	res := rec.Result()
	cookies := res.Cookies()
	if len(cookies) != 1 || cookies[0].Name != CookieName {
		t.Fatalf("expected cookie %s, got %+v", CookieName, cookies)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/me", nil)
	req.AddCookie(cookies[0])
	extracted, err := mgr.ExtractClaims(req)
	if err != nil || extracted.UserID != user.ID {
		t.Fatalf("ExtractClaims from cookie failed: claims=%+v err=%v", extracted, err)
	}

	// Clear cookie
	recClear := httptest.NewRecorder()
	mgr.ClearAuthCookie(recClear)
	cleared := recClear.Result().Cookies()
	if len(cleared) != 1 || cleared[0].MaxAge != -1 {
		t.Fatalf("expected cleared cookie MaxAge -1, got %+v", cleared)
	}

	// Draft hash determinism
	h1 := ComputeDraftHash("regulator", "dpo@komdigi.go.id", "Notifikasi Insiden", "Isi laporan")
	h2 := ComputeDraftHash("regulator", "dpo@komdigi.go.id", "Notifikasi Insiden", "Isi laporan")
	h3 := ComputeDraftHash("regulator", "dpo@komdigi.go.id", "Notifikasi Insiden", "Isi laporan diubah")
	if h1 != h2 || h1 == h3 {
		t.Fatalf("ComputeDraftHash determinism/sensitivity failed: h1=%s h2=%s h3=%s", h1, h2, h3)
	}
}
