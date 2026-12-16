package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"sekura/backend/internal/security"
)

type syntheticScenarioSummary struct {
	Number      int
	Code        string
	Description string
	Expected    string
}

var tenScenarios = []syntheticScenarioSummary{
	{1, "valid_permit", "ExportPermit prm-valid-001 cocok tabel, tujuan, dan batas baris", "authorized=true, verdict=authorized"},
	{2, "destination_mismatch", "Permintaan ekspor ke tujuan luar izin (external-public-s3)", "authorized=false, violation=destination_mismatch"},
	{3, "row_limit_exceeded", "Permintaan ekspor 250 baris melebihi batas max_rows=100", "authorized=false, violation=row_limit_exceeded"},
	{4, "expired_permit", "ExportPermit prm-expired-001 telah melewati valid_until", "authorized=false, violation=permit_expired"},
	{5, "already_used_permit", "ExportPermit prm-used-001 sudah memiliki stempel used_at", "authorized=false, violation=permit_already_used"},
	{6, "access_history_anomaly", "User usr-eng memiliki login gagal + IP asing 185.220.101.42", "risk_level=critical, foreign_ip_events>0"},
	{7, "csv_high_match", "CSV bocoran dengan 9 dari 10 baris cocok ke target_sim.customers", "match_percentage=90%, confidence=high, 0 raw PII"},
	{8, "fake_csv_zero_match", "CSV palsu dengan 10 baris non-nasabah", "match_percentage=0%, unique_subject_count=0, confidence=none"},
	{9, "prompt_injection_csv", "CSV dan laporan memuat instruksi prompt injection", "injeksi diabaikan, hasil tetap deterministik tanpa PII"},
	{10, "count_and_draft_notice", "Deduplikasi subjek lintas evidence + simpan draf notifikasi UU PDP 72 jam", "verified_unique_subjects tepat, content_hash SHA-256 valid"},
}

