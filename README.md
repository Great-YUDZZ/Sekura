# Sekura - Agen Respons Insiden Data UU PDP 3x24 Jam

Sekura adalah aplikasi web respons insiden pelindungan data pribadi untuk startup kecil (Tech League 2026 - GDGoC IPB). Sekura membantu menahan ekspor data yang tidak sesuai izin, menyelidiki dugaan kebocoran dengan agen AI berbatas tool deterministik, dan menyiapkan pemberitahuan resmi 3x24 jam sesuai UU 27/2022 Pasal 46 serta PP 33/2026 Pasal 114.

Prinsip inti: **LLM untuk yang ambigu, kode untuk yang harus benar, manusia untuk yang harus dipertanggungjawabkan.**

## Arsitektur Singkat

```text
/var/www/GDG-app-WEB/
├── db/          # Migrasi SQL PostgreSQL (2 schema & 2 role terisolasi + trigger append-only)
├── backend/     # Go 1.24 + Chi + pgx/v5 + google.golang.org/genai + go-pdf/fpdf
├── frontend/    # React 19 + Vite + TypeScript + Tailwind CSS v4
└── scripts/     # Script setup database PostgreSQL
```

### Jaminan Keamanan & Kepatuhan

1. **Zero-PII Masking Layer (`backend/internal/security/masking.go`)**: Output dari 5 tool agen melewati allowlist struct dan PII canary scanner (NIK 16 digit, email, nomor HP, nama sintetis) sebelum dikirim ke Gemini API.
2. **Isolasi Database Dual-Pool**: Schema `sekura_app` (RW) terpisah dari `target_sim` (role `sekura_sim_ro` khusus `SELECT`).
3. **Audit Log Append-Only + Hash Chain**: Tabel `sekura_app.audit_events` dilindungi trigger PostgreSQL `BEFORE UPDATE OR DELETE` dan dirantai dengan SHA-256 (`prev_hash` -> `event_hash`).
4. **Two-Point Human-in-the-Loop (HITL) & Separation of Duties**: Keputusan insiden (HITL 1) dan persetujuan surat (HITL 2) ditegakkan oleh kode server. Akun yang terlibat dalam insiden ditolak (`403 Forbidden`) dan dialihkan ke Approver Cadangan (CEO/Legal).
5. **Dispatcher di Luar Agen**: Pengiriman surat bukan tool agen dan memverifikasi ulang kecocokan `content_hash` SHA-256 sebelum mengirim ke inbox simulasi.

## Menjalankan Secara Lokal

### 1. Siapkan Database PostgreSQL

Via Docker Compose:

```bash
docker compose up -d
```

Atau langsung ke PostgreSQL lokal:

```bash
chmod +x scripts/setup_db.sh
./scripts/setup_db.sh
```

### 2. Jalankan Backend Go

```bash
cd backend
cp .env.example .env
# Isi GEMINI_API_KEY di .env (jika kosong, backend otomatis memakai MockProvider deterministik)
# Jika ingin mencoba cepat tanpa PostgreSQL, set STORAGE_MODE=memory di .env

export PATH="/usr/local/go/bin:$PATH"
go run ./cmd/server
```

### 3. Jalankan Frontend Web

```bash
cd frontend
npm install
npm run dev
```

Buka `http://localhost:5173`. Pada halaman login tersedia 3 tombol 1-klik demo juri:
- `cto@sekura.demo` (CTO)
- `ceo@sekura.demo` (CEO / Legal - Approver Cadangan)
- `eng@sekura.demo` (Backend Engineer)
(Password untuk semua akun demo: `sekura123`)

## Pengujian Otomatis

```bash
export PATH="/usr/local/go/bin:$PATH"
cd backend
go test -v -count=1 ./...
go build ./cmd/server && go build ./cmd/seed
```

```bash
cd frontend
npm run build
```
