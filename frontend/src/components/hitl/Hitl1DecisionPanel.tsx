import { useState, type FormEvent } from "react";
import {
  CheckCircle2,
  Lock,
  RotateCcw,
  ShieldAlert,
  ShieldCheck,
} from "lucide-react";
import type { Case, Hitl1DecisionPayload, User } from "../../types/sekura";
import { canActAsApprover, isSodConflict } from "./SodWarningBanner";

interface Hitl1DecisionPanelProps {
  caseItem: Case;
  currentUser: User;
  isSubmitting?: boolean;
  onSubmitDecision: (payload: Hitl1DecisionPayload) => Promise<void>;
}

const decisionOptions: Array<{
  value: Hitl1DecisionPayload["decision"];
  label: string;
  description: string;
  toneClass: string;
}> = [
  {
    value: "sah",
    label: "Sah / Bukan Insiden",
    description: "Tutup kasus setelah aktivitas diverifikasi sah.",
    toneClass:
      "border-[var(--sekura-status-success-border)] bg-[var(--sekura-status-success-bg)] text-[var(--sekura-status-success-fg)]",
  },
  {
    value: "nyaris_bocor",
    label: "Nyaris Bocor (Near Miss)",
    description:
      "Tutup kasus sebagai kejadian yang nyaris menyebabkan kebocoran.",
    toneClass:
      "border-[var(--sekura-status-warning-border)] bg-[var(--sekura-status-warning-bg)] text-[var(--sekura-status-warning-fg)]",
  },
  {
    value: "insiden",
    label: "Tetapkan Insiden 3x24 Jam",
    description:
      "Kegagalan pelindungan data terkonfirmasi. Kunci known_at dan mulai tenggat 72 jam.",
    toneClass:
      "border-[var(--sekura-status-danger-border)] bg-[var(--sekura-status-danger-bg)] text-[var(--sekura-status-danger-fg)]",
  },
  {
    value: "investigasi",
    label: "Selidiki Lagi",
    description:
      "Buka kembali tahap investigasi. Jalankan agen untuk menelusuri bukti tambahan.",
    toneClass:
      "border-[var(--sekura-status-info-border)] bg-[var(--sekura-status-info-bg)] text-[var(--sekura-status-info-fg)]",
  },
];

