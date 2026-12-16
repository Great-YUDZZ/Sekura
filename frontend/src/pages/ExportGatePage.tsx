import { useCallback, useEffect, useState, type FormEvent } from "react";
import {
  AlertTriangle,
  ArrowRight,
  CheckCircle2,
  KeyRound,
  Plus,
  RefreshCw,
  ShieldAlert,
  ShieldCheck,
} from "lucide-react";
import { ApiError, api } from "../lib/api";
import type { ExportGateResponse, ExportPermit, User } from "../types/sekura";
import { useToast } from "../components/boundary/ToastProvider";
import { LoadingSkeleton } from "../components/boundary/LoadingSkeleton";
import { EmptyState } from "../components/boundary/EmptyState";
import { ErrorBanner } from "../components/boundary/ErrorBoundary";

interface ExportGatePageProps {
  currentUser: User;
  onOpenCase: (caseId: string) => void;
}

export function ExportGatePage({
  currentUser,
  onOpenCase,
}: ExportGatePageProps) {
  const { pushToast } = useToast();
  const [permits, setPermits] = useState<ExportPermit[]>([]);
  const [loadingPermits, setLoadingPermits] = useState(true);
  const [permitsError, setPermitsError] = useState<string | null>(null);

  // Simulator ekspor state
  const [permitId, setPermitId] = useState("");
  const [tableName, setTableName] = useState("sim_customers");
  const [rowCount, setRowCount] = useState("500");
  const [destination, setDestination] = useState("s3://internal-backup-id/nightly");
  const [sourceIp, setSourceIp] = useState("10.12.0.15");
  const [isBreakGlassMode, setIsBreakGlassMode] = useState(false);
  const [breakGlassReason, setBreakGlassReason] = useState("");
  const [runningGate, setRunningGate] = useState(false);
  const [gateResult, setGateResult] = useState<ExportGateResponse | null>(null);

  // Form buat izin baru
  const [newTable, setNewTable] = useState("sim_customers");
  const [newMaxRows, setNewMaxRows] = useState("1000");
  const [newDest, setNewDest] = useState("s3://internal-backup-id/nightly");
  const [newMinutes, setNewMinutes] = useState("60");
  const [creatingPermit, setCreatingPermit] = useState(false);

  const loadPermits = useCallback(async () => {
    setLoadingPermits(true);
    setPermitsError(null);
    try {
      const res = await api.listPermits();
      const items = res.permits ?? [];
      setPermits(items);
      const firstActive = items.find(
        (p) => !p.used_at && new Date(p.valid_until).getTime() > Date.now(),
      );
      if (firstActive && !permitId) {
        setPermitId(firstActive.id);
      }
    } catch (err) {
      setPermitsError(
        err instanceof ApiError ? err.message : "Gagal memuat daftar izin ekspor.",
      );
    } finally {
      setLoadingPermits(false);
    }
  }, [permitId]);

  useEffect(() => {
    void loadPermits();
  }, [loadPermits]);

  const activePermit = permits.find(
    (p) => !p.used_at && new Date(p.valid_until).getTime() > Date.now(),
  );

  const applyValidBackupPreset = () => {
    setIsBreakGlassMode(false);
    if (activePermit) {
      setPermitId(activePermit.id);
      setTableName(activePermit.table_name);
      setRowCount(String(Math.min(activePermit.max_rows, 250)));
      setDestination(activePermit.destination);
    } else {
      setPermitId("");
      setTableName("sim_customers");
      setRowCount("250");
      setDestination("s3://internal-backup-id/nightly");
    }
    setSourceIp("10.12.0.15");
    setBreakGlassReason("");
  };

  const applyAnomalousPreset = () => {
    setIsBreakGlassMode(false);
    setPermitId(activePermit?.id ?? "");
    setTableName("sim_customers");
    setRowCount("4500");
    setDestination("https://external-drop.untrusted-host.example/upload");
    setSourceIp("185.220.101.44");
    setBreakGlassReason("");
  };

  const applyBreakGlassPreset = () => {
    setIsBreakGlassMode(true);
    setPermitId("");
    setTableName("sim_customers");
    setRowCount("1800");
    setDestination("s3://dr-recovery-vault/emergency-snapshot");
    setSourceIp("10.12.4.99");
    setBreakGlassReason(
      "Pemulihan darurat layanan produksi akibat kegagalan node utama database.",
    );
  };

  const handleRunGate = async (e: FormEvent) => {
    e.preventDefault();
    setRunningGate(true);
    setGateResult(null);
    try {
      const parsedRows = Number.parseInt(rowCount, 10) || 0;
      const res = isBreakGlassMode
        ? await api.runBreakGlass({
            requested_by: currentUser.id,
            table_name: tableName.trim(),
            row_count: parsedRows,
            destination: destination.trim(),
            source_ip: sourceIp.trim(),
            reason: breakGlassReason.trim(),
          })
        : await api.runExportGate({
            permit_id: permitId.trim() || undefined,
            requested_by: currentUser.id,
            table_name: tableName.trim(),
            row_count: parsedRows,
            destination: destination.trim(),
            source_ip: sourceIp.trim(),
          });

      setGateResult(res);
      pushToast({
        tone: res.allowed ? (res.case ? "warning" : "success") : "error",
        title: res.allowed
          ? res.case
            ? "Break-Glass Lolos dengan Kasus Audit"
            : "Ekspor Sah Diizinkan"
          : "Ekspor Diblokir & Kasus Dibuat",
        description: res.reason,
      });
      await loadPermits();
    } catch (err) {
      pushToast({
        tone: "error",
        title: "Simulasi Gerbang Ekspor Gagal",
        description:
          err instanceof ApiError ? err.message : "Terjadi kesalahan server.",
      });
    } finally {
      setRunningGate(false);
    }
  };

  const handleCreatePermit = async (e: FormEvent) => {
    e.preventDefault();
    setCreatingPermit(true);
    try {
      const minutes = Math.max(5, Number.parseInt(newMinutes, 10) || 60);
      const validUntil = new Date(Date.now() + minutes * 60 * 1000).toISOString();
      const res = await api.createPermit({
        table_name: newTable.trim(),
        max_rows: Number.parseInt(newMaxRows, 10) || 1000,
        destination: newDest.trim(),
        valid_until: validUntil,
        valid_minutes: minutes,
      });
      setPermitId(res.permit.id);
      pushToast({
        tone: "success",
        title: "Izin Ekspor Sekali Pakai Diterbitkan",
        description: `ID: ${res.permit.id.slice(0, 8)} untuk tabel ${res.permit.table_name}.`,
      });
      await loadPermits();
    } catch (err) {
      pushToast({
        tone: "error",
        title: "Gagal Menerbitkan Izin",
        description:
          err instanceof ApiError ? err.message : "Terjadi kesalahan server.",
      });
    } finally {
      setCreatingPermit(false);
    }
  };

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-xl font-bold text-[var(--sekura-ink)]">
          Gerbang Ekspor Deterministik & Break-Glass
        </h1>
        <p className="text-sm text-[var(--sekura-ink-muted)] mt-1">
          Validasi permintaan ekspor terhadap izin sekali pakai. Permintaan anomali ditahan dan langsung memicu kasus investigasi.
        </p>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
        <section className="lg:col-span-7 sekura-card p-5 space-y-5">
          <div>
            <h2 className="text-base font-semibold text-[var(--sekura-ink)]">
              Simulasi Permintaan Ekspor
            </h2>
            <p className="text-xs text-[var(--sekura-ink-muted)] mt-0.5">
              Pilih preset skenario demo atau ubah parameter secara manual.
            </p>
          </div>

          <div className="flex flex-wrap gap-2">
            <button
              type="button"
              onClick={applyValidBackupPreset}
              className="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs font-semibold rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-status-success-border)] bg-[var(--sekura-status-success-bg)] text-[var(--sekura-status-success-fg)] hover:opacity-90 cursor-pointer"
            >
              <CheckCircle2 className="w-3.5 h-3.5" />
              Skenario 1: Backup Sah
            </button>
            <button
              type="button"
              onClick={applyAnomalousPreset}
              className="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs font-semibold rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-status-danger-border)] bg-[var(--sekura-status-danger-bg)] text-[var(--sekura-status-danger-fg)] hover:opacity-90 cursor-pointer"
            >
              <ShieldAlert className="w-3.5 h-3.5" />
              Skenario 2: Ekspor Anomali
            </button>
            <button
              type="button"
              onClick={applyBreakGlassPreset}
              className="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs font-semibold rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-status-warning-border)] bg-[var(--sekura-status-warning-bg)] text-[var(--sekura-status-warning-fg)] hover:opacity-90 cursor-pointer"
            >
              <AlertTriangle className="w-3.5 h-3.5" />
              Skenario 3: Break-Glass Darurat
            </button>
          </div>

          <form onSubmit={(e) => void handleRunGate(e)} className="space-y-4">
            <label className="flex items-center gap-2 text-xs font-semibold text-[var(--sekura-ink-secondary)] cursor-pointer">
              <input
                type="checkbox"
                checked={isBreakGlassMode}
                onChange={(e) => setIsBreakGlassMode(e.target.checked)}
                className="cursor-pointer"
              />
              Mode Darurat Break-Glass (Melewati izin sementara dengan pencatatan kasus wajib audit)
            </label>

            {!isBreakGlassMode ? (
              <div>
                <label
                  htmlFor="gate-permit-id"
                  className="block text-xs font-semibold text-[var(--sekura-ink-secondary)] mb-1"
                >
                  ID Izin Ekspor (Opsional untuk menguji tanpa izin)
                </label>
                <input
                  id="gate-permit-id"
                  type="text"
                  value={permitId}
                  onChange={(e) => setPermitId(e.target.value)}
                  placeholder="UUID izin aktif..."
                  className="w-full rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border-strong)] bg-[var(--sekura-surface)] px-3 py-2 text-sm font-mono text-[var(--sekura-ink)] sekura-focus-ring"
                />
              </div>
            ) : null}

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div>
                <label
                  htmlFor="gate-table"
                  className="block text-xs font-semibold text-[var(--sekura-ink-secondary)] mb-1"
                >
                  Nama Tabel Target
                </label>
                <input
                  id="gate-table"
                  type="text"
                  required
                  value={tableName}
                  onChange={(e) => setTableName(e.target.value)}
                  className="w-full rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border-strong)] bg-[var(--sekura-surface)] px-3 py-2 text-sm font-mono text-[var(--sekura-ink)] sekura-focus-ring"
                />
              </div>

              <div>
                <label
                  htmlFor="gate-rows"
                  className="block text-xs font-semibold text-[var(--sekura-ink-secondary)] mb-1"
                >
                  Jumlah Baris Diekspor
                </label>
                <input
                  id="gate-rows"
                  type="number"
                  min={1}
                  required
                  value={rowCount}
                  onChange={(e) => setRowCount(e.target.value)}
                  className="w-full rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border-strong)] bg-[var(--sekura-surface)] px-3 py-2 text-sm font-mono text-[var(--sekura-ink)] sekura-focus-ring"
                />
              </div>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div>
                <label
                  htmlFor="gate-dest"
                  className="block text-xs font-semibold text-[var(--sekura-ink-secondary)] mb-1"
                >
                  Tujuan Ekspor
                </label>
                <input
                  id="gate-dest"
                  type="text"
                  required
                  value={destination}
                  onChange={(e) => setDestination(e.target.value)}
                  className="w-full rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border-strong)] bg-[var(--sekura-surface)] px-3 py-2 text-sm font-mono text-[var(--sekura-ink)] sekura-focus-ring"
                />
              </div>

              <div>
                <label
                  htmlFor="gate-ip"
                  className="block text-xs font-semibold text-[var(--sekura-ink-secondary)] mb-1"
                >
                  IP Sumber
                </label>
                <input
                  id="gate-ip"
                  type="text"
                  required
                  value={sourceIp}
                  onChange={(e) => setSourceIp(e.target.value)}
                  className="w-full rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border-strong)] bg-[var(--sekura-surface)] px-3 py-2 text-sm font-mono text-[var(--sekura-ink)] sekura-focus-ring"
                />
              </div>
            </div>

            {isBreakGlassMode ? (
              <div>
                <label
                  htmlFor="gate-bg-reason"
                  className="block text-xs font-semibold text-[var(--sekura-ink-secondary)] mb-1"
                >
                  Justifikasi Darurat Break-Glass (Wajib)
                </label>
                <textarea
                  id="gate-bg-reason"
                  rows={2}
                  required
                  value={breakGlassReason}
                  onChange={(e) => setBreakGlassReason(e.target.value)}
                  placeholder="Jelaskan kondisi darurat yang memerlukan akses break-glass..."
                  className="w-full rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border-strong)] bg-[var(--sekura-surface)] px-3 py-2 text-sm text-[var(--sekura-ink)] sekura-focus-ring"
                />
              </div>
            ) : null}

            <button
              type="submit"
              disabled={runningGate}
              className="w-full inline-flex items-center justify-center gap-2 px-4 py-2.5 text-sm font-semibold rounded-[var(--sekura-radius-sm)] bg-[var(--sekura-accent)] text-[var(--sekura-ink-inverse)] hover:bg-[var(--sekura-accent-hover)] disabled:opacity-60 transition-colors cursor-pointer"
            >
              <ShieldCheck className="w-4 h-4" />
              {runningGate
                ? "Memproses Validasi Gerbang..."
                : isBreakGlassMode
                  ? "Eksekusi Break-Glass Darurat"
                  : "Jalankan Pengecekan Gerbang Ekspor"}
            </button>
          </form>

          {gateResult ? (
            <div
              className={`rounded-[var(--sekura-radius-md)] border p-4 space-y-2 ${
                gateResult.allowed && !gateResult.case
                  ? "border-[var(--sekura-status-success-border)] bg-[var(--sekura-status-success-bg)] text-[var(--sekura-status-success-fg)]"
                  : gateResult.request.status === "break_glass"
                    ? "border-[var(--sekura-status-warning-border)] bg-[var(--sekura-status-warning-bg)] text-[var(--sekura-status-warning-fg)]"
                    : "border-[var(--sekura-status-danger-border)] bg-[var(--sekura-status-danger-bg)] text-[var(--sekura-status-danger-fg)]"
              }`}
            >
              <div className="flex flex-wrap items-center justify-between gap-2">
                <p className="text-sm font-bold">
                  Status: {gateResult.request.status.toUpperCase()}
                </p>
                <span className="text-xs font-mono">
                  Request #{gateResult.request.id.slice(0, 8)}
                </span>
              </div>
              <p className="text-xs leading-relaxed">{gateResult.reason}</p>
              {gateResult.case ? (
                <div className="pt-2">
                  <button
                    type="button"
                    onClick={() => onOpenCase(gateResult.case!.id)}
                    className="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs font-semibold rounded-[var(--sekura-radius-sm)] bg-[var(--sekura-surface)] text-[var(--sekura-ink)] border border-[var(--sekura-border-strong)] hover:bg-[var(--sekura-surface-muted)] cursor-pointer"
                  >
                    Buka Kasus Investigasi ({gateResult.case.id.slice(0, 8)})
                    <ArrowRight className="w-3.5 h-3.5" />
                  </button>
                </div>
              ) : null}
            </div>
          ) : null}
        </section>

        <div className="lg:col-span-5 space-y-6">
          <section className="sekura-card p-5 space-y-4">
            <div className="flex items-center gap-2">
              <KeyRound className="w-4 h-4 text-[var(--sekura-accent)]" />
              <h2 className="text-base font-semibold text-[var(--sekura-ink)]">
                Terbitkan Izin Ekspor Sekali Pakai
              </h2>
            </div>

            <form
              onSubmit={(e) => void handleCreatePermit(e)}
              className="space-y-3"
            >
              <div>
                <label
                  htmlFor="permit-table"
                  className="block text-xs font-semibold text-[var(--sekura-ink-secondary)] mb-1"
                >
                  Tabel Diizinkan
                </label>
                <input
                  id="permit-table"
                  type="text"
                  required
                  value={newTable}
                  onChange={(e) => setNewTable(e.target.value)}
                  className="w-full rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border-strong)] bg-[var(--sekura-surface)] px-3 py-2 text-sm font-mono text-[var(--sekura-ink)] sekura-focus-ring"
                />
              </div>

              <div className="grid grid-cols-2 gap-3">
                <div>
                  <label
                    htmlFor="permit-max-rows"
                    className="block text-xs font-semibold text-[var(--sekura-ink-secondary)] mb-1"
                  >
                    Batas Baris
                  </label>
                  <input
                    id="permit-max-rows"
                    type="number"
                    min={1}
                    required
                    value={newMaxRows}
                    onChange={(e) => setNewMaxRows(e.target.value)}
                    className="w-full rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border-strong)] bg-[var(--sekura-surface)] px-3 py-2 text-sm font-mono text-[var(--sekura-ink)] sekura-focus-ring"
                  />
                </div>
                <div>
                  <label
                    htmlFor="permit-minutes"
                    className="block text-xs font-semibold text-[var(--sekura-ink-secondary)] mb-1"
                  >
                    Masa Berlaku (Menit)
                  </label>
                  <input
                    id="permit-minutes"
                    type="number"
                    min={5}
                    required
                    value={newMinutes}
                    onChange={(e) => setNewMinutes(e.target.value)}
                    className="w-full rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border-strong)] bg-[var(--sekura-surface)] px-3 py-2 text-sm font-mono text-[var(--sekura-ink)] sekura-focus-ring"
                  />
                </div>
              </div>

              <div>
                <label
                  htmlFor="permit-dest"
                  className="block text-xs font-semibold text-[var(--sekura-ink-secondary)] mb-1"
                >
                  Tujuan Resmi
                </label>
                <input
                  id="permit-dest"
                  type="text"
                  required
                  value={newDest}
                  onChange={(e) => setNewDest(e.target.value)}
                  className="w-full rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border-strong)] bg-[var(--sekura-surface)] px-3 py-2 text-sm font-mono text-[var(--sekura-ink)] sekura-focus-ring"
                />
              </div>

              <button
                type="submit"
                disabled={creatingPermit}
                className="w-full inline-flex items-center justify-center gap-1.5 px-3.5 py-2 text-xs font-semibold rounded-[var(--sekura-radius-sm)] bg-[var(--sekura-ink)] text-[var(--sekura-ink-inverse)] hover:opacity-90 disabled:opacity-60 cursor-pointer"
              >
                <Plus className="w-3.5 h-3.5" />
                {creatingPermit ? "Menerbitkan..." : "Buat Izin Baru"}
              </button>
            </form>
          </section>

          <section className="sekura-card p-5 space-y-3">
            <div className="flex items-center justify-between gap-2">
              <h2 className="text-base font-semibold text-[var(--sekura-ink)]">
                Daftar Izin Ekspor
              </h2>
              <button
                type="button"
                onClick={() => {
                  void loadPermits();
                }}
                aria-label="Muat ulang daftar izin"
                className="p-1.5 rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border)] text-[var(--sekura-ink-secondary)] hover:bg-[var(--sekura-surface-muted)] cursor-pointer"
              >
                <RefreshCw className="w-3.5 h-3.5" />
              </button>
            </div>

            {permitsError ? (
              <ErrorBanner message={permitsError} />
            ) : loadingPermits ? (
              <LoadingSkeleton variant="cards" rows={2} />
            ) : permits.length === 0 ? (
              <EmptyState
                title="Belum ada izin ekspor"
                description="Terbitkan izin baru agar ekspor backup rutin dapat lolos validasi gerbang."
              />
            ) : (
              <div className="space-y-2.5 max-h-80 overflow-y-auto pr-1">
                {permits.map((p) => {
                  const isUsed = Boolean(p.used_at);
                  const isExpired =
                    new Date(p.valid_until).getTime() <= Date.now();
                  const usable = !isUsed && !isExpired;
                  return (
                    <div
                      key={p.id}
                      onClick={() => {
                        if (usable) {
                          setPermitId(p.id);
                          setTableName(p.table_name);
                          setDestination(p.destination);
                          setIsBreakGlassMode(false);
                        }
                      }}
                      className={`p-3 rounded-[var(--sekura-radius-sm)] border text-xs space-y-1 transition-colors ${
                        usable
                          ? "border-[var(--sekura-border-strong)] bg-[var(--sekura-surface)] hover:bg-[var(--sekura-accent-soft)] cursor-pointer"
                          : "border-[var(--sekura-border)] bg-[var(--sekura-surface-muted)] opacity-75"
                      }`}
                    >
                      <div className="flex items-center justify-between gap-2">
                        <span className="font-mono font-semibold text-[var(--sekura-ink)]">
                          {p.id.slice(0, 8)} - {p.table_name}
                        </span>
                        <span
                          className={`px-2 py-0.5 rounded-full text-[10px] font-semibold border ${
                            usable
                              ? "bg-[var(--sekura-status-success-bg)] text-[var(--sekura-status-success-fg)] border-[var(--sekura-status-success-border)]"
                              : "bg-[var(--sekura-status-neutral-bg)] text-[var(--sekura-status-neutral-fg)] border-[var(--sekura-border)]"
                          }`}
                        >
                          {isUsed
                            ? "Sudah Dipakai"
                            : isExpired
                              ? "Kedaluwarsa"
                              : "Aktif"}
                        </span>
                      </div>
                      <p className="text-[var(--sekura-ink-secondary)] font-mono truncate">
                        Tujuan: {p.destination} (maks {p.max_rows} baris)
                      </p>
                    </div>
                  );
                })}
              </div>
            )}
          </section>
        </div>
      </div>
    </div>
  );
}
