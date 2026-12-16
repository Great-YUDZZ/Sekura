import { redact, prettyJson } from "../../lib/trace";

import {
  Activity,
  AlertCircle,
  CheckCircle2,
  ChevronDown,
  Play,
} from "lucide-react";
import type { AgentTrace, TraceEventType } from "../../types/sekura";

interface AgentTracePanelProps {
  traces: AgentTrace[];
  draftMode?: boolean;
  disabled?: boolean;
  streamStatus: "idle" | "connecting" | "connected" | "closed" | "error";
  isStarting?: boolean;
  canStartInvestigation?: boolean;
  onStartInvestigation: () => Promise<void>;
}

const eventTypeLabels: Record<TraceEventType, string> = {
  thought: "Penalaran Agen",
  tool_call: "Panggilan",
  tool_result: "Berhasil",
  conclusion: "Kesimpulan",
  error: "Kendala",
};

function TraceRow({ trace }: { trace: AgentTrace }) {
  const failed =
    trace.event_type === "error" || /"error"\s*:/.test(trace.output_json ?? "");
  const payload = trace.input_json || trace.output_json;
  const row = (
    <>
      <time>{new Date(trace.created_at).toLocaleTimeString("id-ID")}</time>
      <span
        className={
          failed
            ? "error"
            : trace.event_type === "tool_result"
              ? "text-emerald-700"
              : ""
        }
      >
        {failed ? "Gagal" : eventTypeLabels[trace.event_type]}
      </span>
      {trace.tool_name && <code>{trace.tool_name}</code>}
    </>
  );
  return payload ? (
    <details>
      <summary>
        {row}
        <ChevronDown size={15} />
      </summary>
      <div>
        <p className="muted text-xs mb-2">
          {trace.input_json ? "Parameter" : "Hasil tool"} · JSON tersamarkan
        </p>
        <pre>{prettyJson(payload)}</pre>
      </div>
    </details>
  ) : (
    <div>
      <div className="trace-head">{row}</div>
      <p>
        {failed
          ? "Agen mengalami kendala. Periksa status investigasi."
          : redact(trace.message)}
      </p>
    </div>
  );
}

export function AgentTracePanel({
  traces,
  draftMode,
  disabled,
  streamStatus,
  isStarting = false,
  canStartInvestigation = true,
  onStartInvestigation,
}: AgentTracePanelProps) {
  const statusIndicator = (() => {
    switch (streamStatus) {
      case "connected":
        return (
          <span className="inline-flex items-center gap-1.5 text-xs font-semibold text-[var(--sekura-status-success-fg)]">
            <Activity className="w-3.5 h-3.5" />
            SSE Aktif (Live)
          </span>
        );
      case "connecting":
        return (
          <span className="inline-flex items-center gap-1.5 text-xs font-medium text-[var(--sekura-status-info-fg)]">
            <Activity className="w-3.5 h-3.5" />
            Menghubungkan SSE...
          </span>
        );
      case "error":
        return (
          <span className="inline-flex items-center gap-1.5 text-xs font-medium text-[var(--sekura-status-warning-fg)]">
            <AlertCircle className="w-3.5 h-3.5" />
            SSE terputus · Segarkan jika tidak tersambung kembali
          </span>
        );
      case "closed":
        return (
          <span className="inline-flex items-center gap-1.5 text-xs font-medium text-[var(--sekura-ink-muted)]">
            <CheckCircle2 className="w-3.5 h-3.5" />
            Selesai
          </span>
        );
      default:
        return (
          <span className="text-xs text-[var(--sekura-ink-muted)]">
            Siap dipantau
          </span>
        );
    }
  })();

  return (
    <section className="sekura-card p-5 space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h2 className="text-base font-semibold text-[var(--sekura-ink)]">
            Agent Trace — Zero-PII
          </h2>
          <p className="text-xs text-[var(--sekura-ink-muted)] mt-0.5">
            Hasil tool melewati lapisan masking. Jejak terbaru tampil paling
            atas.
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-3">
          {statusIndicator}
          {canStartInvestigation ? (
            <button
              type="button"
              disabled={isStarting || disabled}
              onClick={() => {
                void onStartInvestigation();
              }}
              className="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs font-semibold rounded-[var(--sekura-radius-sm)] bg-[var(--sekura-accent)] text-[var(--sekura-ink-inverse)] hover:bg-[var(--sekura-accent-hover)] disabled:opacity-60 transition-colors cursor-pointer"
            >
              <Play className="w-3.5 h-3.5" />
              {isStarting
                ? "Menjalankan..."
                : draftMode
                  ? "Susun Draf"
                  : "Mulai Investigasi"}
            </button>
          ) : null}
        </div>
      </div>

      {traces.length === 0 ? (
        <div className="rounded-[var(--sekura-radius-sm)] border border-dashed border-[var(--sekura-border-strong)] bg-[var(--sekura-surface-muted)] p-6 text-center">
          <p className="text-sm font-medium text-[var(--sekura-ink-secondary)]">
            Belum ada jejak investigasi untuk kasus ini.
          </p>
          <p className="text-xs text-[var(--sekura-ink-muted)] mt-1">
            Jejak akan muncul saat agen mulai bekerja.
          </p>
        </div>
      ) : (
        <div className="trace-list" tabIndex={0} aria-label="Jejak agen">
          {[...traces].reverse().map((trace) => (
            <TraceRow key={trace.id} trace={trace} />
          ))}
        </div>
      )}
    </section>
  );
}
