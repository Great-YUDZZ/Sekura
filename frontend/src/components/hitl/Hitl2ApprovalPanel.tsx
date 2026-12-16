import { useState } from "react";
import {
  CheckCircle2,
  Download,
  Lock,
  Send,
  ShieldCheck,
  XCircle,
} from "lucide-react";
import type { Approval, Case, NoticeDraft, User } from "../../types/sekura";
import { canActAsApprover, isSodConflict } from "./SodWarningBanner";

interface Hitl2ApprovalPanelProps {
  caseItem: Case;
  draft: NoticeDraft;
  approvals: Approval[];
  currentUser: User;
  hasUnsavedChanges?: boolean;
  pdfUrl: string;
  isProcessing?: boolean;
  onApprove: (
    draftId: string,
    reason: string,
    contentHash: string,
  ) => Promise<void>;
  onReject: (
    draftId: string,
    reason: string,
    contentHash: string,
  ) => Promise<void>;
  onDispatch: (draftId: string) => Promise<void>;
}

export function Hitl2ApprovalPanel({
  caseItem,
  draft,
  approvals,
  currentUser,
  hasUnsavedChanges = false,
  pdfUrl,
  isProcessing = false,
  onApprove,
  onReject,
  onDispatch,
}: Hitl2ApprovalPanelProps) {
  const [reason, setReason] = useState("");

  const allowedToApprove = canActAsApprover(
    currentUser,
    caseItem.involved_user_id,
  );
  const sodBlocked = isSodConflict(currentUser, caseItem.involved_user_id);

  const matchingApprovals = approvals.filter(
    (a) => a.draft_id === draft.id && a.content_hash === draft.content_hash,
  );
  const latestApproval = matchingApprovals[matchingApprovals.length - 1];

  const isApproved =
    caseItem.state === "disetujui" &&
    draft.status === "disetujui" &&
    latestApproval?.decision === "approved" &&
    !hasUnsavedChanges;
  const isDispatched = draft.status === "terkirim";
  const canApproveOrReject =
    ["draf_disusun", "menunggu_approval"].includes(caseItem.state) &&
    (allowedToApprove || sodBlocked) &&
    !hasUnsavedChanges &&
    !isDispatched &&
    (draft.status === "draf_disusun" ||
      draft.status === "menunggu_approval" ||
      draft.status === "ditolak");

  const handleApprove = async () => {
    if (!canApproveOrReject) return;
    await onApprove(draft.id, reason.trim(), draft.content_hash);
  };

  const handleReject = async () => {
    if (!canApproveOrReject || !reason.trim()) return;
    await onReject(draft.id, reason.trim(), draft.content_hash);
  };

  return (
    <section className="sekura-card p-5 space-y-4">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <span className="text-[11px] font-semibold uppercase tracking-wider text-[var(--sekura-ink-muted)]">
            Gerbang Manusia 2 (HITL 2)
          </span>
          <h3 className="text-base font-semibold text-[var(--sekura-ink)] mt-0.5">
            Persetujuan & Pengiriman Surat Pemberitahuan
          </h3>
        </div>
        <a
          href={pdfUrl}
          target="_blank"
          rel="noopener noreferrer"
          className="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs font-semibold rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border-strong)] bg-[var(--sekura-surface)] text-[var(--sekura-ink-secondary)] hover:bg-[var(--sekura-surface-muted)] transition-colors"
        >
          <Download className="w-3.5 h-3.5" />
          Unduh PDF
        </a>
      </div>

      <p className="muted text-xs">
        Persetujuan terikat pada content_hash versi ini. CTO atau Approver
        Cadangan (CEO / Legal) yang tidak terlibat dapat meninjau dan mengirim
        surat.
      </p>
      {hasUnsavedChanges ? (
        <div className="rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-status-warning-border)] bg-[var(--sekura-status-warning-bg)] p-3 text-xs text-[var(--sekura-status-warning-fg)]">
          Simpan perubahan draf terlebih dahulu sebelum melakukan persetujuan.
          Persetujuan terikat langsung pada SHA-256 hash draf terbaru.
        </div>
      ) : null}

      {latestApproval ? (
        <div
          className={`rounded-[var(--sekura-radius-sm)] border p-3 text-xs ${
            latestApproval.decision === "approved"
              ? "border-[var(--sekura-status-success-border)] bg-[var(--sekura-status-success-bg)] text-[var(--sekura-status-success-fg)]"
              : "border-[var(--sekura-status-danger-border)] bg-[var(--sekura-status-danger-bg)] text-[var(--sekura-status-danger-fg)]"
          }`}
        >
          <p className="font-semibold">
            {latestApproval.decision === "approved"
              ? "Disetujui oleh Approver"
              : "Ditolak untuk Revisi"}
          </p>
          <p className="mt-0.5">Catatan: {latestApproval.reason || "—"}</p>
          <p className="mt-1 font-mono text-[11px] opacity-85">
            Hash Terikat: {latestApproval.content_hash.slice(0, 16)}...
          </p>
        </div>
      ) : null}

      {!isDispatched ? (
        <div className="space-y-3">
          <div>
            <label
              htmlFor={`hitl2-reason-${draft.id}`}
              className="block text-xs font-semibold text-[var(--sekura-ink-secondary)] mb-1"
            >
              Catatan Persetujuan / Alasan Penolakan
            </label>
            <textarea
              id={`hitl2-reason-${draft.id}`}
              rows={2}
              disabled={
                (!allowedToApprove && !sodBlocked) || isProcessing || isApproved
              }
              value={reason}
              onChange={(e) => setReason(e.target.value)}
              placeholder="Isi catatan verifikasi (wajib diisi jika menolak draf)..."
              className="w-full rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border-strong)] bg-[var(--sekura-surface)] px-3 py-2 text-sm text-[var(--sekura-ink)] placeholder:text-[var(--sekura-ink-muted)] sekura-focus-ring disabled:bg-[var(--sekura-surface-muted)]"
            />
          </div>

          <div className="flex flex-wrap gap-2.5">
            <button
              type="button"
              disabled={!canApproveOrReject || isProcessing}
              onClick={() => {
                void handleApprove();
              }}
              className="flex-1 min-w-[160px] inline-flex items-center justify-center gap-1.5 px-3.5 py-2 text-sm font-semibold rounded-[var(--sekura-radius-sm)] bg-[var(--sekura-status-success-fg)] text-[var(--sekura-ink-inverse)] hover:opacity-90 disabled:opacity-50 disabled:cursor-not-allowed transition-opacity cursor-pointer"
            >
              {sodBlocked ? (
                <>
                  <Lock className="w-4 h-4" />
                  Uji penolakan server (HTTP 403)
                </>
              ) : (
                <>
                  <ShieldCheck className="w-4 h-4" />
                  {isProcessing ? "Memproses..." : "Setujui Draf"}
                </>
              )}
            </button>

            <button
              type="button"
              disabled={!canApproveOrReject || isProcessing || !reason.trim()}
              onClick={() => {
                void handleReject();
              }}
              className="inline-flex items-center justify-center gap-1.5 px-3.5 py-2 text-sm font-semibold rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-status-danger-border)] bg-[var(--sekura-status-danger-bg)] text-[var(--sekura-status-danger-fg)] hover:opacity-90 disabled:opacity-50 disabled:cursor-not-allowed transition-opacity cursor-pointer"
            >
              <XCircle className="w-4 h-4" />
              Tolak Draf
            </button>
          </div>
        </div>
      ) : null}

      <div className="pt-3 border-t border-[var(--sekura-border)] flex flex-wrap items-center justify-between gap-3">
        <p className="text-xs text-[var(--sekura-ink-muted)] flex-1 min-w-[200px]">
          Dispatcher adalah modul kode deterministik di luar agen LLM dan
          memverifikasi hash draf sebelum mengirim.
        </p>

        {isDispatched ? (
          <span className="inline-flex items-center gap-1.5 px-3 py-2 rounded-[var(--sekura-radius-sm)] text-xs font-semibold bg-[var(--sekura-status-success-bg)] text-[var(--sekura-status-success-fg)] border border-[var(--sekura-status-success-border)]">
            <CheckCircle2 className="w-4 h-4" />
            Sudah Terkirim ke Inbox Simulasi
          </span>
        ) : (
          <button
            type="button"
            disabled={!isApproved || isProcessing || !allowedToApprove}
            onClick={() => {
              void onDispatch(draft.id);
            }}
            className="inline-flex items-center gap-1.5 px-4 py-2 text-sm font-semibold rounded-[var(--sekura-radius-sm)] bg-[var(--sekura-accent)] text-[var(--sekura-ink-inverse)] hover:bg-[var(--sekura-accent-hover)] disabled:opacity-50 disabled:cursor-not-allowed transition-colors cursor-pointer"
          >
            <Send className="w-4 h-4" />
            {isProcessing ? "Memproses…" : "Kirim ke Inbox Simulasi"}
          </button>
        )}
      </div>
    </section>
  );
}
