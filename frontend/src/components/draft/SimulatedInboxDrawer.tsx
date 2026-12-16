import { Download, RefreshCw } from "lucide-react";
import { api } from "../../lib/api";
import type { DispatchedNotice } from "../../types/sekura";
import { Modal } from "../layout/UI";
import { DraftHashBadge } from "./DraftHashBadge";
import { LoadingSkeleton } from "../boundary/LoadingSkeleton";
import { EmptyState } from "../boundary/EmptyState";

export function Inbox({ notices }: { notices: DispatchedNotice[] }) {
  return notices.length === 0 ? (
    <EmptyState
      title="Inbox simulasi kosong"
      description="Surat yang berhasil dikirim Dispatcher akan muncul di sini."
    />
  ) : (
    <div className="space-y-3">
      {notices.map((n) => (
        <details key={n.id} className="sekura-card p-5">
          <summary>
            <span className="tag ok mr-3">Terkirim</span>
            <b>{n.subject}</b>
            <span className="block muted mt-2">
              {n.recipient_type === "regulator" ? "Regulator" : "Subjek Data"} ·{" "}
              {n.recipient_addr} ·{" "}
              <time className="font-mono text-xs">
                {new Date(n.dispatched_at).toLocaleString("id-ID")}
              </time>
            </span>
          </summary>
          <div className="space-y-4 mt-5">
            <p className="muted text-xs">
              SHA-256 diverifikasi Dispatcher sebelum pengiriman
            </p>
            <DraftHashBadge contentHash={n.content_hash} />
            <pre className="whitespace-pre-wrap! wrap-anywhere! bg-gray-50 p-4 text-sm">
              {n.body_markdown}
            </pre>
            <a className="btn" href={api.getDraftPdfUrl(n.draft_id)} download>
              <Download />
              Unduh PDF
            </a>
          </div>
        </details>
      ))}
    </div>
  );
}
interface Props {
  open: boolean;
  onClose: () => void;
  notices: DispatchedNotice[];
  loading: boolean;
  filterCaseId: string;
  onRefresh: () => Promise<void>;
  error?: string;
}
export function SimulatedInboxDrawer({
  open,
  onClose,
  notices,
  loading,
  filterCaseId,
  onRefresh,
  error,
}: Props) {
  if (!open) return null;
  return (
    <Modal title="Inbox Simulasi" drawer close={onClose}>
      <button disabled={loading} className="btn" onClick={onRefresh}>
        <RefreshCw />
        Muat ulang
      </button>
      {loading ? (
        <LoadingSkeleton />
      ) : error ? (
        <p className="error" role="alert">
          {error}
        </p>
      ) : (
        <Inbox notices={notices.filter((n) => n.case_id === filterCaseId)} />
      )}
    </Modal>
  );
}