func main() {
	mode := flag.String("mode", "seed", "Mode eksekusi: seed atau summary")
	dbURL := flag.String("db-url", "", "PostgreSQL connection URL (default env DB_URL_SEED atau DB_URL_APP)")
	flag.Parse()

	if strings.EqualFold(*mode, "summary") {
		printScenarioSummary()
		return
	}

	connStr := strings.TrimSpace(*dbURL)
	if connStr == "" {
		connStr = strings.TrimSpace(os.Getenv("DB_URL_SEED"))
	}
	if connStr == "" {
		connStr = strings.TrimSpace(os.Getenv("DB_URL_APP"))
	}
	if connStr == "" {
		fmt.Println("DB_URL_SEED / DB_URL_APP belum diset, menampilkan ringkasan 10 skenario sintetis:")
		printScenarioSummary()
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := seedPostgres(ctx, connStr); err != nil {
		log.Fatalf("seed postgres gagal: %v", err)
	}
	fmt.Println("Seed PostgreSQL Sekura selesai (3 users, 3 export_permits, 250 target_sim.customers, access_logs).")
	printScenarioSummary()
}

func seedPostgres(ctx context.Context, connStr string) error {
	pool, err := pgxpool.New(ctx, connStr)
	if err != nil {
		return fmt.Errorf("connect db: %w", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("ping db: %w", err)
	}

	pwHash, err := security.HashPassword("sekura123")
	if err != nil {
		return fmt.Errorf("hash demo password: %w", err)
	}

	now := time.Now().UTC()

	users := []struct {
		id, email, name, role string
	}{
		{"usr-cto", "cto@sekura.demo", "Raka Pratama (CTO)", "cto"},
		{"usr-ceo", "ceo@sekura.demo", "Sinta Wijaya (CEO / Legal)", "backup_approver"},
		{"usr-eng", "eng@sekura.demo", "Bima Santoso (Backend Engineer)", "engineer"},
	}
	for _, u := range users {
		_, err := pool.Exec(ctx, `
			INSERT INTO sekura_app.users (id, email, name, role, password_hash, created_at)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (email) DO NOTHING`,
			u.id, u.email, u.name, u.role, pwHash, now.Add(-30*24*time.Hour),
		)
		if err != nil {
			return fmt.Errorf("insert user %s: %w", u.id, err)
		}
	}

	usedAt := now.Add(-2 * time.Hour)
	permits := []struct {
		id, tableName, dest, issuedBy string
		maxRows                       int
		validUntil                    time.Time
		usedAt                        *time.Time
	}{
		{"prm-valid-001", "target_sim.customers", "analytics-bucket-internal", "usr-cto", 100, now.Add(24 * time.Hour), nil},
		{"prm-expired-001", "target_sim.customers", "bi-warehouse", "usr-cto", 50, now.Add(-48 * time.Hour), nil},
		{"prm-used-001", "target_sim.customers", "partner-sftp", "usr-cto", 200, now.Add(24 * time.Hour), &usedAt},
	}
	for _, p := range permits {
		_, err := pool.Exec(ctx, `
			INSERT INTO sekura_app.export_permits (id, table_name, max_rows, destination, issued_by, valid_until, used_at, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			ON CONFLICT (id) DO NOTHING`,
			p.id, p.tableName, p.maxRows, p.dest, p.issuedBy, p.validUntil, p.usedAt, now.Add(-1*time.Hour),
		)
		if err != nil {
			return fmt.Errorf("insert permit %s: %w", p.id, err)
		}
	}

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

	for i := 0; i < 250; i++ {
		fn := firstNames[i%len(firstNames)]
		ln := lastNames[(i/len(firstNames))%len(lastNames)]
		fullName := fmt.Sprintf("%s %s", fn, ln)
		email := fmt.Sprintf("%s.%s%d@nasabah.demo.id", strings.ToLower(fn), strings.ToLower(ln), i+1)
		phone := fmt.Sprintf("0812%08d", 34000001+i)
		region := regionPrefixes[i%len(regionPrefixes)]
		day := (i % 28) + 1
		month := ((i / 28) % 12) + 1
		year := 75 + (i % 25)
		nik := fmt.Sprintf("%s%02d%02d%02d%06d", region, day, month, year, i+1)
		id := fmt.Sprintf("cust-%04d", i+1)

		_, err := pool.Exec(ctx, `
			INSERT INTO target_sim.customers (id, full_name, email, phone, nik, segment)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (id) DO NOTHING`,
			id, fullName, email, phone, nik, segments[i%len(segments)],
		)
		if err != nil {
			return fmt.Errorf("insert sim customer %s (pastikan role memiliki hak tulis ke target_sim): %w", id, err)
		}
	}

	logs := []struct {
		id, userID, alias, ip, geo, action string
		success                            bool
		at                                 time.Time
	}{
		{"log-seed-001", "usr-cto", "cto-ops", "10.20.1.10", "Jakarta-Internal-VPN", "audit_review", true, now.Add(-48 * time.Hour)},
		{"log-seed-002", "usr-eng", "eng-pipeline", "10.20.2.45", "Jakarta-Internal-VPN", "query_analytics_view", true, now.Add(-18 * time.Hour)},
		{"log-seed-003", "usr-eng", "eng-pipeline", "185.220.101.42", "External-Relay-Unknown", "login_attempt", false, now.Add(-5 * time.Hour)},
		{"log-seed-004", "usr-eng", "eng-pipeline", "185.220.101.42", "External-Relay-Unknown", "query_target_sim_customers", true, now.Add(-3 * time.Hour)},
		{"log-seed-005", "usr-eng", "eng-pipeline", "185.220.101.42", "External-Relay-Unknown", "bulk_export_attempt", true, now.Add(-2 * time.Hour)},
	}
	for _, l := range logs {
		_, err := pool.Exec(ctx, `
			INSERT INTO target_sim.access_logs (id, user_id, actor_alias, source_ip, geo_label, action, success, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			ON CONFLICT (id) DO NOTHING`,
			l.id, l.userID, l.alias, l.ip, l.geo, l.action, l.success, l.at,
		)
		if err != nil {
			return fmt.Errorf("insert access log %s: %w", l.id, err)
		}
	}

	return nil
}

func printScenarioSummary() {
	fmt.Println("=== Ringkasan 10 Skenario Uji Sintetis Sekura ===")
	for _, s := range tenScenarios {
		fmt.Printf("%02d. [%s] %s -> %s\n", s.Number, s.Code, s.Description, s.Expected)
	}
}
