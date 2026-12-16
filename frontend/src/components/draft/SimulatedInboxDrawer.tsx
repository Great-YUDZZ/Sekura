import { Inbox, RefreshCw, X } from "lucide-react";
import type { DispatchedNotice } from "../../types/sekura";
import { EmptyState } from "../boundary/EmptyState";
import { LoadingSkeleton } from "../boundary/LoadingSkeleton";
import { DraftHashBadge } from "./DraftHashBadge";

interface SimulatedInboxDrawerProps {
  open: boolean;
  onClose: () => void;
  notices: DispatchedNotice[];
  loading?: boolean;
  filterCaseId?: string;
  onRefresh?: () => Promise<void>;
}

export function SimulatedInboxDrawer({
  open,
  onClose,
  notices,
  loading = false,
  filterCaseId,
  onRefresh,
}: SimulatedInboxDrawerProps) {
  if (!open) return null;

  const visibleNotices = filterCaseId
    ? notices.filter((n) => n.case_id === filterCaseId)
    : notices;

  return (
    <div className="fixed inset-0 z-50 flex justify-end">
      <div className="fixed inset-0 bg-black/40" onClick={onClose} />
      <aside
        aria-label="Inbox Simulasi Regulator dan Subjek Data"
        className="relative z-10 w-full max-w-xl bg-[var(--sekura-surface)] border-l border-[var(--sekura-border)] h-full flex flex-col shadow-[var(--sekura-shadow-md)]"
      >
        <div className="px-5 py-4 border-b border-[var(--sekura-border)] flex items-center justify-between gap-3">
          <div className="flex items-center gap-2.5 min-w-0">
            <Inbox className="w-5 h-5 text-[var(--sekura-accent)] shrink-0" />
            <div className="min-w-0">
              <h2 className="text-base font-semibold text-[var(--sekura-ink)] truncate">
                Inbox Simulasi Pengiriman Surat
              </h2>
              <p className="text-xs text-[var(--sekura-ink-muted)] truncate">
                Komdigi / Lembaga PDP & Subjek Data Terdampak
              </p>
            </div>
          </div>

          <div className="flex items-center gap-2">
            {onRefresh ? (
              <button
                type="button"
                onClick={() => {
                  void onRefresh();
                }}
                aria-label="Muat ulang inbox"
                className="p-2 rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border)] text-[var(--sekura-ink-secondary)] hover:bg-[var(--sekura-surface-muted)] cursor-pointer"
              >
                <RefreshCw className="w-4 h-4" />
              </button>
            ) : null}
            <button
              type="button"
              onClick={onClose}
              aria-label="Tutup drawer inbox"
              className="p-2 rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border)] text-[var(--sekura-ink-secondary)] hover:bg-[var(--sekura-surface-muted)] cursor-pointer"
            >
              <X className="w-4 h-4" />
            </button>
          </div>
        </div>

        <div className="flex-1 overflow-y-auto p-5 space-y-4">
          {loading ? (
            <LoadingSkeleton variant="cards" rows={3} />
          ) : visibleNotices.length === 0 ? (
            <EmptyState
              title="Belum ada surat terkirim"
              description="Surat pemberitahuan yang telah disetujui pada HITL 2 dan dikirim oleh Dispatcher akan muncul di sini."
            />
          ) : (
            visibleNotices.map((notice) => (
              <article
                key={notice.id}
                className="sekura-card p-4 space-y-3 bg-[var(--sekura-canvas)]"
              >
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <span className="px-2 py-0.5 rounded-full text-[11px] font-semibold uppercase bg-[var(--sekura-accent-soft)] text-[var(--sekura-accent)] border border-[var(--sekura-accent-border)]">
                    {notice.recipient_type === "regulator"
                      ? "Regulator (Komdigi)"
                      : "Subjek Data"}
                  </span>
                  <span className="text-xs text-[var(--sekura-ink-muted)]">
                    {new Date(notice.dispatched_at).toLocaleString("id-ID")}
                  </span>
                </div>

                <div>
                  <p className="text-xs text-[var(--sekura-ink-muted)]">
                    Kepada: <span className="font-medium text-[var(--sekura-ink)]">{notice.recipient_addr}</span>
                  </p>
                  <h3 className="text-sm font-semibold text-[var(--sekura-ink)] mt-1">
                    {notice.subject}
                  </h3>
                </div>

                <DraftHashBadge contentHash={notice.content_hash} />

                <pre className="p-3 rounded-[var(--sekura-radius-sm)] bg-[var(--sekura-surface)] border border-[var(--sekura-border)] text-xs font-mono text-[var(--sekura-ink-secondary)] whitespace-pre-wrap break-words max-h-64 overflow-y-auto">
                  {notice.body_markdown}
                </pre>
              </article>
            ))
          )}
        </div>
      </aside>
    </div>
  );
}
