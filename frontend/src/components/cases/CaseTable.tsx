import { ChevronRight } from "lucide-react";
import type { Case } from "../../types/sekura";
import { Countdown72hBadge } from "./Countdown72hBadge";
import { PriorityBadge, SourceBadge, StateBadge } from "./StateBadge";

interface CaseTableProps {
  cases: Case[];
  onSelectCase: (caseId: string) => void;
}

export function CaseTable({ cases, onSelectCase }: CaseTableProps) {
  return (
    <div className="sekura-card overflow-hidden">
      <div className="overflow-x-auto">
        <table className="case-table w-full text-left border-collapse">
          <thead>
            <tr className="border-b border-[var(--sekura-border)] bg-[var(--sekura-surface-muted)] text-[11px] font-semibold uppercase tracking-wider text-[var(--sekura-ink-muted)]">
              <th className="px-4 py-3">ID Kasus · Ringkasan</th>
              <th className="px-4 py-3">Sumber</th>
              <th className="px-4 py-3">Status</th>
              <th className="px-4 py-3">Countdown 3x24 Jam</th>
              <th className="px-4 py-3">Diperbarui</th>
              <th className="px-4 py-3 text-right">Aksi</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-[var(--sekura-border)]">
            {cases.map((item) => (
              <tr
                key={item.id}
                onClick={() => onSelectCase(item.id)}
                className="hover:bg-[var(--sekura-surface-muted)] transition-colors cursor-pointer"
              >
                <td className="px-4 py-3.5 align-top max-w-md">
                  <div className="flex items-center gap-2 flex-wrap">
                    <PriorityBadge priority={item.priority} />
                    <span className="text-xs font-mono text-[var(--sekura-ink-muted)]">
                      {item.id.slice(0, 8)}
                    </span>
                  </div>
                  <p className="mt-1 text-sm font-semibold text-[var(--sekura-ink)] line-clamp-1">
                    {item.title}
                  </p>
                  <p className="mt-0.5 text-xs text-[var(--sekura-ink-secondary)] line-clamp-2">
                    {item.summary}
                  </p>
                </td>
                <td className="px-4 py-3.5 align-top">
                  <SourceBadge source={item.source} />
                </td>
                <td className="px-4 py-3.5 align-top">
                  <StateBadge state={item.state} />
                </td>
                <td className="px-4 py-3.5 align-top">
                  <Countdown72hBadge
                    knownAt={item.known_at}
                    deadlineAt={item.deadline_at}
                    state={item.state}
                  />
                </td>
                <td className="px-4 py-3.5 align-top text-xs text-[var(--sekura-ink-muted)] whitespace-nowrap">
                  {new Date(item.updated_at).toLocaleString("id-ID", {
                    dateStyle: "short",
                    timeStyle: "short",
                  })}
                </td>
                <td className="px-4 py-3.5 align-top text-right">
                  <button
                    type="button"
                    onClick={(e) => {
                      e.stopPropagation();
                      onSelectCase(item.id);
                    }}
                    className="inline-flex items-center gap-1 px-2.5 py-1.5 text-xs whitespace-nowrap font-semibold rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border-strong)] bg-[var(--sekura-surface)] text-[var(--sekura-ink)] hover:bg-[var(--sekura-accent-soft)] hover:text-[var(--sekura-accent)] hover:border-[var(--sekura-accent-border)] transition-colors cursor-pointer"
                  >
                    Buka Detail
                    <ChevronRight className="w-3.5 h-3.5" />
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
