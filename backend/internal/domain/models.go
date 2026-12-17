package domain

import "time"

// Role pengguna di Sekura.
type UserRole string

const (
	RoleCTO            UserRole = "cto"
	RoleBackupApprover UserRole = "backup_approver"
	RoleEngineer       UserRole = "engineer"
)

// CaseState adalah status resmi dalam state machine kasus Sekura.
type CaseState string

const (
	StateDugaan            CaseState = "dugaan"
	StateInvestigasi       CaseState = "investigasi"
	StateMenungguKeputusan CaseState = "menunggu_keputusan"
	StateSah               CaseState = "sah"
	StateNyarisBocor       CaseState = "nyaris_bocor"
	StateInsiden           CaseState = "insiden"
	StateDrafDisusun       CaseState = "draf_disusun"
	StateMenungguApproval  CaseState = "menunggu_approval"
	StateDisetujui         CaseState = "disetujui"
	StateTerkirim          CaseState = "terkirim"
	StateGagalKirim        CaseState = "gagal_kirim"
)

type User struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	Name         string    `json:"name"`
	Role         UserRole  `json:"role"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

type ExportPermit struct {
	ID          string     `json:"id"`
	TableName   string     `json:"table_name"`
	MaxRows     int        `json:"max_rows"`
	Destination string     `json:"destination"`
	IssuedBy    string     `json:"issued_by"`
	ValidUntil  time.Time  `json:"valid_until"`
	UsedAt      *time.Time `json:"used_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

type ExportRequest struct {
	ID               string    `json:"id"`
	PermitID         *string   `json:"permit_id,omitempty"`
	RequestedBy      string    `json:"requested_by"`
	TableName        string    `json:"table_name"`
	RowCount         int       `json:"row_count"`
	Destination      string    `json:"destination"`
	SourceIP         string    `json:"source_ip"`
	Status           string    `json:"status"` // allowed, blocked, break_glass
	IsBreakGlass     bool      `json:"is_break_glass"`
	BreakGlassReason string    `json:"break_glass_reason,omitempty"`
	CaseID           *string   `json:"case_id,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
}

type Case struct {
	ID              string     `json:"id"`
	Title           string     `json:"title"`
	Source          string     `json:"source"` // export_gate, break_glass, manual_report
	State           CaseState  `json:"state"`
	Priority        string     `json:"priority"` // normal, high, critical
	InvolvedUserID  string     `json:"involved_user_id"`
	AssignedRole    UserRole   `json:"assigned_role"`
	Summary         string     `json:"summary"`
	AgentConclusion string     `json:"agent_conclusion,omitempty"`
	Confidence      string     `json:"confidence,omitempty"`
	KnownAt         *time.Time `json:"known_at,omitempty"`
	DeadlineAt      *time.Time `json:"deadline_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type ManualReport struct {
	ID          string    `json:"id"`
	CaseID      string    `json:"case_id"`
	ReporterID  string    `json:"reporter_id"`
	SourceType  string    `json:"source_type"`
	DiscoveredAt time.Time `json:"discovered_at"`
	Description string    `json:"description"`
	Fingerprint string    `json:"fingerprint"`
	CreatedAt   time.Time `json:"created_at"`
}

