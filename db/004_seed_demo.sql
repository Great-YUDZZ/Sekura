-- 004_seed_demo.sql
-- Seed data demo untuk sekura_app (users, export_permits) dan target_sim (customers, transactions, access_logs).
-- Password semua user demo: 'sekura123' (bcrypt cost 10).

INSERT INTO sekura_app.users (id, email, name, role, password_hash)
VALUES
    ('usr-cto', 'cto@sekura.demo', 'Raka Pratama (CTO)', 'cto', '$2a$10$/Hm2cR2Om7ReHFPBVn9s3ODetgYTqm/byFzwpALmo978HzIQJU2J2'),
    ('usr-ceo', 'ceo@sekura.demo', 'Sinta Wijaya (CEO / Legal)', 'backup_approver', '$2a$10$/Hm2cR2Om7ReHFPBVn9s3ODetgYTqm/byFzwpALmo978HzIQJU2J2'),
    ('usr-eng', 'eng@sekura.demo', 'Bima Santoso (Backend Engineer)', 'engineer', '$2a$10$/Hm2cR2Om7ReHFPBVn9s3ODetgYTqm/byFzwpALmo978HzIQJU2J2')
ON CONFLICT (email) DO NOTHING;

INSERT INTO sekura_app.export_permits (id, table_name, max_rows, destination, issued_by, valid_until)
VALUES
    ('permit-demo-001', 'target_sim.transactions', 500, 'internal_bi_warehouse', 'usr-cto', NOW() + INTERVAL '30 days')
ON CONFLICT (id) DO NOTHING;

-- Data nasabah sintetis di schema target_sim (khusus simulasi dan pencocokan deterministik).
INSERT INTO target_sim.customers (id, full_name, email, phone, nik, segment)
VALUES
    ('cust-001', 'Ahmad Fauzi', 'ahmad.fauzi@sim.sekura.local', '+6281234567001', '3201010101880001', 'priority'),
    ('cust-002', 'Dewi Lestari', 'dewi.lestari@sim.sekura.local', '+6281234567002', '3201014502900002', 'priority'),
    ('cust-003', 'Hendra Wijaya', 'hendra.wijaya@sim.sekura.local', '081345678003', '3273011203850003', 'retail'),
    ('cust-004', 'Siti Aminah', 'siti.aminah@sim.sekura.local', '081345678004', '3171025504920004', 'retail'),
    ('cust-005', 'Rendra Kusuma', 'rendra.kusuma@sim.sekura.local', '+6281567890005', '3174031805870005', 'corporate'),
    ('cust-006', 'Nadia Putri', 'nadia.putri@sim.sekura.local', '+6281567890006', '3275046106950006', 'retail'),
    ('cust-007', 'Fajar Nugroho', 'fajar.nugroho@sim.sekura.local', '081789012007', '3578052207890007', 'sme'),
    ('cust-008', 'Ratna Sari', 'ratna.sari@sim.sekura.local', '081789012008', '3374066408910008', 'priority'),
    ('cust-009', 'Dimas Prasetyo', 'dimas.prasetyo@sim.sekura.local', '+6281901234009', '3471071009930009', 'retail'),
    ('cust-010', 'Maya Anggraini', 'maya.anggraini@sim.sekura.local', '+6281901234010', '3204084810940010', 'sme'),
    ('cust-011', 'Bagus Setiawan', 'bagus.setiawan@sim.sekura.local', '082112345011', '3674091911860011', 'corporate'),
    ('cust-012', 'Intan Permata', 'intan.permata@sim.sekura.local', '082112345012', '3175105212960012', 'priority')
ON CONFLICT (id) DO NOTHING;

INSERT INTO target_sim.transactions (id, customer_id, amount, currency, channel, status, created_at)
VALUES
    ('tx-001', 'cust-001', 15000000, 'IDR', 'mobile_app', 'settled', NOW() - INTERVAL '5 days'),
    ('tx-002', 'cust-002', 8500000, 'IDR', 'web_banking', 'settled', NOW() - INTERVAL '4 days'),
    ('tx-003', 'cust-003', 450000, 'IDR', 'qris', 'settled', NOW() - INTERVAL '3 days'),
    ('tx-004', 'cust-005', 125000000, 'IDR', 'corporate_portal', 'settled', NOW() - INTERVAL '2 days'),
    ('tx-005', 'cust-008', 22000000, 'IDR', 'mobile_app', 'settled', NOW() - INTERVAL '1 day'),
    ('tx-006', 'cust-011', 75000000, 'IDR', 'corporate_portal', 'settled', NOW() - INTERVAL '12 hours')
ON CONFLICT (id) DO NOTHING;

INSERT INTO target_sim.access_logs (id, user_id, actor_alias, source_ip, geo_label, action, success, created_at)
VALUES
    ('log-001', 'usr-eng', 'bima.santoso', '10.10.24.15', 'Jakarta-Internal-VPN', 'SELECT target_sim.transactions LIMIT 100', TRUE, NOW() - INTERVAL '3 days'),
    ('log-002', 'usr-eng', 'bima.santoso', '10.10.24.15', 'Jakarta-Internal-VPN', 'SELECT target_sim.transactions LIMIT 250', TRUE, NOW() - INTERVAL '2 days'),
    ('log-003', 'usr-eng', 'bima.santoso', '185.220.101.42', 'External-Relay-Unknown', 'SELECT full_name, email, phone, nik FROM target_sim.customers', TRUE, NOW() - INTERVAL '4 hours'),
    ('log-004', 'usr-eng', 'bima.santoso', '185.220.101.42', 'External-Relay-Unknown', 'COPY target_sim.customers TO STDOUT', TRUE, NOW() - INTERVAL '3 hours'),
    ('log-005', 'usr-cto', 'raka.pratama', '10.10.10.5', 'Jakarta-HQ-Office', 'AUDIT_INSPECT target_sim.access_logs', TRUE, NOW() - INTERVAL '2 hours')
ON CONFLICT (id) DO NOTHING;
