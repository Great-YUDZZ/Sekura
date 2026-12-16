import { useState } from "react";
import {
  Activity,
  AlertCircle,
  CheckCircle2,
  ChevronDown,
  ChevronRight,
  Lock,
  Play,
  Terminal,
} from "lucide-react";
import type { AgentTrace, TraceEventType } from "../../types/sekura";

interface AgentTracePanelProps {
  traces: AgentTrace[];
  streamStatus: "idle" | "connecting" | "connected" | "closed" | "error";
  isStarting?: boolean;
  canStartInvestigation?: boolean;
  onStartInvestigation: () => Promise<void>;
}

const eventTypeLabels: Record<TraceEventType, string> = {
  thought: "Penalaran Agen",
  tool_call: "Pemanggilan Tool",
  tool_result: "Hasil Tool (Termasking)",
  conclusion: "Kesimpulan",
  error: "Kendala",
};

const eventToneClasses: Record<TraceEventType, string> = {
  thought:
    "bg-[var(--sekura-status-neutral-bg)] text-[var(--sekura-status-neutral-fg)] border-[var(--sekura-status-neutral-border)]",
  tool_call:
    "bg-[var(--sekura-status-info-bg)] text-[var(--sekura-status-info-fg)] border-[var(--sekura-status-info-border)]",
  tool_result:
    "bg-[var(--sekura-status-success-bg)] text-[var(--sekura-status-success-fg)] border-[var(--sekura-status-success-border)]",
  conclusion:
    "bg-[var(--sekura-status-warning-bg)] text-[var(--sekura-status-warning-fg)] border-[var(--sekura-status-warning-border)]",
  error:
    "bg-[var(--sekura-status-danger-bg)] text-[var(--sekura-status-danger-fg)] border-[var(--sekura-status-danger-border)]",
};

function prettyJson(raw?: string): string {
  if (!raw) return "";
  try {
    return JSON.stringify(JSON.parse(raw), null, 2);
  } catch {
    return raw;
  }
}

function TraceRow({ trace }: { trace: AgentTrace }) {
  const [expanded, setExpanded] = useState(
    trace.event_type === "tool_result" || trace.event_type === "conclusion",
  );
  const hasPayload = Boolean(trace.input_json || trace.output_json);

  return (
    <div className="border border-[var(--sekura-border)] rounded-[var(--sekura-radius-sm)] bg-[var(--sekura-surface)] p-3.5">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="flex flex-wrap items-center gap-2 min-w-0">
          <span className="text-xs font-mono font-semibold text-[var(--sekura-ink-muted)]">
            #{trace.step_number}
          </span>
          <span
            className={`inline-flex items-center px-2 py-0.5 rounded-[var(--sekura-radius-sm)] text-[11px] font-semibold border ${eventToneClasses[trace.event_type]}`}
          >
            {eventTypeLabels[trace.event_type]}
          </span>
          {trace.tool_name ? (
            <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-[var(--sekura-radius-sm)] text-xs font-mono bg-[var(--sekura-surface-muted)] text-[var(--sekura-ink)] border border-[var(--sekura-border)]">
              <Terminal className="w-3 h-3 text-[var(--sekura-ink-muted)]" />
              {trace.tool_name}
            </span>
          ) : null}
        </div>
        <span className="text-[11px] text-[var(--sekura-ink-muted)] whitespace-nowrap">
          {new Date(trace.created_at).toLocaleTimeString("id-ID")}
        </span>
      </div>

      <p className="mt-2 text-sm text-[var(--sekura-ink-secondary)] leading-relaxed break-words">
        {trace.message}
      </p>

      {hasPayload ? (
        <div className="mt-2.5">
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
            {expanded ? "Sembunyikan detail payload" : "Lihat input & output termasking"}
          </button>

          {expanded ? (
            <div className="mt-2 space-y-2">
              {trace.input_json ? (
                <div>
                  <p className="text-[11px] font-semibold uppercase tracking-wider text-[var(--sekura-ink-muted)] mb-1">
                    Input Parameter
                  </p>
                  <pre className="p-2.5 rounded-[var(--sekura-radius-sm)] bg-[var(--sekura-canvas-subtle)] border border-[var(--sekura-border)] text-xs font-mono text-[var(--sekura-ink)] overflow-x-auto">
                    {prettyJson(trace.input_json)}
                  </pre>
                </div>
              ) : null}
              {trace.output_json ? (
                <div>
                  <div className="flex items-center gap-1.5 mb-1">
                    <Lock className="w-3 h-3 text-[var(--sekura-status-success-fg)]" />
                    <p className="text-[11px] font-semibold uppercase tracking-wider text-[var(--sekura-status-success-fg)]">
                      Output Tool (Sudah Termasking / Bebas PII Mentah)
                    </p>
                  </div>
                  <pre className="p-2.5 rounded-[var(--sekura-radius-sm)] bg-[var(--sekura-canvas-subtle)] border border-[var(--sekura-status-success-border)] text-xs font-mono text-[var(--sekura-ink)] overflow-x-auto">
                    {prettyJson(trace.output_json)}
                  </pre>
                </div>
              ) : null}
            </div>
          ) : null}
        </div>
      ) : null}
    </div>
  );
}

export function AgentTracePanel({
  traces,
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
            Aliran SSE Terputus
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
            Jejak Investigasi Agen AI (5 Tool Terbatas)
          </h2>
          <p className="text-xs text-[var(--sekura-ink-muted)] mt-0.5">
            Agen hanya menerima statistik dan data termasking melalui masking layer deterministik.
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-3">
          {statusIndicator}
          {canStartInvestigation ? (
            <button
              type="button"
              disabled={isStarting}
              onClick={() => {
                void onStartInvestigation();
              }}
              className="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs font-semibold rounded-[var(--sekura-radius-sm)] bg-[var(--sekura-accent)] text-[var(--sekura-ink-inverse)] hover:bg-[var(--sekura-accent-hover)] disabled:opacity-60 transition-colors cursor-pointer"
            >
              <Play className="w-3.5 h-3.5" />
              {isStarting ? "Menjalankan..." : "Jalankan Investigasi"}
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
            Klik tombol Jalankan Investigasi untuk memulai penelusuran otomatis agen.
          </p>
        </div>
      ) : (
        <div className="space-y-3">
          {traces.map((trace) => (
            <TraceRow key={trace.id} trace={trace} />
          ))}
        </div>
      )}
    </section>
  );
}