export function Hitl1DecisionPanel({
  caseItem,
  currentUser,
  isSubmitting = false,
  onSubmitDecision,
}: Hitl1DecisionPanelProps) {
  const [selected, setSelected] =
    useState<Hitl1DecisionPayload["decision"]>("insiden");
  const [reason, setReason] = useState("");

  const allowedToDecide =
    canActAsApprover(currentUser, caseItem.involved_user_id) ||
    isSodConflict(currentUser, caseItem.involved_user_id);
  const sodBlocked = isSodConflict(currentUser, caseItem.involved_user_id);
  const isWaitingHitl1 = caseItem.state === "menunggu_keputusan";

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    if (!allowedToDecide || !isWaitingHitl1 || !reason.trim()) {
      return;
    }
    await onSubmitDecision({
      decision: selected,
      reason: reason.trim(),
    });
  };

  return (
    <section className="sekura-card p-5 space-y-4">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <span className="text-[11px] font-semibold uppercase tracking-wider text-[var(--sekura-ink-muted)]">
            Gerbang Manusia 1 (HITL 1)
          </span>
          <h2 className="text-base font-semibold text-[var(--sekura-ink)] mt-0.5">
            Keputusan Klasifikasi Kasus
          </h2>
        </div>
        {isWaitingHitl1 ? (
          <span className="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-xs font-semibold bg-[var(--sekura-status-warning-bg)] text-[var(--sekura-status-warning-fg)] border border-[var(--sekura-status-warning-border)]">
            <ShieldAlert className="w-3.5 h-3.5" />
            Perlu Keputusan
          </span>
        ) : (
          <span className="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-xs font-semibold bg-[var(--sekura-status-neutral-bg)] text-[var(--sekura-status-neutral-fg)] border border-[var(--sekura-border)]">
            <CheckCircle2 className="w-3.5 h-3.5" />
            Status: {caseItem.state}
          </span>
        )}
      </div>

      {!isWaitingHitl1 ? (
        <p className="text-xs text-[var(--sekura-ink-secondary)] leading-relaxed bg-[var(--sekura-surface-muted)] border border-[var(--sekura-border)] rounded-[var(--sekura-radius-sm)] p-3">
          {["dugaan", "investigasi"].includes(caseItem.state)
            ? "Selesaikan investigasi untuk membuka pilihan keputusan."
            : caseItem.known_at
              ? "Insiden telah ditetapkan. Waktu keputusan dan tenggat sudah terkunci."
              : "Kasus ditutup tanpa penetapan insiden."}
        </p>
      ) : (
        <form onSubmit={(e) => void handleSubmit(e)} className="space-y-4">
          {!allowedToDecide && (
            <p>Hanya CTO atau CEO / Legal yang dapat mengambil keputusan.</p>
          )}
          <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
            {decisionOptions.map((opt) => {
              const active = selected === opt.value;
              return (
                <label
                  key={opt.value}
                  className={`flex items-start gap-3 p-3 rounded-[var(--sekura-radius-sm)] border transition-colors cursor-pointer ${
                    active
                      ? `${opt.toneClass} ring-1 ring-current`
                      : "border-[var(--sekura-border)] bg-[var(--sekura-surface)] hover:bg-[var(--sekura-surface-muted)]"
                  } ${!allowedToDecide ? "opacity-60 cursor-not-allowed" : ""}`}
                >
                  <input
                    type="radio"
                    name="hitl1-decision"
                    value={opt.value}
                    checked={active}
                    disabled={!allowedToDecide || isSubmitting}
                    onChange={() => setSelected(opt.value)}
                    className="mt-0.5 cursor-pointer"
                  />
                  <div className="min-w-0">
                    <p className="text-sm font-semibold leading-snug">
                      {opt.label}
                    </p>
                    <p className="text-xs opacity-90 mt-0.5">
                      {opt.description}
                    </p>
                  </div>
                </label>
              );
            })}
          </div>

          <div>
            <label
              htmlFor="hitl1-reason"
              className="block text-xs font-semibold text-[var(--sekura-ink-secondary)] mb-1.5"
            >
              Alasan & Dasar Keputusan Manusia (Wajib Dicatat di Audit Log)
            </label>
            <textarea
              id="hitl1-reason"
              rows={3}
              required
              disabled={!allowedToDecide || isSubmitting}
              value={reason}
              onChange={(e) => setReason(e.target.value)}
              placeholder="Contoh: Ekspor ke tujuan eksternal tidak dikenal tanpa izin valid, ditetapkan sebagai insiden UU PDP."
              className="w-full rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border-strong)] bg-[var(--sekura-surface)] px-3 py-2 text-sm text-[var(--sekura-ink)] placeholder:text-[var(--sekura-ink-muted)] sekura-focus-ring disabled:bg-[var(--sekura-surface-muted)]"
            />
          </div>

          <button
            type="submit"
            disabled={!allowedToDecide || isSubmitting || !reason.trim()}
            className="w-full inline-flex items-center justify-center gap-2 px-4 py-2.5 text-sm font-semibold rounded-[var(--sekura-radius-sm)] bg-[var(--sekura-accent)] text-[var(--sekura-ink-inverse)] hover:bg-[var(--sekura-accent-hover)] disabled:opacity-50 disabled:cursor-not-allowed transition-colors cursor-pointer"
          >
            {sodBlocked ? (
              <>
                <Lock className="w-4 h-4" />
                Uji penolakan server (HTTP 403)
              </>
            ) : selected === "investigasi" ? (
              <>
                <RotateCcw className="w-4 h-4" />
                {isSubmitting ? "Memproses..." : "Kembalikan ke Investigasi"}
              </>
            ) : (
              <>
                <ShieldCheck className="w-4 h-4" />
                {isSubmitting
                  ? "Menyimpan Keputusan..."
                  : "Tetapkan Keputusan HITL 1"}
              </>
            )}
          </button>
        </form>
      )}
    </section>
  );
}
