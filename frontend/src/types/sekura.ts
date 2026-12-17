export type UserRole = "cto" | "backup_approver" | "engineer";

export type CaseState =
  | "dugaan"
  | "investigasi"
  | "menunggu_keputusan"
  | "sah"
  | "nyaris_bocor"
  | "insiden"
  | "draf_disusun"
  | "menunggu_approval"
  | "disetujui"
  | "terkirim"
  | "gagal_kirim";

export type CaseSource = "export_gate" | "break_glass" | "manual_report";

export type CasePriority = "normal" | "high" | "critical";

export type ExportRequestStatus = "allowed" | "blocked" | "break_glass";

export type TraceEventType =
  "thought" | "tool_call" | "tool_result" | "conclusion" | "error";

export type RecipientType = "regulator" | "subject";

export type NoticeDraftStatus =
  "draf_disusun" | "menunggu_approval" | "disetujui" | "ditolak" | "terkirim";

export type ApprovalDecision = "approved" | "rejected";

export interface User {
  id: string;
  email: string;
  name: string;
  role: UserRole;
  created_at: string;
}

export interface ExportPermit {
  id: string;
  table_name: string;
  max_rows: number;
  destination: string;
  issued_by: string;
  valid_until: string;
  used_at?: string;
  created_at: string;
}

export interface ExportRequest {
  id: string;
  permit_id?: string;
  requested_by: string;
  table_name: string;
  row_count: number;
  destination: string;
  source_ip: string;
  status: ExportRequestStatus;
  is_break_glass: boolean;
  break_glass_reason?: string;
  case_id?: string;
  created_at: string;
}

export interface Case {
  id: string;
  title: string;
  source: CaseSource;
  state: CaseState;
  priority: CasePriority;
  involved_user_id: string;
  assigned_role: UserRole;
  summary: string;
  agent_conclusion?: string;
  confidence?: string;
  known_at?: string;
  deadline_at?: string;
  created_at: string;
  updated_at: string;
}

export interface ManualReport {
  id: string;
  case_id: string;
  reporter_id: string;
  source_type: string;
  discovered_at: string;
  description: string;
  fingerprint: string;
  created_at: string;
}

export interface Evidence {
  id: string;
  case_id: string;
  kind: "leaked_file" | "gate_alert" | "access_log" | string;
  filename?: string;
  content_hash: string;
  headers?: string[];
  created_at: string;
}

export interface MatchResult {
  id: string;
  case_id: string;
  evidence_id: string;
  matched_table: string;
  matched_columns: string[];
  match_percentage: number;
  sample_row_count: number;
  unique_subject_count: number;
  data_categories: string[];
  is_specific_data: boolean;
  confidence_level: string;
  created_at: string;
}

export interface AgentTrace {
  id: string;
  case_id: string;
  step_number: number;
  event_type: TraceEventType;
  tool_name?: string;
  input_json?: string;
  output_json?: string;
  message: string;
  created_at: string;
}

export interface NoticeDraft {
  id: string;
  case_id: string;
  version: number;
  recipient_type: RecipientType;
  recipient_addr: string;
  subject: string;
  body_markdown: string;
  evidence_refs: string[];
  content_hash: string;
  status: NoticeDraftStatus;
  created_by: string;
  created_at: string;
  updated_at: string;
}

export interface Approval {
  id: string;
  case_id: string;
  draft_id: string;
  approver_id: string;
  decision: ApprovalDecision;
  reason: string;
  content_hash: string;
  created_at: string;
}

export interface DispatchedNotice {
  id: string;
  case_id: string;
  draft_id: string;
  recipient_type: RecipientType;
  recipient_addr: string;
  subject: string;
  body_markdown: string;
  content_hash: string;
  dispatched_by: string;
  dispatched_at: string;
}

export interface AuditEvent {
  id: string;
  case_id?: string;
  actor_id: string;
  actor_role: string;
  action: string;
  payload_json: string;
  prev_hash: string;
  event_hash: string;
  created_at: string;
}

export interface CaseDetailResponse {
  case: Case;
  manual_reports: ManualReport[];
  evidences: Evidence[];
  match_results: MatchResult[];
  traces: AgentTrace[];
  drafts: NoticeDraft[];
  audit_events: AuditEvent[];
  export_request?: ExportRequest;
}

export interface AuditVerifyResponse {
  valid: boolean;
  total_events: number;
  broken_index: number;
  reason: string;
}

export interface ExportGateResponse {
  allowed: boolean;
  reason: string;
  request: ExportRequest;
  case?: Case;
}

export interface CreatePermitPayload {
  table_name: string;
  max_rows: number;
  destination: string;
  valid_hours: number;
}

export interface RunExportGatePayload {
  permit_id?: string;
  table_name: string;
  row_count: number;
  destination: string;
  source_ip: string;
}

export interface RunBreakGlassPayload {
  table_name: string;
  row_count: number;
  destination: string;
  source_ip: string;
  reason: string;
}

export interface SubmitReportPayload {
  source_type: string;
  discovered_at: string;
  description: string;
  file?: File | null;
}

export interface Hitl1DecisionPayload {
  decision: "sah" | "nyaris_bocor" | "insiden" | "investigasi";
  reason: string;
}

export interface UpdateDraftPayload {
  recipient_addr: string;
  subject: string;
  body_markdown: string;
}

export interface DraftApprovalPayload {
  reason: string;
}

export type SetupDBMode = "builtin_sim" | "external_postgres";
export type SetupAIProvider = "gemini" | "openai_compat" | "mock";

export interface SetupStatus {
  setup_completed: boolean;
  setup_token_required?: boolean;
  demo_login_enabled?: boolean;
  org_name: string;
  regulator_name: string;
  regulator_email: string;
  monitored_tables: string[];
  db_mode: SetupDBMode;
  has_target_db_url: boolean;
  ai_provider: SetupAIProvider;
  ai_base_url?: string;
  ai_model: string;
  has_api_key: boolean;
  api_key_masked?: string;
  active_llm_provider: string;
  updated_by: string;
  updated_at: string;
}

export interface TestDBResult {
  connected: boolean;
  read_only_checked: boolean;
  is_read_only: boolean;
  message: string;
  write_grant_count: number;
}

export interface TestLLMResult {
  connected: boolean;
  provider_name: string;
  reply_preview?: string;
  message: string;
}

export interface AdminAccountInput {
  name: string;
  email: string;
  password: string;
}

export interface SetupUpdatePayload {
  org_name?: string;
  regulator_name?: string;
  regulator_email?: string;
  monitored_tables?: string[];
  db_mode?: SetupDBMode;
  target_db_url?: string;
  ai_provider?: SetupAIProvider;
  ai_base_url?: string;
  ai_model?: string;
  ai_api_key?: string;
  use_demo_preset?: boolean;
  cto_account?: AdminAccountInput;
  backup_account?: AdminAccountInput;
}

export interface CreateUserPayload {
  name: string;
  email: string;
  role: UserRole;
  password: string;
}
