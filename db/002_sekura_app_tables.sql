-- 002_sekura_app_tables.sql
-- Tabel aplikasi Sekura pada schema sekura_app dan trigger append-only untuk audit_events.

CREATE TABLE IF NOT EXISTS sekura_app.users (
    id            TEXT PRIMARY KEY,
    email         TEXT NOT NULL UNIQUE,
    name          TEXT NOT NULL,
    role          TEXT NOT NULL CHECK (role IN ('cto', 'backup_approver', 'engineer')),
    password_hash TEXT NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS sekura_app.export_permits (
    id          TEXT PRIMARY KEY,
    table_name  TEXT NOT NULL,
    max_rows    INTEGER NOT NULL CHECK (max_rows > 0),
    destination TEXT NOT NULL,
    issued_by   TEXT NOT NULL REFERENCES sekura_app.users(id),
    valid_until TIMESTAMPTZ NOT NULL,
    used_at     TIMESTAMPTZ,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS sekura_app.cases (
    id               TEXT PRIMARY KEY,
    title            TEXT NOT NULL,
    source           TEXT NOT NULL CHECK (source IN ('export_gate', 'break_glass', 'manual_report')),
    state            TEXT NOT NULL CHECK (state IN (
        'dugaan',
        'investigasi',
        'menunggu_keputusan',
        'sah',
        'nyaris_bocor',
        'insiden',
        'draf_disusun',
        'menunggu_approval',
        'disetujui',
        'terkirim',
        'gagal_kirim'
    )),
    priority         TEXT NOT NULL CHECK (priority IN ('normal', 'high', 'critical')),
    involved_user_id TEXT NOT NULL,
    assigned_role    TEXT NOT NULL CHECK (assigned_role IN ('cto', 'backup_approver', 'engineer')),
    summary          TEXT NOT NULL DEFAULT '',
    agent_conclusion TEXT NOT NULL DEFAULT '',
    confidence       TEXT NOT NULL DEFAULT '',
    known_at         TIMESTAMPTZ,
    deadline_at      TIMESTAMPTZ,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS sekura_app.export_requests (
    id                 TEXT PRIMARY KEY,
    permit_id          TEXT REFERENCES sekura_app.export_permits(id),
    requested_by       TEXT NOT NULL,
    table_name         TEXT NOT NULL,
    row_count          INTEGER NOT NULL CHECK (row_count >= 0),
    destination        TEXT NOT NULL,
    source_ip          TEXT NOT NULL,
    status             TEXT NOT NULL CHECK (status IN ('allowed', 'blocked', 'break_glass')),
    is_break_glass     BOOLEAN NOT NULL DEFAULT FALSE,
    break_glass_reason TEXT NOT NULL DEFAULT '',
    case_id            TEXT REFERENCES sekura_app.cases(id),
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS sekura_app.manual_reports (
    id            TEXT PRIMARY KEY,
    case_id       TEXT NOT NULL REFERENCES sekura_app.cases(id) ON DELETE CASCADE,
    reporter_id   TEXT NOT NULL REFERENCES sekura_app.users(id),
    source_type   TEXT NOT NULL,
    discovered_at TIMESTAMPTZ NOT NULL,
    description   TEXT NOT NULL,
    fingerprint   TEXT NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS sekura_app.evidences (
    id           TEXT PRIMARY KEY,
    case_id      TEXT NOT NULL REFERENCES sekura_app.cases(id) ON DELETE CASCADE,
    kind         TEXT NOT NULL CHECK (kind IN ('leaked_file', 'gate_alert', 'access_log')),
    filename     TEXT NOT NULL DEFAULT '',
    content_hash TEXT NOT NULL,
    raw_preview  TEXT NOT NULL DEFAULT '',
    parsed_rows  JSONB NOT NULL DEFAULT '[]'::jsonb,
    headers      JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS sekura_app.match_results (
    id                   TEXT PRIMARY KEY,
    case_id              TEXT NOT NULL REFERENCES sekura_app.cases(id) ON DELETE CASCADE,
    evidence_id          TEXT NOT NULL REFERENCES sekura_app.evidences(id) ON DELETE CASCADE,
    matched_table        TEXT NOT NULL,
    matched_columns      JSONB NOT NULL DEFAULT '[]'::jsonb,
    match_percentage     DOUBLE PRECISION NOT NULL DEFAULT 0,
    sample_row_count     INTEGER NOT NULL DEFAULT 0,
    unique_subject_count INTEGER NOT NULL DEFAULT 0,
    data_categories      JSONB NOT NULL DEFAULT '[]'::jsonb,
    is_specific_data     BOOLEAN NOT NULL DEFAULT FALSE,
    confidence_level     TEXT NOT NULL DEFAULT '',
    created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS sekura_app.agent_traces (
    id          TEXT PRIMARY KEY,
    case_id     TEXT NOT NULL REFERENCES sekura_app.cases(id) ON DELETE CASCADE,
    step_number INTEGER NOT NULL,
    event_type  TEXT NOT NULL CHECK (event_type IN ('thought', 'tool_call', 'tool_result', 'conclusion', 'error')),
    tool_name   TEXT NOT NULL DEFAULT '',
    input_json  TEXT NOT NULL DEFAULT '',
    output_json TEXT NOT NULL DEFAULT '',
    message     TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS sekura_app.notice_drafts (
    id             TEXT PRIMARY KEY,
    case_id        TEXT NOT NULL REFERENCES sekura_app.cases(id) ON DELETE CASCADE,
    version        INTEGER NOT NULL CHECK (version > 0),
    recipient_type TEXT NOT NULL CHECK (recipient_type IN ('regulator', 'subject')),
    recipient_addr TEXT NOT NULL,
    subject        TEXT NOT NULL,
    body_markdown  TEXT NOT NULL,
    evidence_refs  JSONB NOT NULL DEFAULT '[]'::jsonb,
    content_hash   TEXT NOT NULL,
    status         TEXT NOT NULL CHECK (status IN ('draf_disusun', 'menunggu_approval', 'disetujui', 'ditolak', 'terkirim')),
    created_by     TEXT NOT NULL REFERENCES sekura_app.users(id),
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS sekura_app.approvals (
    id           TEXT PRIMARY KEY,
    case_id      TEXT NOT NULL REFERENCES sekura_app.cases(id) ON DELETE CASCADE,
    draft_id     TEXT NOT NULL REFERENCES sekura_app.notice_drafts(id) ON DELETE CASCADE,
    approver_id  TEXT NOT NULL REFERENCES sekura_app.users(id),
    decision     TEXT NOT NULL CHECK (decision IN ('approved', 'rejected')),
    reason       TEXT NOT NULL DEFAULT '',
    content_hash TEXT NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS sekura_app.dispatched_notices (
    id             TEXT PRIMARY KEY,
    case_id        TEXT NOT NULL REFERENCES sekura_app.cases(id) ON DELETE CASCADE,
    draft_id       TEXT NOT NULL REFERENCES sekura_app.notice_drafts(id),
    recipient_type TEXT NOT NULL CHECK (recipient_type IN ('regulator', 'subject')),
    recipient_addr TEXT NOT NULL,
    subject        TEXT NOT NULL,
    body_markdown  TEXT NOT NULL,
    content_hash   TEXT NOT NULL,
    dispatched_by  TEXT NOT NULL REFERENCES sekura_app.users(id),
    dispatched_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS sekura_app.audit_events (
    id           TEXT PRIMARY KEY,
    case_id      TEXT REFERENCES sekura_app.cases(id),
    actor_id     TEXT NOT NULL,
    actor_role   TEXT NOT NULL,
    action       TEXT NOT NULL,
    payload_json TEXT NOT NULL,
    prev_hash    TEXT NOT NULL,
    event_hash   TEXT NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Indexes untuk query operasional dan audit chain.
CREATE INDEX IF NOT EXISTS idx_cases_state ON sekura_app.cases(state);
CREATE INDEX IF NOT EXISTS idx_export_requests_case_id ON sekura_app.export_requests(case_id);
CREATE INDEX IF NOT EXISTS idx_manual_reports_fingerprint ON sekura_app.manual_reports(fingerprint);
CREATE INDEX IF NOT EXISTS idx_evidences_case_id ON sekura_app.evidences(case_id);
CREATE INDEX IF NOT EXISTS idx_match_results_case_id ON sekura_app.match_results(case_id);
CREATE INDEX IF NOT EXISTS idx_agent_traces_case_step ON sekura_app.agent_traces(case_id, step_number);
CREATE INDEX IF NOT EXISTS idx_notice_drafts_case_id ON sekura_app.notice_drafts(case_id);
CREATE INDEX IF NOT EXISTS idx_approvals_draft_id ON sekura_app.approvals(draft_id);
CREATE INDEX IF NOT EXISTS idx_audit_events_case_created ON sekura_app.audit_events(case_id, created_at);

-- Trigger append-only untuk mencegah modifikasi atau penghapusan audit_events.
CREATE OR REPLACE FUNCTION sekura_app.prevent_audit_mutation()
RETURNS TRIGGER AS $$
BEGIN
    RAISE EXCEPTION 'audit_events is append-only';
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_prevent_audit_mutation ON sekura_app.audit_events;
CREATE TRIGGER trg_prevent_audit_mutation
    BEFORE UPDATE OR DELETE ON sekura_app.audit_events
    FOR EACH ROW
    EXECUTE FUNCTION sekura_app.prevent_audit_mutation();

-- Hak akses penuh untuk role aplikasi sekura_app_rw pada semua tabel di schema sekura_app.
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA sekura_app TO sekura_app_rw;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA sekura_app TO sekura_app_rw;
ALTER DEFAULT PRIVILEGES IN SCHEMA sekura_app GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO sekura_app_rw;
