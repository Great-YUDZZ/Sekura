# Panduan Agent (AGENT.md) - Proyek Sekura

Dokumen ini adalah acuan wajib untuk setiap AI agent atau developer yang bekerja di repositori **Sekura** (`/var/www/GDG-app-WEB`) agar tetap sinkron dengan arsitektur, kontrak kode, dan alur kerja tim.

## 1. Gambaran Singkat Proyek

Sekura adalah aplikasi web respons insiden pelindungan data pribadi (UU 27/2022 Pasal 46 & PP 33/2026 Pasal 114 - tenggat 3x24 jam).

Prinsip utama: **LLM untuk yang ambigu, kode untuk yang harus benar, manusia untuk yang harus dipertanggungjawabkan.**

## 2. Peta Struktur Direktori

```text
/var/www/GDG-app-WEB/
├── db/                  # Migrasi SQL PostgreSQL (001 s.d. 004)
├── scripts/             # setup_db.sh untuk inisialisasi database
├── backend/             # Backend Go 1.24 (Chi, pgx/v5, Gemini SDK, go-pdf/fpdf)
│   ├── cmd/server/      # Entrypoint HTTP API + SSE
│   ├── cmd/seed/        # Seeder data sintetis & 10 skenario uji
│   └── internal/
│       ├── config/      # Env loader (PORT, STORAGE_MODE, DB_URL_APP, DB_URL_SIM_RO, GEMINI_API_KEY)
│       ├── domain/      # Models & Case State Machine (validasi transisi ketat)
│       ├── security/    # bcrypt + JWT HttpOnly cookie, SHA-256 hash chain, Allowlist Masking Layer
│       ├── repository/  # Dual-pool PostgreSQL (sekura_app RW + target_sim RO) & memory_store
│       ├── tools/       # HANYA 5 tool agen deterministik (semua lewat MaskAndValidateJSON)
│       ├── agent/       # Custom Agent Loop + GeminiProvider + MockProvider + SSEHub
│       ├── service/     # Gate, Break-Glass, Report Dedup, HITL 1 & 2, Dispatcher, PDF
│       └── httpapi/     # Router Chi & handler REST + SSE
└── frontend/            # React 19 + Vite + TypeScript + Tailwind CSS v4
    └── src/
        ├── styles/      # tokens.css (semantic CSS variables) & index.css
        ├── types/       # sekura.ts (kontrak JSON sinkron dengan Go)
        ├── lib/         # api.ts (credentials: "include") & sse.ts
        ├── components/  # boundary (4 states), layout, cases, agent, hitl, draft
        └── pages/       # Login, CasesDashboard, ExportGate, ReportIntake, CaseDetail, AuditAndInbox
```

## 3. Batasan Arsitektur yang Tidak Boleh Dilanggar

1. **Zero PII ke LLM**: Seluruh output tool menuju LLM wajib lewat `security.MaskAndValidateJSON`. Jangan pernah mengirim isi mentah file CSV bocor, NIK 16 digit, email, nomor HP, atau nama asli pelanggan ke prompt LLM.
2. **Jangan Tambah Tool Berbahaya ke Agen**: `internal/tools/registry.go` hanya boleh memiliki 5 tool (`check_authorization`, `get_access_history`, `match_leaked_data`, `count_affected_subjects`, `save_draft_notice`). Pengiriman surat (`dispatcher.go`) dan perubahan state keputusan manusia (`hitl_service.go`) HARUS tetap berada di luar jangkauan agen.
3. **Separation of Duties (SoD)**: Aktor yang akunnya terlibat di kasus (`case.InvolvedUserID`) tidak boleh memutus HITL 1 atau menyetujui HITL 2 (server wajib mengembalikan `403 Forbidden`, dialihkan ke `backup_approver`).
4. **Hash Integrity**: Perubahan isi draf surat wajib membuat versi baru, menghitung ulang SHA-256 `content_hash`, dan mengembalikan status ke `draf_disusun`. Tabel `audit_events` bersifat append-only dengan hash chain (`prev_hash` -> `event_hash`).
5. **Isolasi Database**: `target_sim` hanya boleh diakses oleh role read-only (`sekura_sim_ro` / `SELECT` only).
6. **Desain Frontend Modular**: Gunakan semantic CSS variables di `frontend/src/styles/tokens.css` agar tampilan visual mudah diperbarui tanpa mengubah logika komponen.

## 4. Perintah Build & Pengujian

Selalu pastikan Go ada di `PATH` jika menjalankan dari terminal baru:

```bash
export PATH="/usr/local/go/bin:$PATH"
cd /var/www/GDG-app-WEB/backend
go test -count=1 ./...
go build ./cmd/server && go build ./cmd/seed
```

Untuk frontend:

```bash
cd /var/www/GDG-app-WEB/frontend
npm run build
```

Untuk menjalankan lokal tanpa PostgreSQL, gunakan `STORAGE_MODE=memory` di `backend/.env`. Jika `GEMINI_API_KEY` kosong, backend otomatis memakai `MockProvider` deterministik.

## 5. Aturan Commit Git

- Gunakan pesan commit dalam bahasa Indonesia yang jelas dan singkat menjelaskan perubahan.
- **Dilarang keras meng-upload atau meng-commit `.env` dan file sensitif lainnya** (credential, API key, private key, file dump data asli, atau token rahasia). Pastikan `.gitignore` selalu dipatuhi sebelum `git add` dan `git commit`.
