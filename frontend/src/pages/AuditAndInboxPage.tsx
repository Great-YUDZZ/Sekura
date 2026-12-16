import { useCallback, useEffect, useState } from "react";
import {
  ChevronDown,
  ChevronRight,
  Inbox,
  RefreshCw,
  ShieldAlert,
  ShieldCheck,
} from "lucide-react";
import { ApiError, api } from "../lib/api";
import type {
  AuditEvent,
  AuditVerifyResponse,
  DispatchedNotice,
} from "../types/sekura";
import { LoadingSkeleton } from "../components/boundary/LoadingSkeleton";
import { EmptyState } from "../components/boundary/EmptyState";
import { ErrorBanner } from "../components/boundary/ErrorBoundary";
import { DraftHashBadge } from "../components/draft/DraftHashBadge";

function AuditRow({ event }: { event: AuditEvent }) {
  const [expanded, setExpanded] = useState(false);

  return (
    <tr className="hover:bg-[var(--sekura-surface-muted)] transition-colors">
      <td className="px-4 py-3 align-top text-xs text-[var(--sekura-ink-muted)] whitespace-nowrap">
        {new Date(event.created_at).toLocaleString("id-ID", {
          dateStyle: "short",
          timeStyle: "medium",
        })}
      </td>
      <td className="px-4 py-3 align-top text-xs">
        <p className="font-semibold text-[var(--sekura-ink)]">{event.actor_role}</p>
        <p className="font-mono text-[11px] text-[var(--sekura-ink-muted)]">
          {event.actor_id.slice(0, 10)}
        </p>
      </td>
      <td className="px-4 py-3 align-top text-xs">
        <span className="inline-flex px-2 py-0.5 rounded-[var(--sekura-radius-sm)] font-mono font-semibold bg-[var(--sekura-surface-muted)] border border-[var(--sekura-border)] text-[var(--sekura-ink)]">
          {event.action}
        </span>
        {event.case_id ? (
          <p className="mt-1 font-mono text-[11px] text-[var(--sekura-ink-muted)]">
            Kasus: {event.case_id.slice(0, 8)}
          </p>
        ) : null}
      </td>
      <td className="px-4 py-3 align-top text-xs font-mono text-[var(--sekura-ink-secondary)]">
        <p title={`Prev: ${event.prev_hash}`}>
          prev: {event.prev_hash ? `${event.prev_hash.slice(0, 10)}...` : "GENESIS"}
        </p>
        <p title={`Hash: ${event.event_hash}`} className="text-[var(--sekura-ink)]">
          curr: {event.event_hash.slice(0, 10)}...
        </p>
      </td>
      <td className="px-4 py-3 align-top text-xs">
        <button
          type="button"
          onClick={() => setExpanded((v) => !v)}
          className="inline-flex items-center gap-1 text-xs font-medium text-[var(--sekura-accent)] hover:underline cursor-pointer"
        >
          {expanded ? (
            <ChevronDown className="w-3.5 h-3.5" />
          ) : (
            <ChevronRight className="w-3.5 h-3.5" />
          )}
          Payload
        </button>
        {expanded ? (
          <pre className="mt-2 p-2.5 rounded-[var(--sekura-radius-sm)] bg-[var(--sekura-canvas-subtle)] border border-[var(--sekura-border)] text-[11px] font-mono text-[var(--sekura-ink)] max-w-md overflow-x-auto">
            {event.payload_json}
          </pre>
        ) : null}
      </td>
    </tr>
  );
}

