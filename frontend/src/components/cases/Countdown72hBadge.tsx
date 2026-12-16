import { useEffect, useState } from "react";
import { CheckCircle2, Clock, AlertTriangle } from "lucide-react";
import type { CaseState } from "../../types/sekura";

interface Countdown72hBadgeProps {
  knownAt?: string;
  deadlineAt?: string;
  state: CaseState;
}

function pad2(n: number): string {
  return String(Math.max(0, Math.floor(n))).padStart(2, "0");
}

function formatDuration(ms: number): string {
  const totalSeconds = Math.floor(ms / 1000);
  const hours = Math.floor(totalSeconds / 3600);
  const minutes = Math.floor((totalSeconds % 3600) / 60);
  const seconds = totalSeconds % 60;
  return `${pad2(hours)}j ${pad2(minutes)}m ${pad2(seconds)}d`;
}

export function Countdown72hBadge({
  knownAt,
  deadlineAt,
  state,
}: Countdown72hBadgeProps) {
  const [nowMs, setNowMs] = useState<number>(() => Date.now());

  const hasTimer = Boolean(knownAt && deadlineAt);
  const isCompleted = state === "terkirim" || state === "sah";

  useEffect(() => {
    if (!hasTimer || isCompleted) {
      return;
    }
    const interval = window.setInterval(() => {
      setNowMs(Date.now());
    }, 1000);
    return () => window.clearInterval(interval);
  }, [hasTimer, isCompleted]);

  if (state === "terkirim") {
    return (
      <span className="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-xs font-semibold border bg-[var(--sekura-status-success-bg)] text-[var(--sekura-status-success-fg)] border-[var(--sekura-status-success-border)] whitespace-nowrap">
        <CheckCircle2 className="w-3.5 h-3.5 shrink-0" />
        Terkirim (Selesai)
      </span>
    );
  }

  if (state === "sah" || state === "nyaris_bocor") {
    return (
      <span className="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-xs font-medium border bg-[var(--sekura-status-neutral-bg)] text-[var(--sekura-status-neutral-fg)] border-[var(--sekura-status-neutral-border)] whitespace-nowrap">
        <Clock className="w-3.5 h-3.5 shrink-0" />
        Bukan Insiden 72 Jam
      </span>
    );
  }

  if (!knownAt || !deadlineAt) {
    return (
      <span className="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-xs font-medium border bg-[var(--sekura-status-neutral-bg)] text-[var(--sekura-ink-muted)] border-[var(--sekura-border)] whitespace-nowrap">
        <Clock className="w-3.5 h-3.5 shrink-0" />
        72 Jam: Menunggu Kepastian
      </span>
    );
  }

  const deadlineMs = new Date(deadlineAt).getTime();
  if (Number.isNaN(deadlineMs)) {
    return (
      <span className="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-xs font-medium border bg-[var(--sekura-status-neutral-bg)] text-[var(--sekura-ink-muted)] border-[var(--sekura-border)] whitespace-nowrap">
        <Clock className="w-3.5 h-3.5 shrink-0" />
        72 Jam: Jadwal Tidak Valid
      </span>
    );
  }

  const remainingMs = deadlineMs - nowMs;

  if (remainingMs <= 0) {
    return (
      <span className="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-xs font-semibold border bg-[var(--sekura-status-danger-bg)] text-[var(--sekura-status-danger-fg)] border-[var(--sekura-status-danger-border)] whitespace-nowrap">
        <AlertTriangle className="w-3.5 h-3.5 shrink-0" />
        Lewat Batas 72 Jam
      </span>
    );
  }

  const hoursLeft = remainingMs / (1000 * 60 * 60);
  const isUrgent = hoursLeft < 24;
  const toneClass = isUrgent
    ? "bg-[var(--sekura-status-danger-bg)] text-[var(--sekura-status-danger-fg)] border-[var(--sekura-status-danger-border)]"
    : "bg-[var(--sekura-status-warning-bg)] text-[var(--sekura-status-warning-fg)] border-[var(--sekura-status-warning-border)]";

  return (
    <span
      title={`Diketahui: ${new Date(knownAt).toLocaleString("id-ID")} | Tenggat: ${new Date(deadlineAt).toLocaleString("id-ID")}`}
      className={`inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-xs font-semibold font-mono border whitespace-nowrap ${toneClass}`}
    >
      <Clock className="w-3.5 h-3.5 shrink-0" />
      {formatDuration(remainingMs)}
    </span>
  );
}
