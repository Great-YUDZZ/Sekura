package repository

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"sekura/backend/internal/domain"
	"sekura/backend/internal/security"
)

// ErrNotFound dikembalikan ketika entitas tidak ditemukan di repository.
var ErrNotFound = errors.New("record not found")

type memoryDB struct {
	mu                sync.RWMutex
	users             map[string]domain.User
	permits           map[string]domain.ExportPermit
	exportRequests    map[string]domain.ExportRequest
	cases             map[string]domain.Case
	manualReports     map[string]domain.ManualReport
	evidences         map[string]domain.Evidence
	matchResults      map[string]domain.MatchResult
	agentTraces       map[string][]domain.AgentTrace
	drafts            map[string]domain.NoticeDraft
	approvals         map[string][]domain.Approval
	dispatchedNotices []domain.DispatchedNotice
	auditEvents       []domain.AuditEvent
	simCustomers      []domain.SimCustomer
	simAccessLogs     []domain.SimAccessLog
	settings          domain.OrganizationSettings
}

// NewMemoryStores membuat repository in-memory yang thread-safe beserta data seed demo.
func NewMemoryStores() *Stores {
	now := time.Now().UTC()
	passwordHash, err := security.HashPassword("sekura123")
	if err != nil {
		// Fallback hash hanya jika bcrypt gagal pada kondisi ekstrem.
		passwordHash = "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy"
	}

	db := &memoryDB{
		users:          make(map[string]domain.User),
		permits:        make(map[string]domain.ExportPermit),
		exportRequests: make(map[string]domain.ExportRequest),
		cases:          make(map[string]domain.Case),
		manualReports:  make(map[string]domain.ManualReport),
		evidences:      make(map[string]domain.Evidence),
		matchResults:   make(map[string]domain.MatchResult),
		agentTraces:    make(map[string][]domain.AgentTrace),
		drafts:         make(map[string]domain.NoticeDraft),
		approvals:      make(map[string][]domain.Approval),
	}

	seedUsers := []domain.User{
		{
			ID:           "usr-cto",
			Email:        "cto@sekura.demo",
			Name:         "Raka Pratama (CTO)",
			Role:         domain.RoleCTO,
			PasswordHash: passwordHash,
			CreatedAt:    now.Add(-30 * 24 * time.Hour),
		},
		{
			ID:           "usr-ceo",
			Email:        "ceo@sekura.demo",
			Name:         "Sinta Wijaya (CEO / Legal)",
			Role:         domain.RoleBackupApprover,
			PasswordHash: passwordHash,
			CreatedAt:    now.Add(-30 * 24 * time.Hour),
		},
		{
			ID:           "usr-eng",
			Email:        "eng@sekura.demo",
			Name:         "Bima Santoso (Backend Engineer)",
			Role:         domain.RoleEngineer,
			PasswordHash: passwordHash,
			CreatedAt:    now.Add(-30 * 24 * time.Hour),
		},
	}
	for _, u := range seedUsers {
		db.users[u.ID] = u
	}

	usedAt := now.Add(-2 * time.Hour)
	seedPermits := []domain.ExportPermit{
		{
			ID:          "prm-valid-001",
			TableName:   "target_sim.customers",
			MaxRows:     100,
			Destination: "analytics-bucket-internal",
			IssuedBy:    "usr-cto",
			ValidUntil:  now.Add(24 * time.Hour),
			UsedAt:      nil,
			CreatedAt:   now.Add(-1 * time.Hour),
		},
		{
			ID:          "prm-expired-001",
			TableName:   "target_sim.customers",
			MaxRows:     50,
			Destination: "bi-warehouse",
			IssuedBy:    "usr-cto",
			ValidUntil:  now.Add(-48 * time.Hour),
			UsedAt:      nil,
			CreatedAt:   now.Add(-72 * time.Hour),
		},
		{
			ID:          "prm-used-001",
			TableName:   "target_sim.customers",
			MaxRows:     200,
			Destination: "partner-sftp",
			IssuedBy:    "usr-cto",
			ValidUntil:  now.Add(24 * time.Hour),
			UsedAt:      &usedAt,
			CreatedAt:   now.Add(-6 * time.Hour),
		},
	}
	for _, p := range seedPermits {
		db.permits[p.ID] = p
	}

	db.simCustomers = generateSyntheticCustomers(250)
	db.simAccessLogs = generateSyntheticAccessLogs(now)
	db.settings = *DefaultOrganizationSettings(true)

	return &Stores{
		Users:    &memUserRepo{db: db},
		Permits:  &memPermitRepo{db: db},
		Cases:    &memCaseRepo{db: db},
		Drafts:   &memDraftRepo{db: db},
		Audit:    &memAuditRepo{db: db},
		Sim:      NewDynamicSimRepository(&memSimRepo{db: db}),
		Settings: &memSettingsRepo{db: db},
	}
}

