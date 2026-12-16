-- 005_organization_settings.sql
-- Tabel konfigurasi organisasi self-hosted untuk Sekura Setup Wizard.
-- Rahasia (target_db_url_enc dan ai_api_key_enc) disimpan terenkripsi AES-256-GCM.

CREATE TABLE IF NOT EXISTS sekura_app.organization_settings (
    id                TEXT PRIMARY KEY DEFAULT 'default',
    org_name          TEXT NOT NULL DEFAULT 'Sekura Demo Startup',
    regulator_name    TEXT NOT NULL DEFAULT 'Komdigi - Pengawas Pelindungan Data Pribadi',
    regulator_email   TEXT NOT NULL DEFAULT 'pdp-pengawasan@komdigi.go.id',
    monitored_tables  TEXT[] NOT NULL DEFAULT ARRAY['customers', 'transactions'],
    db_mode           TEXT NOT NULL DEFAULT 'builtin_sim', -- builtin_sim | external_postgres
    target_db_url_enc TEXT NOT NULL DEFAULT '',
    ai_provider       TEXT NOT NULL DEFAULT 'mock', -- gemini | openai_compat | mock
    ai_base_url       TEXT NOT NULL DEFAULT '',
    ai_model          TEXT NOT NULL DEFAULT 'gemini-2.5-flash',
    ai_api_key_enc    TEXT NOT NULL DEFAULT '',
    setup_completed   BOOLEAN NOT NULL DEFAULT FALSE,
    updated_by        TEXT NOT NULL DEFAULT 'system',
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE sekura_app.organization_settings TO sekura_app_rw;
