import { useCallback, useEffect, useMemo, useState } from "react";
import {
  FileWarning,
  RefreshCw,
  Search,
  ShieldAlert,
  ShieldCheck,
} from "lucide-react";
import { ApiError, api } from "../lib/api";
import type { Case, CaseState } from "../types/sekura";
import { LoadingSkeleton } from "../components/boundary/LoadingSkeleton";
import { EmptyState } from "../components/boundary/EmptyState";
import { ErrorBanner } from "../components/boundary/ErrorBoundary";
import { CaseTable } from "../components/cases/CaseTable";
import type { AppNavRoute } from "../components/layout/AppShell";

interface CasesDashboardPageProps {
  onSelectCase: (caseId: string) => void;
  onNavigate: (route: AppNavRoute) => void;
}

export function CasesDashboardPage({
  onSelectCase,
  onNavigate,
}: CasesDashboardPageProps) {
  const [cases, setCases] = useState<Case[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [searchQuery, setSearchQuery] = useState("");
  const [stateFilter, setStateFilter] = useState<string>("all");

  const loadCases = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const res = await api.listCases();
      setCases(res.cases ?? []);
    } catch (err) {
      setError(
        err instanceof ApiError
          ? err.message
          : "Gagal memuat daftar kasus dari server.",
      );
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void loadCases();
  }, [loadCases]);

  const metrics = useMemo(() => {
    const waitingHitl = cases.filter(
      (c) =>
        c.state === "menunggu_keputusan" || c.state === "menunggu_approval",
    ).length;
    const active72h = cases.filter(
      (c) =>
        Boolean(c.deadline_at) &&
        c.state !== "terkirim" &&
        c.state !== "sah" &&
        c.state !== "nyaris_bocor",
    ).length;
    const sent = cases.filter((c) => c.state === "terkirim").length;
    return {
      total: cases.length,
      waitingHitl,
      active72h,
      sent,
    };
  }, [cases]);

  const filteredCases = useMemo(() => {
    const q = searchQuery.trim().toLowerCase();
    return cases.filter((item) => {
      const matchesState =
        stateFilter === "all" || item.state === (stateFilter as CaseState);
      const matchesQuery =
        !q ||
        item.title.toLowerCase().includes(q) ||
        item.summary.toLowerCase().includes(q) ||
        item.id.toLowerCase().includes(q);
      return matchesState && matchesQuery;
    });
  }, [cases, searchQuery, stateFilter]);

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div>
          <h1 className="text-xl font-bold text-[var(--sekura-ink)]">
            Pusat Kasus & Countdown 3x24 Jam
          </h1>
          <p className="text-sm text-[var(--sekura-ink-muted)] mt-1">
            Pantau dugaan insiden dari gerbang ekspor maupun laporan manual beserta tenggat Pasal 46 UU PDP.
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <button
            type="button"
            onClick={() => onNavigate("export-gate")}
            className="inline-flex items-center gap-1.5 px-3 py-2 text-xs font-semibold rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border-strong)] bg-[var(--sekura-surface)] text-[var(--sekura-ink-secondary)] hover:bg-[var(--sekura-surface-muted)] transition-colors cursor-pointer"
          >
            <ShieldCheck className="w-4 h-4" />
            Uji Gerbang Ekspor
          </button>
          <button
            type="button"
            onClick={() => onNavigate("report-intake")}
            className="inline-flex items-center gap-1.5 px-3 py-2 text-xs font-semibold rounded-[var(--sekura-radius-sm)] bg-[var(--sekura-accent)] text-[var(--sekura-ink-inverse)] hover:bg-[var(--sekura-accent-hover)] transition-colors cursor-pointer"
          >
            <FileWarning className="w-4 h-4" />
            Buat Laporan Manual
          </button>
        </div>
      </div>

      <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
        <div className="sekura-card p-4">
          <p className="text-xs font-medium text-[var(--sekura-ink-muted)]">
            Total Kasus
          </p>
          <p className="mt-1 text-2xl font-bold text-[var(--sekura-ink)]">
            {metrics.total}
          </p>
        </div>
        <div className="sekura-card p-4">
          <p className="text-xs font-medium text-[var(--sekura-ink-muted)]">
            Menunggu Keputusan HITL
          </p>
          <p className="mt-1 text-2xl font-bold text-[var(--sekura-status-warning-fg)]">
            {metrics.waitingHitl}
          </p>
        </div>
        <div className="sekura-card p-4">
          <p className="text-xs font-medium text-[var(--sekura-ink-muted)]">
            Countdown 72 Jam Aktif
          </p>
          <p className="mt-1 text-2xl font-bold text-[var(--sekura-status-danger-fg)]">
            {metrics.active72h}
          </p>
        </div>
        <div className="sekura-card p-4">
          <p className="text-xs font-medium text-[var(--sekura-ink-muted)]">
            Pemberitahuan Terkirim
          </p>
          <p className="mt-1 text-2xl font-bold text-[var(--sekura-status-success-fg)]">
            {metrics.sent}
          </p>
        </div>
      </div>

      <div className="sekura-card p-4 flex flex-wrap items-center gap-3">
        <div className="relative flex-1 min-w-[220px]">
          <Search className="w-4 h-4 text-[var(--sekura-ink-muted)] absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
          <input
            type="search"
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            placeholder="Cari judul kasus, ringkasan, atau ID..."
            className="w-full pl-9 pr-3 py-2 text-sm rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border-strong)] bg-[var(--sekura-surface)] text-[var(--sekura-ink)] sekura-focus-ring"
          />
        </div>

        <select
          aria-label="Filter status kasus"
          value={stateFilter}
          onChange={(e) => setStateFilter(e.target.value)}
          className="px-3 py-2 text-sm rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border-strong)] bg-[var(--sekura-surface)] text-[var(--sekura-ink)] sekura-focus-ring cursor-pointer"
        >
          <option value="all">Semua Status</option>
          <option value="dugaan">Dugaan</option>
          <option value="investigasi">Investigasi Agen</option>
          <option value="menunggu_keputusan">Menunggu HITL 1</option>
          <option value="insiden">Insiden 3x24 Jam</option>
          <option value="draf_disusun">Draf Disusun</option>
          <option value="menunggu_approval">Menunggu HITL 2</option>
          <option value="disetujui">Disetujui</option>
          <option value="terkirim">Terkirim</option>
          <option value="nyaris_bocor">Nyaris Bocor</option>
          <option value="sah">Sah</option>
        </select>

        <button
          type="button"
          onClick={() => {
            void loadCases();
          }}
          className="inline-flex items-center gap-1.5 px-3 py-2 text-sm font-medium rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border-strong)] bg-[var(--sekura-surface)] text-[var(--sekura-ink-secondary)] hover:bg-[var(--sekura-surface-muted)] cursor-pointer"
        >
          <RefreshCw className="w-4 h-4" />
          Muat Ulang
        </button>
      </div>

      {error ? (
        <ErrorBanner
          title="Gagal Memuat Kasus"
          message={error}
          onRetry={() => {
            void loadCases();
          }}
        />
      ) : null}

      {loading ? (
        <LoadingSkeleton variant="table" rows={5} />
      ) : filteredCases.length === 0 ? (
        <EmptyState
          icon={<ShieldAlert className="w-5 h-5" />}
          title="Belum ada kasus yang sesuai"
          description={
            cases.length === 0
              ? "Simulasikan ekspor anomali di Gerbang Ekspor atau kirim Laporan Manual untuk memicu kasus baru."
              : "Coba ubah kata kunci pencarian atau pilih filter status lainnya."
          }
          action={
            cases.length === 0 ? (
              <div className="flex flex-wrap justify-center gap-2">
                <button
                  type="button"
                  onClick={() => onNavigate("export-gate")}
                  className="px-3.5 py-2 text-xs font-semibold rounded-[var(--sekura-radius-sm)] bg-[var(--sekura-accent)] text-[var(--sekura-ink-inverse)] cursor-pointer"
                >
                  Buka Gerbang Ekspor
                </button>
                <button
                  type="button"
                  onClick={() => onNavigate("report-intake")}
                  className="px-3.5 py-2 text-xs font-semibold rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border-strong)] bg-[var(--sekura-surface)] text-[var(--sekura-ink)] cursor-pointer"
                >
                  Kirim Laporan Manual
                </button>
              </div>
            ) : undefined
          }
        />
      ) : (
        <CaseTable cases={filteredCases} onSelectCase={onSelectCase} />
      )}
    </div>
  );
}
