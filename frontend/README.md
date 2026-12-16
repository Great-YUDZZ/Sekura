# Sekura Web

Jalankan dua terminal dari direktori repositori. Perintah berikut memakai data sintetis dalam memori dan agen deterministik. Data hilang ketika server berhenti.

```sh
cd backend
STORAGE_MODE=memory GEMINI_API_KEY='' go run ./cmd/server
```

```sh
cd frontend
npm ci
npm run dev
```

Buka [Sekura](http://localhost:5173). Vite meneruskan permintaan `/api` ke port 8080. Untuk hosting statis, arahkan URL halaman ke `index.html` dan teruskan `/api` ke Go dengan dukungan streaming SSE tanpa buffering.

## Alur demo juri

1. Pilih **Coba Demo 1-Klik** untuk masuk sebagai CTO. Buka **Laporan Baru**, muat sampel bocor sintetis, lalu kirim.
2. Pilih **Mulai Investigasi**. Buka hasil tool untuk membandingkan jumlah subjek unik dan baris sampel. Kolom email menggabungkan dua set data uji, sehingga hanya sebagian baris cocok pada masing-masing backend.
3. Isi alasan HITL 1 lalu pilih **Uji penolakan server (HTTP 403)**. Server menolak karena pelapor tercatat sebagai pihak terlibat. ID aktor opsional masuk ke kronologi dan tidak mengubah keputusan server.
4. Beralih ke CEO / Legal. Tetapkan insiden, periksa tenggat, lalu pilih **Susun Draf**. Periksa isi dan revisi tiga unsur pemberitahuan sebelum menyetujui versi terbaru. Perubahan setelah persetujuan tidak didukung oleh transisi status server.
5. Pilih **Kirim ke Inbox Simulasi** secara terpisah. Buka surat, unduh PDF, lalu verifikasi rantai di **Audit Log & Inbox**. API inbox hanya memuat surat yang berhasil dikirim.
6. Di **Gerbang Ekspor**, uji tujuan asing dan batas baris sebelum memakai izin untuk backup valid. Uji replay sesudahnya. Jika izin habis, terbitkan izin sebagai CTO atau CEO / Legal.

Gunakan data sintetis. Kronologi, nama file dan judul kolom dapat masuk ke konteks model. Kebijakan Zero-PII pada dashboard merujuk pada penyaringan output tool. API tidak menyediakan telemetri PII. Jumlah subjek di dashboard menjumlahkan hitungan terbaru per kasus yang sudah dihitung. Subjek yang sama bisa muncul dalam beberapa kasus.

## Validasi

Tes menggunakan dukungan TypeScript bawaan Node.js 22.18+.

```sh
npm test
npm run typecheck
npm run build
```
