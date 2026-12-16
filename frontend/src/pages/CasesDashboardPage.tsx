import { verifiedSubjects } from "../lib/trace";
import { useEffect, useState } from "react";
import {
  Plus,
  RefreshCw,
  Search,
  ShieldCheck,
  FolderOpen,
  Users,
  UserRoundCheck,
} from "lucide-react";
import { api, ApiError } from "../lib/api";
import type { Case, CaseDetailResponse } from "../types/sekura";
import { CaseTable } from "../components/cases/CaseTable";
import { LoadingSkeleton } from "../components/boundary/LoadingSkeleton";
import { ErrorBanner } from "../components/boundary/ErrorBoundary";
import { EmptyState } from "../components/boundary/EmptyState";
import type { AppNavRoute } from "../components/layout/AppShell";

const closed = (c: Case) =>
  ["sah", "nyaris_bocor", "terkirim"].includes(c.state);
const waiting = (c: Case) =>
  ["menunggu_keputusan", "draf_disusun", "menunggu_approval"].includes(c.state);
const filters: Record<string, (c: Case) => boolean> = {
  Semua: () => true,
  "Perlu HITL": waiting,
  "Insiden 72 Jam": (c) => !!c.deadline_at && !closed(c),
  Selesai: closed,
};
function summarize(detail: CaseDetailResponse) {
  const count = verifiedSubjects(detail.traces ?? []);
  return {
    hashes: [...(detail.drafts ?? []), ...(detail.evidences ?? [])].map(
      (x) => x.content_hash,
    ),
    counts: count === undefined ? [] : [count],
  };
}
export function CasesDashboardPage({
  onSelectCase,
  onNavigate,
}: {
  onSelectCase: (id: string) => void;
  onNavigate: (route: AppNavRoute) => void;
}) {
  const [cases, setCases] = useState<Case[]>([]);
  const [summary, setSummary] = useState<
    Record<string, ReturnType<typeof summarize>>
  >({});
  const [loading, setLoading] = useState(true);
  const [indexing, setIndexing] = useState(true);
  const [partial, setPartial] = useState(false);
  const [error, setError] = useState("");
  const [query, search] = useState("");
  const [filter, select] = useState("Semua");
  const [order, sort] = useState("Terbaru");
  const [page, jump] = useState(0);
  const [revision, reload] = useState(0);
  useEffect(() => {
    let active = true;
    async function load() {
      setLoading(true);
      setError("");
      setPartial(false);
      setSummary({});
      setIndexing(true);
      try {
        const list = (await api.listCases()).cases ?? [];
        if (!active) return;
        setCases(list);
        setLoading(false);
        // The list omits hashes and subject counts. Bound concurrent reads and retain only the index.
        const index: typeof summary = {};
        const queue = list.values();
        await Promise.all(
          Array.from({ length: 4 }, async () => {
            for (const c of queue) {
              if (!active) return;
              try {
                index[c.id] = summarize(await api.getCaseDetail(c.id));
              } catch {
                if (active) setPartial(true);
              }
            }
          }),
        );
        if (active) setSummary(index);
      } catch (e) {
        if (active)
          setError(
            e instanceof ApiError ? e.message : "Gagal menghubungi server.",
          );
      } finally {
        if (active) {
          setLoading(false);
          setIndexing(false);
        }
      }
    }
    void load();
    return () => {
      active = false;
    };
  }, [revision]);
  const q = query.trim().toLowerCase();
  const rows = cases
    .filter(
      (c) =>
        filters[filter](c) &&
        [c.title, c.id, c.summary, ...(summary[c.id]?.hashes ?? [])].some((x) =>
          x.toLowerCase().includes(q),
        ),
    )
    .sort((a, b) =>
      order === "Tenggat terdekat"
        ? (Date.parse(a.deadline_at ?? "") || Infinity) -
          (Date.parse(b.deadline_at ?? "") || Infinity)
        : (Date.parse(b.updated_at) - Date.parse(a.updated_at)) *
          (order === "Terbaru" ? 1 : -1),
    );
  const counts = Object.values(summary).flatMap((x) => x.counts);
  const refresh = () => {
    jump(0);
    reload(revision + 1);
  };
  return (
    <div className="stack">
      <div className="heading">
        <div>
          <h1>Dashboard Kasus</h1>
          <p>
            Pantau investigasi, keputusan manusia, dan tenggat pemberitahuan.
          </p>
        </div>
        <button
          className="btn primary"
          onClick={() => onNavigate("report-intake")}
        >
          <Plus />
          Laporan Baru
        </button>
      </div>
      <section className="metrics sekura-card">
        <div>
          <FolderOpen />
          Kasus Aktif
          <strong>
            {loading || error ? "—" : cases.filter((c) => !closed(c)).length}
          </strong>
        </div>
        <div>
          <UserRoundCheck />
          Menunggu Keputusan HITL
          <strong>
            {loading || error ? "—" : cases.filter(waiting).length}
          </strong>
        </div>
        <div>
          <Users />
          Subjek Terdampak
          <strong>
            {indexing
              ? "…"
              : partial || !counts.length
                ? "—"
                : counts.reduce((a, b) => a + b, 0)}
          </strong>
          <small>
            {counts.length
              ? "Total per kasus terhitung, bisa tumpang tindih"
              : "Belum ada hasil pencocokan"}
          </small>
        </div>
        <div>
          <ShieldCheck />
          Status Masking<strong>0 PII ke LLM</strong>
          <small>Kebijakan output tool</small>
        </div>
      </section>
      <div className="heading">
        <div className="tabs">
          {Object.keys(filters).map((f) => (
            <button
              key={f}
              aria-pressed={filter === f}
              onClick={() => {
                select(f);
                jump(0);
              }}
            >
              {f}
            </button>
          ))}
        </div>
        <div className="actions">
          <label className="finder">
            <Search size={16} />
            <input
              value={query}
              type="search"
              aria-label="Cari ID kasus atau hash"
              placeholder="Cari ID kasus atau hash"
              onChange={(e) => {
                search(e.target.value);
                jump(0);
              }}
            />
          </label>
          <select
            className="btn"
            aria-label="Urutan"
            value={order}
            onChange={(e) => {
              sort(e.target.value);
              jump(0);
            }}
          >
            {["Terbaru", "Terlama", "Tenggat terdekat"].map((s) => (
              <option key={s}>{s}</option>
            ))}
          </select>
          <button
            className="btn icon"
            aria-label="Muat ulang"
            data-tip="Muat ulang"
            disabled={loading}
            onClick={refresh}
          >
            <RefreshCw className={loading ? "animate-spin" : ""} />
          </button>
        </div>
      </div>
      {partial && (
        <ErrorBanner
          title="Sebagian detail gagal dimuat"
          message="Pencarian hash belum lengkap dan total subjek tidak tersedia."
          onRetry={refresh}
        />
      )}
      {error ? (
        <ErrorBanner message={error} onRetry={refresh} />
      ) : loading || (indexing && q) ? (
        <LoadingSkeleton />
      ) : !rows.length ? (
        <EmptyState
          title={cases.length ? "Tidak ada hasil" : "Belum ada kasus"}
          description={
            cases.length
              ? "Ubah filter atau kata kunci pencarian."
              : "Kirim laporan manual atau jalankan simulasi gerbang ekspor."
          }
          action={
            !cases.length && (
              <button className="btn" onClick={() => onNavigate("export-gate")}>
                Buka Gerbang Ekspor
              </button>
            )
          }
        />
      ) : (
        <CaseTable
          cases={rows.slice(page * 10, page * 10 + 10)}
          onSelectCase={onSelectCase}
        />
      )}
      {rows.length > 10 && (
        <div className="actions justify-end">
          <button
            className="btn"
            disabled={!page}
            onClick={() => jump(page - 1)}
          >
            Sebelumnya
          </button>
          {page + 1} / {Math.ceil(rows.length / 10)}
          <button
            className="btn"
            disabled={(page + 1) * 10 >= rows.length}
            onClick={() => jump(page + 1)}
          >
            Berikutnya
          </button>
        </div>
      )}
    </div>
  );
}