export function AuditAndInboxPage() {
  const [activeTab, setActiveTab] = useState<"audit" | "inbox">("audit");
  const [events, setEvents] = useState<AuditEvent[]>([]);
  const [verifyResult, setVerifyResult] = useState<AuditVerifyResponse | null>(
    null,
  );
  const [notices, setNotices] = useState<DispatchedNotice[]>([]);
  const [loading, setLoading] = useState(true);
  const [verifying, setVerifying] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const loadAll = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const [auditRes, verifyRes, inboxRes] = await Promise.all([
        api.listAudit(),
        api.verifyAuditChain(),
        api.listInbox(),
      ]);
      setEvents(auditRes.events ?? []);
      setVerifyResult(verifyRes);
      setNotices(inboxRes.notices ?? []);
    } catch (err) {
      setError(
        err instanceof ApiError
          ? err.message
          : "Gagal memuat log audit dan inbox simulasi.",
      );
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void loadAll();
  }, [loadAll]);

  const handleVerifyChain = async () => {
    setVerifying(true);
    try {
      const res = await api.verifyAuditChain();
      setVerifyResult(res);
    } catch (err) {
      setError(
        err instanceof ApiError
          ? err.message
          : "Gagal memverifikasi integritas rantai hash.",
      );
    } finally {
      setVerifying(false);
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div>
          <h1 className="text-xl font-bold text-[var(--sekura-ink)]">
            Audit Log Append-Only & Inbox Simulasi
          </h1>
          <p className="text-sm text-[var(--sekura-ink-muted)] mt-1">
            Setiap keputusan manusia, persetujuan hash draf, dan pengiriman surat dirangkai menggunakan hash berantai SHA-256.
          </p>
        </div>

        <button
          type="button"
          onClick={() => {
            void loadAll();
          }}
          className="inline-flex items-center gap-1.5 px-3 py-2 text-xs font-semibold rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border-strong)] bg-[var(--sekura-surface)] text-[var(--sekura-ink-secondary)] hover:bg-[var(--sekura-surface-muted)] cursor-pointer"
        >
          <RefreshCw className="w-3.5 h-3.5" />
          Muat Ulang Semua
        </button>
      </div>

      {/* Status Verifikasi Rantai Hash */}
      {verifyResult ? (
        <div
          role="status"
          className={`rounded-[var(--sekura-radius-md)] border p-4 flex flex-wrap items-center justify-between gap-3 ${
            verifyResult.valid
              ? "border-[var(--sekura-status-success-border)] bg-[var(--sekura-status-success-bg)] text-[var(--sekura-status-success-fg)]"
              : "border-[var(--sekura-status-danger-border)] bg-[var(--sekura-status-danger-bg)] text-[var(--sekura-status-danger-fg)]"
          }`}
        >
          <div className="flex items-start gap-3 min-w-0 flex-1">
            {verifyResult.valid ? (
              <ShieldCheck className="w-5 h-5 shrink-0 mt-0.5" />
            ) : (
              <ShieldAlert className="w-5 h-5 shrink-0 mt-0.5" />
            )}
            <div className="min-w-0">
              <p className="text-sm font-bold">
                {verifyResult.valid
                  ? `Rantai Hash Audit Terverifikasi (${verifyResult.checked_count} entri)`
                  : `Integritas Rantai Hash Terputus${verifyResult.broken_at_id ? ` di ${verifyResult.broken_at_id}` : ""}`}
              </p>
              <p className="text-xs mt-0.5">{verifyResult.message}</p>
              {verifyResult.last_hash ? (
                <p className="text-[11px] font-mono mt-1 opacity-85 truncate">
                  Hash Terakhir: {verifyResult.last_hash}
                </p>
              ) : null}
            </div>
          </div>

          <button
            type="button"
            disabled={verifying}
            onClick={() => {
              void handleVerifyChain();
            }}
            className="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs font-semibold rounded-[var(--sekura-radius-sm)] bg-[var(--sekura-surface)] border border-current hover:bg-[var(--sekura-surface-muted)] disabled:opacity-60 cursor-pointer shrink-0"
          >
            <RefreshCw className="w-3.5 h-3.5" />
            {verifying ? "Memverifikasi..." : "Verifikasi Ulang Rantai Hash"}
          </button>
        </div>
      ) : null}

      {error ? (
        <ErrorBanner
          title="Gagal Memuat Audit & Inbox"
          message={error}
          onRetry={() => {
            void loadAll();
          }}
        />
      ) : null}

      <div className="flex flex-wrap gap-2 border-b border-[var(--sekura-border)] pb-3">
        <button
          type="button"
          onClick={() => setActiveTab("audit")}
          className={`px-3.5 py-2 text-xs font-semibold rounded-[var(--sekura-radius-sm)] border transition-colors cursor-pointer ${
            activeTab === "audit"
              ? "bg-[var(--sekura-accent)] text-[var(--sekura-ink-inverse)] border-[var(--sekura-accent)]"
              : "bg-[var(--sekura-surface)] text-[var(--sekura-ink-secondary)] border-[var(--sekura-border-strong)] hover:bg-[var(--sekura-surface-muted)]"
          }`}
        >
          Jejak Audit Log ({events.length})
        </button>
        <button
          type="button"
          onClick={() => setActiveTab("inbox")}
          className={`inline-flex items-center gap-1.5 px-3.5 py-2 text-xs font-semibold rounded-[var(--sekura-radius-sm)] border transition-colors cursor-pointer ${
            activeTab === "inbox"
              ? "bg-[var(--sekura-accent)] text-[var(--sekura-ink-inverse)] border-[var(--sekura-accent)]"
              : "bg-[var(--sekura-surface)] text-[var(--sekura-ink-secondary)] border-[var(--sekura-border-strong)] hover:bg-[var(--sekura-surface-muted)]"
          }`}
        >
          <Inbox className="w-3.5 h-3.5" />
          Inbox Regulator & Subjek ({notices.length})
        </button>
      </div>

      {loading ? (
        <LoadingSkeleton variant="table" rows={5} />
      ) : activeTab === "audit" ? (
        events.length === 0 ? (
          <EmptyState
            title="Belum ada entri audit"
            description="Semua aktivitas gerbang ekspor, investigasi, keputusan HITL, dan pengiriman surat akan tercatat di sini."
          />
        ) : (
          <div className="sekura-card overflow-hidden">
            <div className="overflow-x-auto">
              <table className="w-full text-left border-collapse">
                <thead>
                  <tr className="border-b border-[var(--sekura-border)] bg-[var(--sekura-surface-muted)] text-[11px] font-semibold uppercase tracking-wider text-[var(--sekura-ink-muted)]">
                    <th className="px-4 py-3">Waktu</th>
                    <th className="px-4 py-3">Aktor</th>
                    <th className="px-4 py-3">Aksi</th>
                    <th className="px-4 py-3">Rantai Hash</th>
                    <th className="px-4 py-3">Detail</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-[var(--sekura-border)]">
                  {events.map((event) => (
                    <AuditRow key={event.id} event={event} />
                  ))}
                </tbody>
              </table>
            </div>
          </div>
        )
      ) : notices.length === 0 ? (
        <EmptyState
          icon={<Inbox className="w-5 h-5" />}
          title="Inbox simulasi masih kosong"
          description="Setelah surat pemberitahuan disetujui di HITL 2 dan dikirim oleh Dispatcher, salinan surat resmi akan muncul di sini."
        />
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
          {notices.map((notice) => (
            <article key={notice.id} className="sekura-card p-5 space-y-3">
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
                  Tujuan:{" "}
                  <span className="font-semibold text-[var(--sekura-ink)]">
                    {notice.recipient_addr}
                  </span>
                </p>
                <h2 className="text-sm font-bold text-[var(--sekura-ink)] mt-1">
                  {notice.subject}
                </h2>
              </div>

              <DraftHashBadge contentHash={notice.content_hash} />

              <pre className="p-3 rounded-[var(--sekura-radius-sm)] bg-[var(--sekura-canvas)] border border-[var(--sekura-border)] text-xs font-mono text-[var(--sekura-ink-secondary)] whitespace-pre-wrap break-words max-h-60 overflow-y-auto">
                {notice.body_markdown}
              </pre>
            </article>
          ))}
        </div>
      )}
    </div>
  );
}
