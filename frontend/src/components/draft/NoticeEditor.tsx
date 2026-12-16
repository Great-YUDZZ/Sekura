import { previewHash } from "../../lib/draftHash";
import { useEffect, useState, type FormEvent } from "react";
import { FileText, Save } from "lucide-react";
import type { NoticeDraft, UpdateDraftPayload } from "../../types/sekura";
import { DraftHashBadge } from "./DraftHashBadge";

interface NoticeEditorProps {
  draft: NoticeDraft;
  readOnly?: boolean;
  approvedHash?: string;
  isSaving?: boolean;
  onDirtyChange?: (dirty: boolean) => void;
  onSaveDraft: (draftId: string, payload: UpdateDraftPayload) => Promise<void>;
}

export function NoticeEditor({
  draft,
  readOnly,
  approvedHash,
  isSaving = false,
  onDirtyChange,
  onSaveDraft,
}: NoticeEditorProps) {
  const [recipientAddr, setRecipientAddr] = useState(draft.recipient_addr);
  const [subject, setSubject] = useState(draft.subject);
  const [bodyMarkdown, setBodyMarkdown] = useState(draft.body_markdown);

  useEffect(() => {
    setRecipientAddr(draft.recipient_addr);
    setSubject(draft.subject);
    setBodyMarkdown(draft.body_markdown);
  }, [
    draft.id,
    draft.version,
    draft.recipient_addr,
    draft.subject,
    draft.body_markdown,
  ]);

  const isDirty =
    recipientAddr.trim() !== draft.recipient_addr ||
    subject.trim() !== draft.subject ||
    bodyMarkdown !== draft.body_markdown;

  useEffect(() => {
    onDirtyChange?.(isDirty);
  }, [isDirty, onDirtyChange]);

  const [preview, setPreview] = useState("");
  useEffect(() => {
    setPreview("");
    if (!isDirty || !window.crypto?.subtle) return;
    let active = true;
    const timer = setTimeout(() => {
      previewHash([
        draft.recipient_type,
        recipientAddr.trim(),
        subject.trim(),
        bodyMarkdown,
      ])
        .then((value) => {
          if (active) setPreview(value);
        })
        .catch(() => {
          if (active) setPreview("");
        });
    }, 180);
    return () => {
      active = false;
      clearTimeout(timer);
    };
  }, [isDirty, draft.recipient_type, recipientAddr, subject, bodyMarkdown]);
  const isLocked =
    readOnly || draft.status === "disetujui" || draft.status === "terkirim";

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    if (!isDirty || isLocked || isSaving) return;
    await onSaveDraft(draft.id, {
      recipient_addr: recipientAddr.trim(),
      subject: subject.trim(),
      body_markdown: bodyMarkdown,
    });
  };

  return (
    <form
      onSubmit={(e) => void handleSubmit(e)}
      className="sekura-card p-5 space-y-4"
    >
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="flex items-start gap-2.5 min-w-0">
          <div className="w-8 h-8 rounded-[var(--sekura-radius-sm)] bg-[var(--sekura-accent-soft)] text-[var(--sekura-accent)] flex items-center justify-center shrink-0">
            <FileText className="w-4 h-4" />
          </div>
          <div className="min-w-0">
            <div className="flex flex-wrap items-center gap-2">
              <h3 className="text-base font-semibold text-[var(--sekura-ink)]">
                Draf Surat Pemberitahuan{" "}
                {draft.id ? "v" + draft.version : "baru"}
              </h3>
              <span className="px-2 py-0.5 rounded-full text-[11px] font-semibold bg-[var(--sekura-surface-muted)] text-[var(--sekura-ink-secondary)] border border-[var(--sekura-border)] uppercase">
                {draft.recipient_type === "regulator"
                  ? "Lembaga / Komdigi"
                  : "Subjek Data"}
              </span>
            </div>
            <div className="mt-1.5">
              {draft.id && !isDirty && (
                <DraftHashBadge
                  contentHash={draft.content_hash}
                  approvedHash={approvedHash}
                />
              )}
            </div>
          </div>
        </div>

        <span className="text-xs font-semibold px-2.5 py-1 rounded-full border border-[var(--sekura-border)] bg-[var(--sekura-surface-muted)] text-[var(--sekura-ink-secondary)]">
          {!draft.id
            ? "Belum disimpan"
            : isDirty
              ? "Revisi belum disimpan"
              : draft.status}
        </span>
      </div>

      <p className="muted text-xs">
        Pasal 46 · Pastikan isi mencakup data yang terungkap, waktu dan cara
        pengungkapan, serta upaya penanganan dan pemulihan.
      </p>
      {isDirty && (
        <div className="text-xs space-y-1">
          <p>
            Pratinjau v{draft.version + 1} · SHA-256 akan dikonfirmasi server
            saat disimpan
          </p>
          {preview && <DraftHashBadge contentHash={preview} />}
        </div>
      )}
      {draft.updated_at && (
        <time className="block font-mono text-xs">
          Diperbarui {new Date(draft.updated_at).toLocaleString("id-ID")}
        </time>
      )}
      {draft.evidence_refs && draft.evidence_refs.length > 0 ? (
        <div className="flex flex-wrap items-center gap-1.5">
          <span className="text-xs font-medium text-[var(--sekura-ink-muted)] mr-1">
            Referensi Bukti:
          </span>
          {draft.evidence_refs.map((ref) => (
            <span
              key={ref}
              className="px-2 py-0.5 rounded-[var(--sekura-radius-sm)] text-[11px] font-mono bg-[var(--sekura-canvas-subtle)] border border-[var(--sekura-border)] text-[var(--sekura-ink-secondary)]"
            >
              {ref}
            </span>
          ))}
        </div>
      ) : null}

      <div className="space-y-3">
        <div>
          <label
            htmlFor={`draft-recipient-${draft.id}`}
            className="block text-xs font-semibold text-[var(--sekura-ink-secondary)] mb-1"
          >
            Tujuan Penerima
          </label>
          <input
            id={`draft-recipient-${draft.id}`}
            type="text"
            required
            disabled={isLocked || isSaving}
            value={recipientAddr}
            onChange={(e) => setRecipientAddr(e.target.value)}
            className="w-full rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border-strong)] bg-[var(--sekura-surface)] px-3 py-2 text-sm text-[var(--sekura-ink)] sekura-focus-ring disabled:bg-[var(--sekura-surface-muted)]"
          />
        </div>

        <div>
          <label
            htmlFor={`draft-subject-${draft.id}`}
            className="block text-xs font-semibold text-[var(--sekura-ink-secondary)] mb-1"
          >
            Perihal / Subjek Surat
          </label>
          <input
            id={`draft-subject-${draft.id}`}
            type="text"
            required
            disabled={isLocked || isSaving}
            value={subject}
            onChange={(e) => setSubject(e.target.value)}
            className="w-full rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border-strong)] bg-[var(--sekura-surface)] px-3 py-2 text-sm text-[var(--sekura-ink)] sekura-focus-ring disabled:bg-[var(--sekura-surface-muted)]"
          />
        </div>

        <div>
          <label
            htmlFor={`draft-body-${draft.id}`}
            className="block text-xs font-semibold text-[var(--sekura-ink-secondary)] mb-1"
          >
            Isi Surat (Markdown - Mengacu Pasal 46 UU PDP)
          </label>
          <textarea
            id={`draft-body-${draft.id}`}
            rows={12}
            required
            disabled={isLocked || isSaving}
            value={bodyMarkdown}
            onChange={(e) => setBodyMarkdown(e.target.value)}
            className="w-full rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border-strong)] bg-[var(--sekura-surface)] px-3 py-2.5 text-sm font-mono leading-relaxed text-[var(--sekura-ink)] sekura-focus-ring disabled:bg-[var(--sekura-surface-muted)]"
          />
        </div>
      </div>

      {!isLocked ? (
        <div className="flex flex-wrap items-center justify-between gap-3 pt-2">
          <p className="text-xs text-[var(--sekura-ink-muted)]">
            {isDirty
              ? "Terdapat perubahan belum disimpan. Menyimpan revisi akan menghasilkan hash SHA-256 baru dan meminta persetujuan ulang."
              : "Tinjau ketiga unsur sebelum menyetujui draf."}
          </p>
          <button
            type="submit"
            disabled={
              !isDirty ||
              isSaving ||
              !bodyMarkdown.trim() ||
              !subject.trim() ||
              !recipientAddr.trim()
            }
            className="inline-flex items-center gap-1.5 px-4 py-2 text-sm font-semibold rounded-[var(--sekura-radius-sm)] bg-[var(--sekura-ink)] text-[var(--sekura-ink-inverse)] hover:opacity-90 disabled:opacity-45 disabled:cursor-not-allowed transition-opacity cursor-pointer"
          >
            <Save className="w-4 h-4" />
            {isSaving
              ? "Menyimpan..."
              : draft.id
                ? "Simpan Revisi Draf"
                : "Simpan Draf"}
          </button>
        </div>
      ) : null}
    </form>
  );
}
