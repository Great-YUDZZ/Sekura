-- 001_init_roles_schemas.sql
-- Inisialisasi role dan schema untuk pemisahan privilege Sekura (RW app vs RO target_sim).

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'sekura_app_rw') THEN
        CREATE ROLE sekura_app_rw WITH LOGIN PASSWORD 'sekura_app_pass';
    END IF;

    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'sekura_sim_ro') THEN
        CREATE ROLE sekura_sim_ro WITH LOGIN PASSWORD 'sekura_sim_pass';
    END IF;
END
$$;

CREATE SCHEMA IF NOT EXISTS sekura_app;
CREATE SCHEMA IF NOT EXISTS target_sim;

GRANT ALL ON SCHEMA sekura_app TO sekura_app_rw;
REVOKE ALL ON SCHEMA sekura_app FROM sekura_sim_ro;

GRANT USAGE ON SCHEMA target_sim TO sekura_sim_ro;
GRANT USAGE ON SCHEMA target_sim TO sekura_app_rw;