func generateSyntheticCustomers(count int) []domain.SimCustomer {
	firstNames := []string{
		"Adi", "Siti", "Rizky", "Dewi", "Fajar",
		"Nadia", "Bagas", "Putri", "Dimas", "Intan",
		"Hendra", "Laras", "Ilham", "Rina", "Yoga",
		"Tari", "Reza", "Wulan", "Arif", "Sari",
		"Bayu", "Ayu", "Galih", "Maya", "Kurnia",
	}
	lastNames := []string{
		"Pratama", "Rahmawati", "Maulana", "Kusuma", "Nugroho",
		"Permata", "Saputra", "Wulandari", "Hidayat", "Anggraini",
	}
	segments := []string{"retail", "priority", "corporate"}
	regionPrefixes := []string{"3171", "3173", "3273", "3578", "5171"}

	customers := make([]domain.SimCustomer, 0, count)
	for i := 0; i < count; i++ {
		fn := firstNames[i%len(firstNames)]
		ln := lastNames[(i/len(firstNames))%len(lastNames)]
		fullName := fmt.Sprintf("%s %s", fn, ln)
		if i >= len(firstNames)*len(lastNames) {
			fullName = fmt.Sprintf("%s %s %d", fn, ln, i+1)
		}

		email := fmt.Sprintf("%s.%s%d@nasabah.demo.id", strings.ToLower(fn), strings.ToLower(ln), i+1)
		phone := fmt.Sprintf("0812%08d", 34000001+i)
		region := regionPrefixes[i%len(regionPrefixes)]
		day := (i % 28) + 1
		month := ((i / 28) % 12) + 1
		year := 75 + (i % 25)
		nik := fmt.Sprintf("%s%02d%02d%02d%06d", region, day, month, year, i+1)

		customers = append(customers, domain.SimCustomer{
			ID:       fmt.Sprintf("cust-%04d", i+1),
			FullName: fullName,
			Email:    email,
			Phone:    phone,
			NIK:      nik,
			Segment:  segments[i%len(segments)],
		})
	}
	return customers
}

func generateSyntheticAccessLogs(now time.Time) []domain.SimAccessLog {
	return []domain.SimAccessLog{
		{
			ID:         "log-001",
			UserID:     "usr-cto",
			ActorAlias: "cto-ops",
			SourceIP:   "10.20.1.10",
			GeoLabel:   "Jakarta, ID (Internal VPN)",
			Action:     "audit_review",
			Success:    true,
			CreatedAt:  now.Add(-48 * time.Hour),
		},
		{
			ID:         "log-002",
			UserID:     "usr-ceo",
			ActorAlias: "ceo-ops",
			SourceIP:   "10.20.1.12",
			GeoLabel:   "Jakarta, ID (Internal VPN)",
			Action:     "dashboard_view",
			Success:    true,
			CreatedAt:  now.Add(-24 * time.Hour),
		},
		{
			ID:         "log-003",
			UserID:     "usr-eng",
			ActorAlias: "eng-pipeline",
			SourceIP:   "10.20.2.45",
			GeoLabel:   "Jakarta, ID (Internal VPN)",
			Action:     "query_analytics_view",
			Success:    true,
			CreatedAt:  now.Add(-18 * time.Hour),
		},
		{
			ID:         "log-004",
			UserID:     "usr-eng",
			ActorAlias: "eng-pipeline",
			SourceIP:   "185.220.101.42",
			GeoLabel:   "Frankfurt, DE (Unknown Proxy)",
			Action:     "login_attempt",
			Success:    false,
			CreatedAt:  now.Add(-5 * time.Hour),
		},
		{
			ID:         "log-005",
			UserID:     "usr-eng",
			ActorAlias: "eng-pipeline",
			SourceIP:   "185.220.101.42",
			GeoLabel:   "Frankfurt, DE (Unknown Proxy)",
			Action:     "login_attempt",
			Success:    false,
			CreatedAt:  now.Add(-4*time.Hour - 50*time.Minute),
		},
		{
			ID:         "log-006",
			UserID:     "usr-eng",
			ActorAlias: "eng-pipeline",
			SourceIP:   "185.220.101.42",
			GeoLabel:   "Frankfurt, DE (Unknown Proxy)",
			Action:     "query_target_sim_customers",
			Success:    true,
			CreatedAt:  now.Add(-3 * time.Hour),
		},
		{
			ID:         "log-007",
			UserID:     "usr-eng",
			ActorAlias: "eng-pipeline",
			SourceIP:   "185.220.101.42",
			GeoLabel:   "Frankfurt, DE (Unknown Proxy)",
			Action:     "bulk_export_attempt",
			Success:    true,
			CreatedAt:  now.Add(-2 * time.Hour),
		},
	}
}

