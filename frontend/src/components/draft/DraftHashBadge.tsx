import { useState } from "react";
import { Check, Copy, Hash, ShieldCheck, ShieldAlert } from "lucide-react";

interface DraftHashBadgeProps {
  contentHash: string;
  approvedHash?: string;
}

export function DraftHashBadge({
  contentHash,
  approvedHash,
}: DraftHashBadgeProps) {
  const [copied, setCopied] = useState(false);

  const [showFull, setFull] = useState(false);
  const shortHash = contentHash
    ? `${contentHash.slice(0, 12)}...${contentHash.slice(-6)}`
    : "-";
  const hasApprovedMatch = Boolean(
    approvedHash && approvedHash === contentHash,
  );
  const hasMismatch = Boolean(approvedHash && approvedHash !== contentHash);

  const handleCopy = async () => {
    if (!contentHash) return;
    try {
      await navigator.clipboard.writeText(contentHash);
      setCopied(true);
      window.setTimeout(() => setCopied(false), 1800);
    } catch {
      setFull(true);
    }
  };

  return (
    <div className="inline-flex flex-wrap items-center gap-2">
      <span
        title={`SHA-256: ${contentHash}`}
        className="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-[var(--sekura-radius-sm)] text-xs font-mono bg-[var(--sekura-surface-muted)] text-[var(--sekura-ink-secondary)] border border-[var(--sekura-border)]"
      >
        <Hash className="w-3.5 h-3.5 text-[var(--sekura-ink-muted)]" />
        <button
          type="button"
          aria-expanded={showFull}
          onClick={() => setFull(!showFull)}
          aria-label="Tampilkan atau sembunyikan hash lengkap"
        >
          {shortHash}
        </button>
        <button
          type="button"
          onClick={() => {
            void handleCopy();
          }}
          aria-label="Salin hash SHA-256"
          className="ml-1 text-[var(--sekura-ink-muted)] hover:text-[var(--sekura-ink)] cursor-pointer"
        >
          {copied ? (
            <Check className="w-3.5 h-3.5 text-[var(--sekura-status-success-fg)]" />
          ) : (
            <Copy className="w-3.5 h-3.5" />
          )}
        </button>
      </span>

      {showFull && (
        <code className="block w-full text-xs select-all break-all">
          {contentHash}
        </code>
      )}
      {hasApprovedMatch ? (
        <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[11px] font-semibold bg-[var(--sekura-status-success-bg)] text-[var(--sekura-status-success-fg)] border border-[var(--sekura-status-success-border)]">
          <ShieldCheck className="w-3 h-3" />
          Hash Cocok dengan Approval
        </span>
      ) : null}

      {hasMismatch ? (
        <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[11px] font-semibold bg-[var(--sekura-status-warning-bg)] text-[var(--sekura-status-warning-fg)] border border-[var(--sekura-status-warning-border)]">
          <ShieldAlert className="w-3 h-3" />
          Hash Berubah (Perlu Approval Ulang)
        </span>
      ) : null}
    </div>
  );
}