type Evidence struct {
	ID           string    `json:"id"`
	CaseID       string    `json:"case_id"`
	Kind         string    `json:"kind"` // leaked_file, gate_alert, access_log
	Filename     string    `json:"filename,omitempty"`
	ContentHash  string    `json:"content_hash"`
	RawPreview   string    `json:"-"` // Dilarang keras dikirim ke LLM
	ParsedRows   [][]string `json:"-"` // Disimpan internal untuk matching deterministik
	Headers      []string  `json:"headers,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

type MatchResult struct {
	ID                string    `json:"id"`
	CaseID            string    `json:"case_id"`
	EvidenceID        string    `json:"evidence_id"`
	MatchedTable      string    `json:"matched_table"`
	MatchedColumns    []string  `json:"matched_columns"`
	MatchPercentage   float64   `json:"match_percentage"`
	SampleRowCount    int       `json:"sample_row_count"`
	UniqueSubjectCount int      `json:"unique_subject_count"`
	DataCategories    []string  `json:"data_categories"`
	IsSpecificData    bool      `json:"is_specific_data"`
	ConfidenceLevel   string    `json:"confidence_level"`
	CreatedAt         time.Time `json:"created_at"`
}

type AgentTrace struct {
	ID          string    `json:"id"`
	CaseID      string    `json:"case_id"`
	StepNumber  int       `json:"step_number"`
	EventType   string    `json:"event_type"` // thought, tool_call, tool_result, conclusion, error
	ToolName    string    `json:"tool_name,omitempty"`
	InputJSON   string    `json:"input_json,omitempty"`
	OutputJSON  string    `json:"output_json,omitempty"` // Selalu sudah termasking
	Message     string    `json:"message"`
	CreatedAt   time.Time `json:"created_at"`
}

type NoticeDraft struct {
	ID            string    `json:"id"`
	CaseID        string    `json:"case_id"`
	Version       int       `json:"version"`
	RecipientType string    `json:"recipient_type"` // regulator, subject
	RecipientAddr string    `json:"recipient_addr"`
	Subject       string    `json:"subject"`
	BodyMarkdown  string    `json:"body_markdown"`
	EvidenceRefs  []string  `json:"evidence_refs"`
	ContentHash   string    `json:"content_hash"`
	Status        string    `json:"status"` // draf_disusun, menunggu_approval, disetujui, ditolak, terkirim
	CreatedBy     string    `json:"created_by"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type Approval struct {
	ID          string    `json:"id"`
	CaseID      string    `json:"case_id"`
	DraftID     string    `json:"draft_id"`
	ApproverID  string    `json:"approver_id"`
	Decision    string    `json:"decision"` // approved, rejected
	Reason      string    `json:"reason"`
	ContentHash string    `json:"content_hash"`
	CreatedAt   time.Time `json:"created_at"`
}

type DispatchedNotice struct {
	ID            string    `json:"id"`
	CaseID        string    `json:"case_id"`
	DraftID       string    `json:"draft_id"`
	RecipientType string    `json:"recipient_type"`
	RecipientAddr string    `json:"recipient_addr"`
	Subject       string    `json:"subject"`
	BodyMarkdown  string    `json:"body_markdown"`
	ContentHash   string    `json:"content_hash"`
	DispatchedBy  string    `json:"dispatched_by"`
	DispatchedAt  time.Time `json:"dispatched_at"`
}

type AuditEvent struct {
	ID          string    `json:"id"`
	CaseID      *string   `json:"case_id,omitempty"`
	ActorID     string    `json:"actor_id"`
	ActorRole   string    `json:"actor_role"`
	Action      string    `json:"action"`
	PayloadJSON string    `json:"payload_json"`
	PrevHash    string    `json:"prev_hash"`
	EventHash   string    `json:"event_hash"`
	CreatedAt   time.Time `json:"created_at"`
}

// SimCustomer adalah data sintetis di schema target_sim (read-only).
type SimCustomer struct {
	ID       string `json:"id"`
	FullName string `json:"full_name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	NIK      string `json:"nik"`
	Segment  string `json:"segment"`
}

type SimAccessLog struct {
	ID         string    `json:"id"`
	UserID     string    `json:"user_id"`
	ActorAlias string    `json:"actor_alias"`
	SourceIP   string    `json:"source_ip"`
	GeoLabel   string    `json:"geo_label"`
	Action     string    `json:"action"`
	Success    bool      `json:"success"`
	CreatedAt  time.Time `json:"created_at"`
}

// OrganizationSettings menyimpan konfigurasi self-hosted perusahaan (rahasia terenkripsi AES-256-GCM).
type OrganizationSettings struct {
	ID              string    `json:"id"`
	OrgName         string    `json:"org_name"`
	RegulatorName   string    `json:"regulator_name"`
	RegulatorEmail  string    `json:"regulator_email"`
	MonitoredTables []string  `json:"monitored_tables"`
	DBMode          string    `json:"db_mode"` // builtin_sim | external_postgres
	TargetDBURLEnc  string    `json:"-"`
	AIProvider      string    `json:"ai_provider"` // gemini | openai_compat | mock
	AIBaseURL       string    `json:"ai_base_url,omitempty"`
	AIModel         string    `json:"ai_model"`
	AIAPIKeyEnc     string    `json:"-"`
	SetupCompleted  bool      `json:"setup_completed"`
	UpdatedBy       string    `json:"updated_by"`
	UpdatedAt       time.Time `json:"updated_at"`
}