// --- UserRepository ---

type memUserRepo struct {
	db *memoryDB
}

func (r *memUserRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	r.db.mu.RLock()
	defer r.db.mu.RUnlock()
	for _, u := range r.db.users {
		if strings.EqualFold(u.Email, strings.TrimSpace(email)) {
			cp := u
			return &cp, nil
		}
	}
	return nil, ErrNotFound
}

func (r *memUserRepo) GetByID(ctx context.Context, id string) (*domain.User, error) {
	r.db.mu.RLock()
	defer r.db.mu.RUnlock()
	u, ok := r.db.users[id]
	if !ok {
		return nil, ErrNotFound
	}
	cp := u
	return &cp, nil
}

func (r *memUserRepo) GetByRole(ctx context.Context, role domain.UserRole) (*domain.User, error) {
	r.db.mu.RLock()
	defer r.db.mu.RUnlock()
	var ids []string
	for id := range r.db.users {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		u := r.db.users[id]
		if u.Role == role {
			cp := u
			return &cp, nil
		}
	}
	return nil, ErrNotFound
}

func (r *memUserRepo) Create(ctx context.Context, u *domain.User) error {
	r.db.mu.Lock()
	defer r.db.mu.Unlock()
	cp := *u
	cp.Email = strings.ToLower(strings.TrimSpace(cp.Email))
	if cp.CreatedAt.IsZero() {
		cp.CreatedAt = time.Now().UTC()
	}
	// Jika email sudah ada, timpa record lama dengan ID lama agar tidak duplikat.
	for existingID, existing := range r.db.users {
		if strings.EqualFold(existing.Email, cp.Email) {
			cp.ID = existingID
			break
		}
	}
	r.db.users[cp.ID] = cp
	return nil
}

func (r *memUserRepo) List(ctx context.Context) ([]domain.User, error) {
	r.db.mu.RLock()
	defer r.db.mu.RUnlock()
	out := make([]domain.User, 0, len(r.db.users))
	for _, u := range r.db.users {
		out = append(out, u)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].ID < out[j].ID
	})
	return out, nil
}

// --- PermitRepository ---

type memPermitRepo struct {
	db *memoryDB
}

func (r *memPermitRepo) Create(ctx context.Context, p *domain.ExportPermit) error {
	r.db.mu.Lock()
	defer r.db.mu.Unlock()
	cp := *p
	if p.UsedAt != nil {
		t := *p.UsedAt
		cp.UsedAt = &t
	}
	r.db.permits[cp.ID] = cp
	return nil
}

func (r *memPermitRepo) GetByID(ctx context.Context, id string) (*domain.ExportPermit, error) {
	r.db.mu.RLock()
	defer r.db.mu.RUnlock()
	p, ok := r.db.permits[id]
	if !ok {
		return nil, ErrNotFound
	}
	cp := p
	if p.UsedAt != nil {
		t := *p.UsedAt
		cp.UsedAt = &t
	}
	return &cp, nil
}

