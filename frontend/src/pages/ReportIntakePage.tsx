import { useState, type ChangeEvent, type FormEvent } from "react";
import { FileText, Lock, Send, Upload, X } from "lucide-react";
import { ApiError, api } from "../lib/api";
import { useToast } from "../components/boundary/ToastProvider";
import { ErrorBanner } from "../components/boundary/ErrorBoundary";

interface ReportIntakePageProps {
  onCaseCreated: (caseId: string) => void;
}

function getLocalDatetimeDefault(): string {
  const now = new Date();
  const offsetMs = now.getTimezoneOffset() * 60 * 1000;
  return new Date(now.getTime() - offsetMs).toISOString().slice(0, 16);
}

export function ReportIntakePage({ onCaseCreated }: ReportIntakePageProps) {
  const { pushToast } = useToast();
  const [sourceType, setSourceType] = useState("forum");
  const [discoveredAt, setDiscoveredAt] = useState(getLocalDatetimeDefault);
  const [description, setDescription] = useState("");
  const [involvedUserId, setInvolvedUserId] = useState("");
  const [file, setFile] = useState<File | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleFileChange = (e: ChangeEvent<HTMLInputElement>) => {
    const selected = e.target.files?.[0] ?? null;
    setFile(selected);
  };

  const applySampleIncident = () => {
    setSourceType("forum");
    setDiscoveredAt(getLocalDatetimeDefault());
    setDescription(
      "Ditemukan unggahan file CSV berisi daftar email, nomor telepon, dan NIK pelanggan yang diduga berasal dari basis data produksi di forum publik.",
    );
  };

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setError(null);
    setSubmitting(true);
    try {
      const isoDate = new Date(discoveredAt).toISOString();
      const res = await api.submitReport({
        source_type: sourceType,
        discovered_at: isoDate,
        description: description.trim(),
        involved_user_id: involvedUserId.trim() || undefined,
        file,
      });

      pushToast({
        tone: "success",
        title: res.merged
          ? "Laporan Digabung ke Kasus Serupa"
          : "Laporan Manual Diterima",
        description: `Kasus ${res.case.id.slice(0, 8)} siap diinvestigasi.`,
      });
      onCaseCreated(res.case.id);
    } catch (err) {
      setError(
        err instanceof ApiError
          ? err.message
          : "Gagal mengirim laporan dugaan kebocoran.",
      );
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div className="max-w-3xl space-y-6">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h1 className="text-xl font-bold text-[var(--sekura-ink)]">
            Pintu Laporan Manual Dugaan Kebocoran
          </h1>
          <p className="text-sm text-[var(--sekura-ink-muted)] mt-1">
            Laporkan temuan dari forum, media sosial, pelanggan, vendor, atau repositori publik. Laporan serupa digabung otomatis.
          </p>
        </div>

        <button
          type="button"
          onClick={applySampleIncident}
          className="px-3 py-1.5 text-xs font-semibold rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border-strong)] bg-[var(--sekura-surface)] text-[var(--sekura-ink-secondary)] hover:bg-[var(--sekura-surface-muted)] cursor-pointer"
        >
          Isi Contoh Deskripsi
        </button>
      </div>

      {error ? (
        <ErrorBanner title="Pengiriman Laporan Gagal" message={error} />
      ) : null}

      <form
        onSubmit={(e) => void handleSubmit(e)}
        className="sekura-card p-6 space-y-5"
      >
        <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <label
              htmlFor="report-source"
              className="block text-xs font-semibold text-[var(--sekura-ink-secondary)] mb-1"
            >
              Sumber Temuan
            </label>
            <select
              id="report-source"
              value={sourceType}
              onChange={(e) => setSourceType(e.target.value)}
              className="w-full rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border-strong)] bg-[var(--sekura-surface)] px-3 py-2 text-sm text-[var(--sekura-ink)] sekura-focus-ring cursor-pointer"
            >
              <option value="forum">Forum / Situs Gelap</option>
              <option value="sosmed">Media Sosial / Chat</option>
              <option value="pelanggan">Keluhan Pelanggan</option>
              <option value="repo_publik">Repositori Publik (GitHub/Pastebin)</option>
              <option value="vendor">Pihak Ketiga / Vendor</option>
              <option value="pemeras">Kontak Pemerasan</option>
              <option value="lainnya">Sumber Lainnya</option>
            </select>
          </div>

          <div>
            <label
              htmlFor="report-discovered"
              className="block text-xs font-semibold text-[var(--sekura-ink-secondary)] mb-1"
            >
              Waktu Pertama Diketahui
            </label>
            <input
              id="report-discovered"
              type="datetime-local"
              required
              value={discoveredAt}
              onChange={(e) => setDiscoveredAt(e.target.value)}
              className="w-full rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border-strong)] bg-[var(--sekura-surface)] px-3 py-2 text-sm text-[var(--sekura-ink)] sekura-focus-ring"
            />
          </div>
        </div>

        <div>
          <label
            htmlFor="report-desc"
            className="block text-xs font-semibold text-[var(--sekura-ink-secondary)] mb-1"
          >
            Kronologi & Deskripsi Dugaan Kebocoran
          </label>
          <textarea
            id="report-desc"
            rows={4}
            required
            value={description}
            onChange={(e) => setDescription(e.target.value)}
            placeholder="Jelaskan di mana data ditemukan, perkiraan cakupan, dan indikasi awal..."
            className="w-full rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border-strong)] bg-[var(--sekura-surface)] px-3 py-2 text-sm text-[var(--sekura-ink)] sekura-focus-ring"
          />
        </div>

        <div>
          <label
            htmlFor="report-involved"
            className="block text-xs font-semibold text-[var(--sekura-ink-secondary)] mb-1"
          >
            ID Akun Terkait (Opsional, untuk simulasi Separation of Duties)
          </label>
          <input
            id="report-involved"
            type="text"
            value={involvedUserId}
            onChange={(e) => setInvolvedUserId(e.target.value)}
            placeholder="Kosongkan jika belum diketahui"
            className="w-full rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border-strong)] bg-[var(--sekura-surface)] px-3 py-2 text-sm font-mono text-[var(--sekura-ink)] sekura-focus-ring"
          />
        </div>

        <div className="space-y-2">
          <label
            htmlFor="report-file"
            className="block text-xs font-semibold text-[var(--sekura-ink-secondary)]"
          >
            Lampiran Sampel File Bocor (CSV / TXT, Opsional)
          </label>

          <label
            htmlFor="report-file"
            className="flex flex-col items-center justify-center rounded-[var(--sekura-radius-md)] border border-dashed border-[var(--sekura-border-strong)] bg-[var(--sekura-surface-muted)] px-4 py-6 text-center hover:bg-[var(--sekura-accent-soft)] transition-colors cursor-pointer"
          >
            <Upload className="w-6 h-6 text-[var(--sekura-accent)] mb-2" />
            <p className="text-sm font-medium text-[var(--sekura-ink)]">
              Pilih file CSV atau TXT untuk pencocokan deterministik
            </p>
            <p className="text-xs text-[var(--sekura-ink-muted)] mt-1">
              Isi PII mentah di file tidak pernah dikirim ke LLM; hanya dicocokkan di backend read-only.
            </p>
            <input
              id="report-file"
              type="file"
              accept=".csv,.txt,text/csv,text/plain"
              onChange={handleFileChange}
              className="sr-only"
            />
          </label>

          {file ? (
            <div className="flex items-center justify-between gap-3 rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border)] bg-[var(--sekura-surface)] px-3 py-2 text-xs">
              <div className="flex items-center gap-2 min-w-0">
                <FileText className="w-4 h-4 text-[var(--sekura-accent)] shrink-0" />
                <span className="font-mono truncate text-[var(--sekura-ink)]">
                  {file.name}
                </span>
                <span className="text-[var(--sekura-ink-muted)] shrink-0">
                  ({Math.max(1, Math.round(file.size / 1024))} KB)
                </span>
              </div>
              <button
                type="button"
                onClick={() => setFile(null)}
                aria-label="Hapus lampiran"
                className="text-[var(--sekura-ink-muted)] hover:text-[var(--sekura-ink)] cursor-pointer"
              >
                <X className="w-4 h-4" />
              </button>
            </div>
          ) : null}
        </div>

        <div className="rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-status-success-border)] bg-[var(--sekura-status-success-bg)] p-3 flex items-start gap-2.5 text-xs text-[var(--sekura-status-success-fg)]">
          <Lock className="w-4 h-4 shrink-0 mt-0.5" />
          <p>
            Laporan baru otomatis berstatus <strong>dugaan</strong>. Sistem tidak akan pernah mengirim surat pemberitahuan tanpa bukti pencocokan dan dua gerbang persetujuan manusia.
          </p>
        </div>

        <button
          type="submit"
          disabled={submitting || !description.trim()}
          className="w-full inline-flex items-center justify-center gap-2 px-4 py-2.5 text-sm font-semibold rounded-[var(--sekura-radius-sm)] bg-[var(--sekura-accent)] text-[var(--sekura-ink-inverse)] hover:bg-[var(--sekura-accent-hover)] disabled:opacity-60 transition-colors cursor-pointer"
        >
          <Send className="w-4 h-4" />
          {submitting ? "Mengirim Laporan..." : "Kirim Laporan Dugaan"}
        </button>
      </form>
    </div>
  );
}
