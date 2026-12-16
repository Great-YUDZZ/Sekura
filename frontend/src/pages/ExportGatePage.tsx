import { useCallback, useEffect, useState } from "react";
import {
  RefreshCw,
  ShieldAlert,
  KeyRound,
  ArrowRight,
  Plus,
} from "lucide-react";
import { api, ApiError } from "../lib/api";
import type { ExportPermit, ExportGateResponse, User } from "../types/sekura";
import { Confirm } from "../components/layout/UI";
import { LoadingSkeleton } from "../components/boundary/LoadingSkeleton";
import { ErrorBanner } from "../components/boundary/ErrorBoundary";
import { useToast } from "../components/boundary/ToastProvider";

const presets = [
  "Backup Valid",
  "Tujuan IP Asing",
  "Melebihi Batas Baris",
  "Replay Izin Terpakai",
];
const available = (p: ExportPermit) =>
  !p.used_at && Date.parse(p.valid_until) > Date.now();
function preset(p: ExportPermit, index: number) {
  return {
    permit_id: p.id,
    table_name: p.table_name,
    row_count: index === 2 ? p.max_rows + 1 : Math.min(50, p.max_rows),
    destination:
      index === 1
        ? p.destination === "203.0.113.25"
          ? "192.0.2.20"
          : "203.0.113.25"
        : p.destination,
    source_ip: "10.12.0.15",
  };
}
const defaults = {
  table_name: "target_sim.customers",
  destination: "analytics-bucket-internal",
};
const failure = (e: unknown) =>
  e instanceof ApiError ? e.message : "Gagal menghubungi server. Coba lagi.";