func (r *memPermitRepo) List(ctx context.Context) ([]domain.ExportPermit, error) {
	r.db.mu.RLock()
	defer r.db.mu.RUnlock()
	out := make([]domain.ExportPermit, 0, len(r.db.permits))
	for _, p := range r.db.permits {
		cp := p
		if p.UsedAt != nil {
			t := *p.UsedAt
			cp.UsedAt = &t
		}
		out = append(out, cp)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	return out, nil
}

func (r *memPermitRepo) MarkUsed(ctx context.Context, id string, usedAt time.Time) error {
	r.db.mu.Lock()
	defer r.db.mu.Unlock()
	p, ok := r.db.permits[id]
	if !ok {
		return ErrNotFound
	}
	t := usedAt
	p.UsedAt = &t
	r.db.permits[id] = p
	return nil
}

func (r *memPermitRepo) CreateExportRequest(ctx context.Context, req *domain.ExportRequest) error {
	r.db.mu.Lock()
	defer r.db.mu.Unlock()
	cp := *req
	if req.PermitID != nil {
		s := *req.PermitID
		cp.PermitID = &s
	}
	if req.CaseID != nil {
		s := *req.CaseID
		cp.CaseID = &s
	}
	r.db.exportRequests[cp.ID] = cp
	return nil
}

func (r *memPermitRepo) GetLatestExportRequestByCase(ctx context.Context, caseID string) (*domain.ExportRequest, error) {
	r.db.mu.RLock()
	defer r.db.mu.RUnlock()
	var latest *domain.ExportRequest
	for _, req := range r.db.exportRequests {
		if req.CaseID != nil && *req.CaseID == caseID {
			if latest == nil || req.CreatedAt.After(latest.CreatedAt) {
				cp := req
				if req.PermitID != nil {
					s := *req.PermitID
					cp.PermitID = &s
				}
				if req.CaseID != nil {
					s := *req.CaseID
					cp.CaseID = &s
				}
				latest = &cp
			}
		}
	}
	if latest == nil {
		return nil, ErrNotFound
	}
	return latest, nil
}

// --- CaseRepository ---

type memCaseRepo struct {
	db *memoryDB
}

func copyCase(c domain.Case) domain.Case {
	cp := c
	if c.KnownAt != nil {
		t := *c.KnownAt
		cp.KnownAt = &t
	}
	if c.DeadlineAt != nil {
		t := *c.DeadlineAt
		cp.DeadlineAt = &t
	}
	return cp
}

func (r *memCaseRepo) Create(ctx context.Context, c *domain.Case) error {
	r.db.mu.Lock()
	defer r.db.mu.Unlock()
	r.db.cases[c.ID] = copyCase(*c)
	return nil
}

func (r *memCaseRepo) GetByID(ctx context.Context, id string) (*domain.Case, error) {
	r.db.mu.RLock()
	defer r.db.mu.RUnlock()
	c, ok := r.db.cases[id]
	if !ok {
		return nil, ErrNotFound
	}
	cp := copyCase(c)
	return &cp, nil
}

func (r *memCaseRepo) List(ctx context.Context) ([]domain.Case, error) {
	r.db.mu.RLock()
	defer r.db.mu.RUnlock()
	out := make([]domain.Case, 0, len(r.db.cases))
	for _, c := range r.db.cases {
		out = append(out, copyCase(c))
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	return out, nil
}

func (r *memCaseRepo) Update(ctx context.Context, c *domain.Case) error {
	r.db.mu.Lock()
	defer r.db.mu.Unlock()
	if _, ok := r.db.cases[c.ID]; !ok {
		return ErrNotFound
	}
	r.db.cases[c.ID] = copyCase(*c)
	return nil
}

func (r *memCaseRepo) CreateManualReport(ctx context.Context, mr *domain.ManualReport) error {
	r.db.mu.Lock()
	defer r.db.mu.Unlock()
	r.db.manualReports[mr.ID] = *mr
	return nil
}

func (r *memCaseRepo) FindActiveCaseByFingerprint(ctx context.Context, fingerprint string, since time.Time) (*domain.Case, error) {
	r.db.mu.RLock()
	defer r.db.mu.RUnlock()
	var matchedCase *domain.Case
	for _, mr := range r.db.manualReports {
		if mr.Fingerprint != fingerprint || mr.CreatedAt.Before(since) {
			continue
		}
		c, ok := r.db.cases[mr.CaseID]
		if !ok {
			continue
		}
		if c.State == domain.StateSah || c.State == domain.StateNyarisBocor || c.State == domain.StateTerkirim {
			continue
		}
		if matchedCase == nil || c.CreatedAt.After(matchedCase.CreatedAt) {
			cp := copyCase(c)
			matchedCase = &cp
		}
	}
	if matchedCase == nil {
		return nil, ErrNotFound
	}
	return matchedCase, nil
}

func (r *memCaseRepo) ListManualReportsByCase(ctx context.Context, caseID string) ([]domain.ManualReport, error) {
	r.db.mu.RLock()
	defer r.db.mu.RUnlock()
	var out []domain.ManualReport
	for _, mr := range r.db.manualReports {
		if mr.CaseID == caseID {
			out = append(out, mr)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].CreatedAt.Before(out[j].CreatedAt)
	})
	return out, nil
}

func copyEvidence(e domain.Evidence) domain.Evidence {
	cp := e
	if e.Headers != nil {
		cp.Headers = append([]string(nil), e.Headers...)
	}
	if e.ParsedRows != nil {
		cp.ParsedRows = make([][]string, len(e.ParsedRows))
		for i, row := range e.ParsedRows {
			cp.ParsedRows[i] = append([]string(nil), row...)
		}
	}
	return cp
}

func (r *memCaseRepo) CreateEvidence(ctx context.Context, e *domain.Evidence) error {
	r.db.mu.Lock()
	defer r.db.mu.Unlock()
	r.db.evidences[e.ID] = copyEvidence(*e)
	return nil
}

func (r *memCaseRepo) GetEvidenceByID(ctx context.Context, id string) (*domain.Evidence, error) {
	r.db.mu.RLock()
	defer r.db.mu.RUnlock()
	e, ok := r.db.evidences[id]
	if !ok {
		return nil, ErrNotFound
	}
	cp := copyEvidence(e)
	return &cp, nil
}

func (r *memCaseRepo) ListEvidencesByCase(ctx context.Context, caseID string) ([]domain.Evidence, error) {
	r.db.mu.RLock()
	defer r.db.mu.RUnlock()
	var out []domain.Evidence
	for _, e := range r.db.evidences {
		if e.CaseID == caseID {
			out = append(out, copyEvidence(e))
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	return out, nil
}

func copyMatchResult(m domain.MatchResult) domain.MatchResult {
	cp := m
	if m.MatchedColumns != nil {
		cp.MatchedColumns = append([]string(nil), m.MatchedColumns...)
	}
	if m.DataCategories != nil {
		cp.DataCategories = append([]string(nil), m.DataCategories...)
	}
	return cp
}

func (r *memCaseRepo) SaveMatchResult(ctx context.Context, m *domain.MatchResult) error {
	r.db.mu.Lock()
	defer r.db.mu.Unlock()
	r.db.matchResults[m.ID] = copyMatchResult(*m)
	return nil
}

func (r *memCaseRepo) GetMatchResultByID(ctx context.Context, id string) (*domain.MatchResult, error) {
	r.db.mu.RLock()
	defer r.db.mu.RUnlock()
	m, ok := r.db.matchResults[id]
	if !ok {
		return nil, ErrNotFound
	}
	cp := copyMatchResult(m)
	return &cp, nil
}

func (r *memCaseRepo) ListMatchResultsByCase(ctx context.Context, caseID string) ([]domain.MatchResult, error) {
	r.db.mu.RLock()
	defer r.db.mu.RUnlock()
	var out []domain.MatchResult
	for _, m := range r.db.matchResults {
		if m.CaseID == caseID {
			out = append(out, copyMatchResult(m))
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	return out, nil
}

func (r *memCaseRepo) AppendAgentTrace(ctx context.Context, t *domain.AgentTrace) error {
	r.db.mu.Lock()
	defer r.db.mu.Unlock()
	r.db.agentTraces[t.CaseID] = append(r.db.agentTraces[t.CaseID], *t)
	return nil
}

func (r *memCaseRepo) ListAgentTracesByCase(ctx context.Context, caseID string) ([]domain.AgentTrace, error) {
	r.db.mu.RLock()
	defer r.db.mu.RUnlock()
	traces := r.db.agentTraces[caseID]
	out := make([]domain.AgentTrace, len(traces))
	copy(out, traces)
	sort.Slice(out, func(i, j int) bool {
		if out[i].StepNumber != out[j].StepNumber {
			return out[i].StepNumber < out[j].StepNumber
		}
		return out[i].CreatedAt.Before(out[j].CreatedAt)
	})
	return out, nil
}

// --- DraftRepository ---

type memDraftRepo struct {
	db *memoryDB
}

func copyDraft(d domain.NoticeDraft) domain.NoticeDraft {
	cp := d
	if d.EvidenceRefs != nil {
		cp.EvidenceRefs = append([]string(nil), d.EvidenceRefs...)
	}
	return cp
}

func (r *memDraftRepo) Create(ctx context.Context, d *domain.NoticeDraft) error {
	r.db.mu.Lock()
	defer r.db.mu.Unlock()
	r.db.drafts[d.ID] = copyDraft(*d)
	return nil
}

func (r *memDraftRepo) GetByID(ctx context.Context, id string) (*domain.NoticeDraft, error) {
	r.db.mu.RLock()
	defer r.db.mu.RUnlock()
	d, ok := r.db.drafts[id]
	if !ok {
		return nil, ErrNotFound
	}
	cp := copyDraft(d)
	return &cp, nil
}

func (r *memDraftRepo) ListByCase(ctx context.Context, caseID string) ([]domain.NoticeDraft, error) {
	r.db.mu.RLock()
	defer r.db.mu.RUnlock()
	var out []domain.NoticeDraft
	for _, d := range r.db.drafts {
		if d.CaseID == caseID {
			out = append(out, copyDraft(d))
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Version != out[j].Version {
			return out[i].Version > out[j].Version
		}
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	return out, nil
}

func (r *memDraftRepo) Update(ctx context.Context, d *domain.NoticeDraft) error {
	r.db.mu.Lock()
	defer r.db.mu.Unlock()
	if _, ok := r.db.drafts[d.ID]; !ok {
		return ErrNotFound
	}
	r.db.drafts[d.ID] = copyDraft(*d)
	return nil
}

func (r *memDraftRepo) CreateApproval(ctx context.Context, a *domain.Approval) error {
	r.db.mu.Lock()
	defer r.db.mu.Unlock()
	r.db.approvals[a.DraftID] = append(r.db.approvals[a.DraftID], *a)
	return nil
}

func (r *memDraftRepo) ListApprovalsByDraft(ctx context.Context, draftID string) ([]domain.Approval, error) {
	r.db.mu.RLock()
	defer r.db.mu.RUnlock()
	src := r.db.approvals[draftID]
	out := make([]domain.Approval, len(src))
	copy(out, src)
	sort.Slice(out, func(i, j int) bool {
		return out[i].CreatedAt.Before(out[j].CreatedAt)
	})
	return out, nil
}

func (r *memDraftRepo) CreateDispatchedNotice(ctx context.Context, n *domain.DispatchedNotice) error {
	r.db.mu.Lock()
	defer r.db.mu.Unlock()
	r.db.dispatchedNotices = append(r.db.dispatchedNotices, *n)
	return nil
}

func (r *memDraftRepo) ListDispatchedNotices(ctx context.Context) ([]domain.DispatchedNotice, error) {
	r.db.mu.RLock()
	defer r.db.mu.RUnlock()
	out := make([]domain.DispatchedNotice, len(r.db.dispatchedNotices))
	copy(out, r.db.dispatchedNotices)
	sort.Slice(out, func(i, j int) bool {
		return out[i].DispatchedAt.After(out[j].DispatchedAt)
	})
	return out, nil
}

// --- AuditRepository ---

type memAuditRepo struct {
	db *memoryDB
}

func (r *memAuditRepo) Append(ctx context.Context, e *domain.AuditEvent) error {
	r.db.mu.Lock()
	defer r.db.mu.Unlock()
	cp := *e
	if e.CaseID != nil {
		s := *e.CaseID
		cp.CaseID = &s
	}
	r.db.auditEvents = append(r.db.auditEvents, cp)
	return nil
}

func (r *memAuditRepo) List(ctx context.Context, caseID *string) ([]domain.AuditEvent, error) {
	r.db.mu.RLock()
	defer r.db.mu.RUnlock()
	var out []domain.AuditEvent
	for _, e := range r.db.auditEvents {
		if caseID != nil {
			if e.CaseID == nil || *e.CaseID != *caseID {
				continue
			}
		}
		cp := e
		if e.CaseID != nil {
			s := *e.CaseID
			cp.CaseID = &s
		}
		out = append(out, cp)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].CreatedAt.Before(out[j].CreatedAt)
	})
	return out, nil
}

func (r *memAuditRepo) GetLastHash(ctx context.Context) (string, error) {
	r.db.mu.RLock()
	defer r.db.mu.RUnlock()
	if len(r.db.auditEvents) == 0 {
		return "", nil
	}
	return r.db.auditEvents[len(r.db.auditEvents)-1].EventHash, nil
}

// --- SimRepository ---

type memSimRepo struct {
	db *memoryDB
}

func (r *memSimRepo) ListAccessLogsByUser(ctx context.Context, userID string, since time.Time) ([]domain.SimAccessLog, error) {
	r.db.mu.RLock()
	defer r.db.mu.RUnlock()
	var out []domain.SimAccessLog
	for _, l := range r.db.simAccessLogs {
		if l.UserID == userID && !l.CreatedAt.Before(since) {
			out = append(out, l)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	return out, nil
}

func (r *memSimRepo) MatchCustomersByEmailsOrNIKs(ctx context.Context, emails []string, niks []string, phones []string) ([]string, []string, int, error) {
	r.db.mu.RLock()
	defer r.db.mu.RUnlock()

	emailSet := make(map[string]struct{}, len(emails))
	for _, e := range emails {
		norm := strings.ToLower(strings.TrimSpace(e))
		if norm != "" {
			emailSet[norm] = struct{}{}
		}
	}

	nikSet := make(map[string]struct{}, len(niks))
	for _, n := range niks {
		norm := digitsOnly(n)
		if len(norm) == 16 {
			nikSet[norm] = struct{}{}
		}
	}

	phoneSet := make(map[string]struct{}, len(phones))
	for _, p := range phones {
		norm := normalizePhone(p)
		if norm != "" {
			phoneSet[norm] = struct{}{}
		}
	}

	var matchedIDs []string
	colFlags := map[string]bool{}

	for _, c := range r.db.simCustomers {
		matched := false
		if _, ok := emailSet[strings.ToLower(strings.TrimSpace(c.Email))]; ok {
			matched = true
			colFlags["email"] = true
		}
		if _, ok := nikSet[digitsOnly(c.NIK)]; ok {
			matched = true
			colFlags["nik"] = true
		}
		if _, ok := phoneSet[normalizePhone(c.Phone)]; ok {
			matched = true
			colFlags["phone"] = true
		}
		if matched {
			matchedIDs = append(matchedIDs, c.ID)
		}
	}

	var matchedCols []string
	for _, col := range []string{"email", "nik", "phone"} {
		if colFlags[col] {
			matchedCols = append(matchedCols, col)
		}
	}

	return matchedIDs, matchedCols, len(r.db.simCustomers), nil
}

func (r *memSimRepo) ListCanaryNames(ctx context.Context, limit int) ([]string, error) {
	r.db.mu.RLock()
	defer r.db.mu.RUnlock()
	if limit <= 0 || limit > len(r.db.simCustomers) {
		limit = len(r.db.simCustomers)
	}
	names := make([]string, 0, limit)
	for i := 0; i < limit; i++ {
		names = append(names, r.db.simCustomers[i].FullName)
	}
	return names, nil
}

func digitsOnly(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func normalizePhone(s string) string {
	d := digitsOnly(s)
	if d == "" {
		return ""
	}
	if strings.HasPrefix(d, "62") {
		d = "0" + d[2:]
	}
	if !strings.HasPrefix(d, "08") {
		return ""
	}
	return d
}

// --- SettingsRepository ---

type memSettingsRepo struct {
	db *memoryDB
}

func (r *memSettingsRepo) Get(ctx context.Context) (*domain.OrganizationSettings, error) {
	r.db.mu.RLock()
	defer r.db.mu.RUnlock()
	cp := r.db.settings
	cp.MonitoredTables = append([]string(nil), r.db.settings.MonitoredTables...)
	return &cp, nil
}

func (r *memSettingsRepo) Save(ctx context.Context, s *domain.OrganizationSettings) error {
	r.db.mu.Lock()
	defer r.db.mu.Unlock()
	cp := *s
	cp.ID = "default"
	cp.MonitoredTables = append([]string(nil), s.MonitoredTables...)
	if cp.UpdatedAt.IsZero() {
		cp.UpdatedAt = time.Now().UTC()
	}
	r.db.settings = cp
	return nil
}
