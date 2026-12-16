-- 003_target_sim_tables.sql
-- Tabel simulasi target pada schema target_sim yang hanya dapat dibaca oleh sekura_sim_ro.

CREATE TABLE IF NOT EXISTS target_sim.customers (
    id        TEXT PRIMARY KEY,
    full_name TEXT NOT NULL,
    email     TEXT NOT NULL,
    phone     TEXT NOT NULL,
    nik       TEXT NOT NULL,
    segment   TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS target_sim.transactions (
    id          TEXT PRIMARY KEY,
    customer_id TEXT NOT NULL REFERENCES target_sim.customers(id),
    amount      BIGINT NOT NULL,
    currency    TEXT NOT NULL DEFAULT 'IDR',
    channel     TEXT NOT NULL,
    status      TEXT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS target_sim.access_logs (
    id          TEXT PRIMARY KEY,
    user_id     TEXT NOT NULL,
    actor_alias TEXT NOT NULL,
    source_ip   TEXT NOT NULL,
    geo_label   TEXT NOT NULL,
    action      TEXT NOT NULL,
    success     BOOLEAN NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_sim_customers_email ON target_sim.customers(email);
CREATE INDEX IF NOT EXISTS idx_sim_customers_nik ON target_sim.customers(nik);
CREATE INDEX IF NOT EXISTS idx_sim_access_logs_user_created ON target_sim.access_logs(user_id, created_at);

-- Penegakan prinsip least-privilege: hanya SELECT untuk sekura_sim_ro.
REVOKE ALL ON ALL TABLES IN SCHEMA target_sim FROM PUBLIC;
REVOKE INSERT, UPDATE, DELETE, TRUNCATE ON ALL TABLES IN SCHEMA target_sim FROM sekura_sim_ro;
GRANT SELECT ON ALL TABLES IN SCHEMA target_sim TO sekura_sim_ro;
