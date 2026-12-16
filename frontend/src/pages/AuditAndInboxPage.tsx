import { useEffect, useState } from "react";
import { RefreshCw, ShieldCheck, ShieldAlert } from "lucide-react";
import { api, ApiError } from "../lib/api";
import type {
  AuditEvent,
  AuditVerifyResponse,
  DispatchedNotice,
} from "../types/sekura";
import { LoadingSkeleton } from "../components/boundary/LoadingSkeleton";
import { EmptyState } from "../components/boundary/EmptyState";
import { ErrorBanner } from "../components/boundary/ErrorBoundary";
import { DraftHashBadge } from "../components/draft/DraftHashBadge";
import { Inbox } from "../components/draft/SimulatedInboxDrawer";
import { Modal } from "../components/layout/UI";

function AuditTable({ events }: { events: AuditEvent[] }) {
  const [selected, show] = useState<AuditEvent>();
  const [limit, more] = useState(25);
  if (!events.length)
    return (
      <EmptyState
        title="Belum ada entri audit"
        description="Aktivitas yang dicatat server akan muncul di sini."
      />
    );
  return (
    <div className="sekura-card overflow-hidden">
      <div className="overflow-x-auto">
        <table className="data">
          <thead>
            <tr>
              {[
                "Waktu",
                "Aktor",
                "Peran",
                "Aksi",
                "ID kasus",
                "prev_hash",
                "event_hash",
                "Detail",
              ].map((x) => (
                <th key={x}>{x}</th>
              ))}
            </tr>
          </thead>
          <tbody>
            {events.slice(0, limit).map((e) => (
              <tr key={e.id}>
                <td className="font-mono text-xs">
                  {new Date(e.created_at).toLocaleString("id-ID")}
                </td>
                <td>{e.actor_id}</td>
                <td>{e.actor_role}</td>
                <td>
                  <code>{e.action}</code>
                </td>
                <td>
                  {e.case_id ? (
                    <a
                      href={"/cases/" + encodeURIComponent(e.case_id)}
                      className="underline"
                    >
                      {e.case_id.slice(0, 8)}
                    </a>
                  ) : (
                    "—"
                  )}
                </td>
                <td>
                  <code>
                    {e.prev_hash ? e.prev_hash.slice(0, 9) + "…" : "Genesis"}
                  </code>
                </td>
                <td>
                  <code>{e.event_hash.slice(0, 9)}…</code>
                </td>
                <td>
                  <button className="btn" onClick={() => show(e)}>
                    Detail
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      {events.length > limit && (
        <button className="btn m-4" onClick={() => more(limit + 25)}>
          Muat lainnya
        </button>
      )}
      {selected && (
        <Modal title="Detail audit" close={() => show(undefined)}>
          <b>{selected.action}</b>
          <p>ID kasus · {selected.case_id ?? "—"}</p>
          {(["prev_hash", "event_hash"] as const).map((k) => (
            <div key={k}>
              <p>{k}</p>
              {selected[k] ? (
                <>
                  <code className="block text-xs my-2 select-all">
                    {selected[k]}
                  </code>
                  <DraftHashBadge contentHash={selected[k]} />
                </>
              ) : (
                "Genesis"
              )}
            </div>
          ))}
          <pre className="overflow-auto bg-gray-50 p-4 text-xs">
            {selected.payload_json}
          </pre>
        </Modal>
      )}
    </div>
  );
}
export function AuditAndInboxPage() {
  const [tab, setTab] = useState(0);
  const [verification, setVerification] = useState<
    AuditVerifyResponse & { time: string }
  >();
  const [events, setEvents] = useState<AuditEvent[]>([]);
  const [notices, setNotices] = useState<DispatchedNotice[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [revision, reload] = useState(0);
  useEffect(() => {
    let active = true;
    setLoading(true);
    setError("");
    setVerification(undefined);
    Promise.all([
      api
        .verifyAuditChain()
        .then((res) => ({ ...res, time: new Date().toLocaleString("id-ID") })),
      api.listAudit(),
      api.listInbox(),
    ])
      .then(([v, a, i]) => {
        if (!active) return;
        setVerification(v);
        setEvents([...(a.events ?? [])].reverse());
        setNotices(i.notices ?? []);
      })
      .catch((e) => {
        if (active)
          setError(
            e instanceof ApiError ? e.message : "Gagal menghubungi server.",
          );
      })
      .finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, [revision]);
  const refresh = () => reload(revision + 1);
  return (
    <div className="stack">
      <div className="heading">
        <div>
          <h1>Audit Log & Inbox</h1>
          <p>
            Rantai SHA-256 menghubungkan setiap entri. Pada PostgreSQL, trigger
            mencegah perubahan dan penghapusan entri.
          </p>
        </div>
        <button className="btn" disabled={loading} onClick={refresh}>
          <RefreshCw className={loading ? "animate-spin" : ""} />
          {loading ? "Memeriksa…" : "Verifikasi Ulang"}
        </button>
      </div>
      {loading ? (
        <LoadingSkeleton />
      ) : error ? (
        <ErrorBanner message={error} onRetry={refresh} />
      ) : (
        verification && (
          <>
            <div
              role="status"
              className={
                "feedback heading " + (verification.valid ? "" : "danger")
              }
            >
              <div className="actions">
                {verification.valid ? <ShieldCheck /> : <ShieldAlert />}
                <b>
                  {verification.valid
                    ? "VALID"
                    : "TIDAK VALID · Indeks " + verification.broken_index}
                </b>{" "}
                · {verification.total_events} event {verification.reason}
              </div>
              <time className="font-mono text-xs">
                Diperiksa {verification.time}
              </time>
            </div>
            <div className="tabs w-fit">
              {[
                "Audit Log (" + events.length + ")",
                "Inbox Simulasi (" + notices.length + ")",
              ].map((label, i) => (
                <button
                  key={i}
                  aria-pressed={tab === i}
                  onClick={() => setTab(i)}
                >
                  {label}
                </button>
              ))}
            </div>
            {tab === 0 ? (
              <AuditTable events={events} />
            ) : (
              <>
                <p className="muted">
                  Inbox hanya memuat pengiriman berhasil. Periksa status gagal
                  kirim di Dashboard Kasus.
                </p>
                <Inbox notices={notices} />
              </>
            )}
          </>
        )
      )}
    </div>
  );
}