export function ExportGatePage({
  currentUser,
  onOpenCase,
}: {
  currentUser: User;
  onOpenCase: (id: string) => void;
}) {
  const { pushToast } = useToast();
  const [permits, setPermits] = useState<ExportPermit[]>([]);
  const [loading, setLoading] = useState(true);
  const [listError, setListError] = useState("");
  const [error, setError] = useState("");
  const [issueError, setIssueError] = useState("");
  const [form, setForm] = useState({
    ...defaults,
    source_ip: "10.12.0.15",
    permit_id: "",
    row_count: 50,
  });
  const [chosen, select] = useState<number | null>(null);
  const [result, setResult] = useState<ExportGateResponse>();
  const [reason, explain] = useState("");
  const [confirm, setConfirm] = useState(false);
  const [busy, setBusy] = useState("");
  useEffect(() => {
    const next = Math.min(
      ...permits.filter(available).map((p) => Date.parse(p.valid_until)),
    );
    if (!Number.isFinite(next)) return;
    const timer = setTimeout(
      () => setPermits((list) => list.slice()),
      Math.min(2147483647, Math.max(1, next - Date.now() + 1)),
    );
    return () => clearTimeout(timer);
  }, [permits]);
  const load = useCallback(async (initial = false) => {
    setLoading(true);
    setListError("");
    try {
      const list = (await api.listPermits()).permits ?? [];
      setPermits(list);
      const p = list.find(available);
      if (initial && p) {
        setForm(preset(p, 0));
        select(0);
      }
    } catch (e) {
      setListError(failure(e));
    } finally {
      setLoading(false);
    }
  }, []);
  useEffect(() => {
    void load(true);
  }, [load]);
  const active =
    permits.find((p) => p.id === form.permit_id && available(p)) ??
    permits.find(available);
  const used = permits.find((p) => p.used_at);
  function apply(p: ExportPermit, index: number) {
    setResult(undefined);
    setError("");
    select(index);
    setForm(preset(p, index));
  }
  async function run(emergency: boolean) {
    setBusy(emergency ? "break" : "check");
    setError("");
    setResult(undefined);
    const { permit_id, ...parameters } = form;
    try {
      const response = emergency
        ? await api.runBreakGlass({ ...parameters, reason: reason.trim() })
        : await api.runExportGate({ ...parameters, permit_id });
      setResult(response);
      if (emergency)
        pushToast({
          tone: "warning",
          title: "Break-Glass dijalankan",
          description: "Kasus kritis dibuat. Buka hasil pada simulator.",
        });
      if (emergency) explain("");
      if (response.allowed && !emergency) {
        select(null);
        setForm({ ...form, permit_id: "" });
      }
      await load();
    } catch (e) {
      setError(failure(e));
    } finally {
      setBusy("");
    }
  }
  async function issue(data: FormData) {
    setBusy("permit");
    setIssueError("");
    try {
      const res = await api.createPermit({
        table_name: String(data.get("table")).trim(),
        destination: String(data.get("dest")).trim(),
        max_rows: Number(data.get("rows")),
        valid_hours: Number(data.get("hours")),
      });
      await load();
      apply(res.permit, 0);
      pushToast({
        tone: "success",
        title: "Izin diterbitkan dan dipilih di simulator",
      });
    } catch (e) {
      setIssueError(failure(e));
    } finally {
      setBusy("");
    }
  }
  return (
    <div className="stack">
      <div className="heading">
        <div>
          <h1>Gerbang Ekspor</h1>
          <p>
            Uji permintaan ekspor terhadap izin sekali pakai. Penolakan akan
            membuka kasus.
          </p>
        </div>
      </div>
      <div className="investigation gate">
        <section className="sekura-card p-6 space-y-5">
          <h2 className="text-lg font-semibold">Simulator gerbang ekspor</h2>
          <div className="actions">
            {presets.map((label, i) => {
              const p = i === 3 ? used : active;
              return (
                <button
                  key={label}
                  aria-pressed={chosen === i}
                  className="btn"
                  disabled={!p || !!busy || loading}
                  onClick={() => p && apply(p, i)}
                >
                  {label}
                </button>
              );
            })}
          </div>
          {!active && !loading && (
            <p className="muted">
              Perlu izin tersedia untuk tiga preset pertama. CTO atau CEO /
              Legal dapat menerbitkannya.
            </p>
          )}
          {!used && !loading && (
            <p className="muted">
              Gunakan satu izin dahulu untuk menguji replay.
            </p>
          )}
          {chosen === 1 && (
            <p className="muted">
              Alamat IP simulasi berbeda dari tujuan yang diizinkan. Server
              membandingkan tujuan tanpa memeriksa geolokasi.
            </p>
          )}
          <form
            id="gate"
            className="space-y-4"
            onSubmit={(e) => {
              e.preventDefault();
              void run(false);
            }}
          >
            <fieldset
              disabled={!!busy || loading}
              className="grid sm:grid-cols-2 gap-4 min-w-0"
            >
              {(
                [
                  ["permit_id", "ID izin (opsional)"],
                  ["table_name", "Tabel"],
                  ["destination", "Tujuan ekspor"],
                  ["row_count", "Jumlah baris"],
                  ["source_ip", "IP sumber"],
                ] as const
              ).map(([k, label]) => (
                <label
                  key={k}
                  className={
                    "field " + (k === "permit_id" ? "sm:col-span-2" : "")
                  }
                >
                  {label}
                  <input
                    value={form[k] || ""}
                    required={k !== "permit_id"}
                    min={1}
                    type={k === "row_count" ? "number" : "text"}
                    onChange={(e) => {
                      select(null);
                      setResult(undefined);
                      setForm({
                        ...form,
                        [k]:
                          k === "row_count"
                            ? Number(e.target.value)
                            : e.target.value,
                      });
                    }}
                  />
                </label>
              ))}
            </fieldset>
            <button disabled={!!busy || loading} className="btn primary">
              {busy === "check" ? "Memeriksa…" : "Periksa Ekspor"}
              <ArrowRight />
            </button>
          </form>
          {error && (
            <p className="error" role="alert">
              {error}
            </p>
          )}
          {result && (
            <div
              role="status"
              className={"feedback " + (!result.allowed ? "danger" : "")}
            >
              <strong>
                {result.allowed ? "Diizinkan" : "Ditolak"} ·{" "}
                {result.request.status}
              </strong>
              <p>{result.reason}</p>
              <code>
                {result.request.table_name} · {result.request.row_count} baris →{" "}
                {result.request.destination}
              </code>
              {result.case && (
                <div>
                  <button
                    className="btn mt-2"
                    onClick={() => onOpenCase(result.case!.id)}
                  >
                    Buka kasus {result.case.id.slice(0, 8)} <ArrowRight />
                  </button>
                </div>
              )}
            </div>
          )}
        </section>
        <div className="space-y-5">
          <section className="sekura-card p-5 space-y-4">
            <h2 className="actions font-semibold text-base">
              <KeyRound size={17} />
              Terbitkan izin sekali pakai
            </h2>
            {currentUser.role === "engineer" ? (
              <p className="muted">
                Hanya CTO atau CEO / Legal yang dapat menerbitkan izin.
              </p>
            ) : (
              <form
                className="grid grid-cols-2 gap-3"
                onSubmit={(e) => {
                  e.preventDefault();
                  void issue(new FormData(e.currentTarget));
                }}
              >
                <label className="field col-span-2">
                  Tabel
                  <input
                    name="table"
                    required
                    defaultValue={defaults.table_name}
                  />
                </label>
                <label className="field col-span-2">
                  Tujuan resmi
                  <input
                    name="dest"
                    required
                    defaultValue={defaults.destination}
                  />
                </label>
                <label className="field">
                  Batas baris
                  <input
                    name="rows"
                    required
                    min="1"
                    type="number"
                    defaultValue="100"
                  />
                </label>
                <label className="field">
                  Masa berlaku (jam)
                  <input
                    name="hours"
                    required
                    type="number"
                    min="1"
                    defaultValue="24"
                  />
                </label>
                {issueError && (
                  <p className="error col-span-2" role="alert">
                    {issueError}
                  </p>
                )}
                <button className="btn col-span-2" disabled={!!busy || loading}>
                  <Plus />
                  {busy === "permit" ? "Menerbitkan…" : "Terbitkan Izin"}
                </button>
              </form>
            )}
          </section>
          <section className="feedback danger space-y-3">
            <h2 className="actions font-semibold text-base">
              <ShieldAlert size={18} />
              Break-Glass Darurat
            </h2>
            <p>
              Hanya untuk keadaan darurat. Server memakai parameter simulator
              tanpa izin, mencatat tindakan dan membuat kasus kritis.
            </p>
            <label className="field">
              Alasan darurat (minimal 20 karakter)
              <textarea
                rows={2}
                value={reason}
                onChange={(e) => explain(e.target.value)}
              />
            </label>
            <p className="text-xs">
              {Array.from(reason.trim()).length} karakter
            </p>
            <button
              className="btn"
              disabled={
                !!busy || loading || Array.from(reason.trim()).length < 20
              }
              onClick={() => {
                if (
                  (
                    document.getElementById("gate") as HTMLFormElement
                  ).reportValidity()
                )
                  setConfirm(true);
              }}
            >
              {busy === "break" ? "Memproses…" : "Jalankan Break-Glass"}
            </button>
            {confirm && (
              <Confirm
                title="Jalankan Break-Glass?"
                close={() => setConfirm(false)}
                accept={() => void run(true)}
              >
                Ekspor darurat {form.row_count} baris dari {form.table_name} ke{" "}
                {form.destination} akan membuat kasus kritis. Alasan akan
                diaudit.
              </Confirm>
            )}
          </section>
        </div>
      </div>
      <section className="sekura-card overflow-hidden">
        <div className="heading p-5">
          <h2 className="text-base font-semibold">Izin ekspor sekali pakai</h2>
          <button
            disabled={loading || !!busy}
            aria-label="Muat ulang izin"
            className="btn icon"
            onClick={() => void load()}
          >
            <RefreshCw />
          </button>
        </div>
        {loading ? (
          <LoadingSkeleton />
        ) : listError ? (
          <ErrorBanner message={listError} onRetry={() => load()} />
        ) : !permits.length ? (
          <p className="p-5">Belum ada izin.</p>
        ) : (
          <div className="overflow-x-auto">
            <table className="data">
              <thead>
                <tr>
                  <th>ID izin</th>
                  <th>Tabel</th>
                  <th>Tujuan</th>
                  <th>Batas baris</th>
                  <th>Berlaku hingga</th>
                  <th>Status</th>
                  <th>Aksi</th>
                </tr>
              </thead>
              <tbody>
                {permits.map((p) => (
                  <tr key={p.id}>
                    <td>
                      <code title={p.id}>{p.id.slice(0, 14)}</code>
                    </td>
                    <td>{p.table_name}</td>
                    <td>{p.destination}</td>
                    <td>{p.max_rows}</td>
                    <td>{new Date(p.valid_until).toLocaleString("id-ID")}</td>
                    <td>
                      <span className={"tag " + (available(p) ? "ok" : "")}>
                        {p.used_at
                          ? "Terpakai"
                          : available(p)
                            ? "Tersedia"
                            : "Kedaluwarsa"}
                      </span>
                    </td>
                    <td>
                      <button
                        className="btn"
                        disabled={!available(p) || !!busy}
                        onClick={() => {
                          apply(p, 0);
                          window.scrollTo(0, 0);
                        }}
                      >
                        Pilih
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </section>
    </div>
  );
}
