import type { CasePriority, CaseSource, CaseState } from "../../types/sekura";

const stateConfig: Record<
  CaseState,
  { label: string; toneClass: string }
> = {
  dugaan: {
    label: "Dugaan",
    toneClass:
      "bg-[var(--sekura-status-neutral-bg)] text-[var(--sekura-status-neutral-fg)] border-[var(--sekura-status-neutral-border)]",
  },
  investigasi: {
    label: "Investigasi Agen",
    toneClass:
      "bg-[var(--sekura-status-info-bg)] text-[var(--sekura-status-info-fg)] border-[var(--sekura-status-info-border)]",
  },
  menunggu_keputusan: {
    label: "Menunggu HITL 1",
    toneClass:
      "bg-[var(--sekura-status-warning-bg)] text-[var(--sekura-status-warning-fg)] border-[var(--sekura-status-warning-border)]",
  },
  sah: {
    label: "Sah / Dilepaskan",
    toneClass:
      "bg-[var(--sekura-status-success-bg)] text-[var(--sekura-status-success-fg)] border-[var(--sekura-status-success-border)]",
  },
  nyaris_bocor: {
    label: "Nyaris Bocor (Diblokir)",
    toneClass:
      "bg-[var(--sekura-status-warning-bg)] text-[var(--sekura-status-warning-fg)] border-[var(--sekura-status-warning-border)]",
  },
  insiden: {
    label: "Insiden 3x24 Jam",
    toneClass:
      "bg-[var(--sekura-status-danger-bg)] text-[var(--sekura-status-danger-fg)] border-[var(--sekura-status-danger-border)]",
  },
  draf_disusun: {
    label: "Draf Disusun",
    toneClass:
      "bg-[var(--sekura-status-info-bg)] text-[var(--sekura-status-info-fg)] border-[var(--sekura-status-info-border)]",
  },
  menunggu_approval: {
    label: "Menunggu HITL 2",
    toneClass:
      "bg-[var(--sekura-status-warning-bg)] text-[var(--sekura-status-warning-fg)] border-[var(--sekura-status-warning-border)]",
  },
  disetujui: {
    label: "Siap Kirim (Disetujui)",
    toneClass:
      "bg-[var(--sekura-status-success-bg)] text-[var(--sekura-status-success-fg)] border-[var(--sekura-status-success-border)]",
  },
  terkirim: {
    label: "Terkirim",
    toneClass:
      "bg-[var(--sekura-status-success-bg)] text-[var(--sekura-status-success-fg)] border-[var(--sekura-status-success-border)]",
  },
  gagal_kirim: {
    label: "Gagal Kirim",
    toneClass:
      "bg-[var(--sekura-status-danger-bg)] text-[var(--sekura-status-danger-fg)] border-[var(--sekura-status-danger-border)]",
  },
};

export function StateBadge({ state }: { state: CaseState }) {
  const config = stateConfig[state] ?? {
    label: state,
    toneClass:
      "bg-[var(--sekura-status-neutral-bg)] text-[var(--sekura-status-neutral-fg)] border-[var(--sekura-status-neutral-border)]",
  };

  return (
    <span
      className={`inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-semibold border whitespace-nowrap ${config.toneClass}`}
    >
      {config.label}
    </span>
  );
}

export function PriorityBadge({ priority }: { priority: CasePriority }) {
  const styles: Record<CasePriority, string> = {
    normal:
      "bg-[var(--sekura-status-neutral-bg)] text-[var(--sekura-status-neutral-fg)] border-[var(--sekura-status-neutral-border)]",
    high: "bg-[var(--sekura-status-warning-bg)] text-[var(--sekura-status-warning-fg)] border-[var(--sekura-status-warning-border)]",
    critical:
      "bg-[var(--sekura-status-danger-bg)] text-[var(--sekura-status-danger-fg)] border-[var(--sekura-status-danger-border)]",
  };

  const labels: Record<CasePriority, string> = {
    normal: "Normal",
    high: "Tinggi",
    critical: "Kritis",
  };

  return (
    <span
      className={`inline-flex items-center px-2 py-0.5 rounded-[var(--sekura-radius-sm)] text-[11px] font-semibold border uppercase tracking-wide whitespace-nowrap ${styles[priority]}`}
    >
      {labels[priority]}
    </span>
  );
}

export function SourceBadge({ source }: { source: CaseSource }) {
  const labels: Record<CaseSource, string> = {
    export_gate: "Gerbang Ekspor",
    break_glass: "Break-Glass",
    manual_report: "Laporan Manual",
  };

  return (
    <span className="inline-flex items-center px-2 py-0.5 rounded-[var(--sekura-radius-sm)] text-xs font-medium bg-[var(--sekura-surface-muted)] text-[var(--sekura-ink-secondary)] border border-[var(--sekura-border)] whitespace-nowrap">
      {labels[source] ?? source}
    </span>
  );
}
