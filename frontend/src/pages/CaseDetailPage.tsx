import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import {
  ArrowLeft,
  Database,
  FileSearch,
  Inbox,
  RefreshCw,
  ShieldCheck,
} from "lucide-react";
import { ApiError, api } from "../lib/api";
import { subscribeCaseTraces } from "../lib/sse";
import type {
  AgentTrace,
  Approval,
  CaseDetailResponse,
  DispatchedNotice,
  Hitl1DecisionPayload,
  UpdateDraftPayload,
  User,
  UserRole,
} from "../types/sekura";
import { useToast } from "../components/boundary/ToastProvider";
import { LoadingSkeleton } from "../components/boundary/LoadingSkeleton";
import { EmptyState } from "../components/boundary/EmptyState";
import { ErrorBanner } from "../components/boundary/ErrorBoundary";
import { Countdown72hBadge } from "../components/cases/Countdown72hBadge";
import {
  PriorityBadge,
  SourceBadge,
  StateBadge,
} from "../components/cases/StateBadge";
import { AgentTracePanel } from "../components/agent/AgentTracePanel";
import { SodWarningBanner } from "../components/hitl/SodWarningBanner";
import { Hitl1DecisionPanel } from "../components/hitl/Hitl1DecisionPanel";
import { Hitl2ApprovalPanel } from "../components/hitl/Hitl2ApprovalPanel";
import { NoticeEditor } from "../components/draft/NoticeEditor";
import { SimulatedInboxDrawer } from "../components/draft/SimulatedInboxDrawer";

import { CaseProgress } from "../components/cases/CaseProgress";
import { Confirm } from "../components/layout/UI";
import { redact, verifiedSubjects } from "../lib/trace";
interface CaseDetailPageProps {
  caseId: string;
  currentUser: User;
  onBack: () => void;
  onSwitchRole: (role: UserRole) => Promise<void>;
}

export function CaseDetailPage({
  caseId,
  currentUser,
  onBack,
  onSwitchRole,
}: CaseDetailPageProps) {
  const { pushToast } = useToast();
  const [detail, setDetail] = useState<CaseDetailResponse | null>(null);
  const [traces, setTraces] = useState<AgentTrace[]>([]);
  const [refreshing, setRefreshing] = useState(false);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [streamStatus, setStreamStatus] = useState<
    "idle" | "connecting" | "connected" | "closed" | "error"
  >("idle");
  const [startingInvestigation, setStartingInvestigation] = useState(false);
  const [submittingHitl1, setSubmittingHitl1] = useState(false);
  const [savingDraft, setSavingDraft] = useState(false);
  const [processingHitl2, setProcessingHitl2] = useState(false);
  const [selectedDraftId, setSelectedDraftId] = useState<string | null>(null);
  const [draftDirty, setDraftDirty] = useState(false);

  // Inbox drawer state
  const [inboxError, setInboxError] = useState("");
  const [inboxOpen, setInboxOpen] = useState(false);
  const [inboxLoading, setInboxLoading] = useState(false);
  const [inboxNotices, setInboxNotices] = useState<DispatchedNotice[]>([]);

  const [approvals, setApprovals] = useState<Approval[]>([]);
  const [actionError, setActionError] = useState("");
  const [running, setRunning] = useState(false);
  const [confirm, setConfirm] = useState<{
    title: string;
    message: string;
    action: () => void;
  } | null>(null);
  const [streamAttempt, reconnect] = useState(0);
  const seen = useRef(new Set<string>());
  const generation = useRef(0);
  const loadDetail = useCallback(async () => {
    const request = ++generation.current;
    setError(null);
    try {
      const data = await api.getCaseDetail(caseId);
      const drafts = [...(data.drafts ?? [])].sort(
        (a, b) => b.version - a.version,
      );
      const latest = drafts[0];
      const review = latest ? await api.getDraft(latest.id) : null;
      if (request !== generation.current) return;
      setApprovals(
        [...(review?.approvals ?? [])].sort(
          (a, b) => Date.parse(a.created_at) - Date.parse(b.created_at),
        ),
      );
      setDetail({
        ...data,
        drafts,
        evidences: data.evidences ?? [],
        manual_reports: data.manual_reports ?? [],
        match_results: data.match_results ?? [],
      });
      setSelectedDraftId(latest?.id ?? null);
      for (const event of data.traces ?? []) seen.current.add(event.id);
      setTraces(
        [...(data.traces ?? [])].sort((a, b) =>
          a.created_at.localeCompare(b.created_at),
        ),
      );
      if (!["investigasi", "dugaan", "insiden"].includes(data.case.state))
        setRunning(false);
    } catch (err) {
      if (request !== generation.current) return;
      setError(
        err instanceof ApiError
          ? err.message
          : "Gagal memuat detail kasus dari server.",
      );
    } finally {
      setLoading(false);
    }
  }, [caseId]);

  useEffect(() => {
    setLoading(true);
    void loadDetail();
    return () => {
      generation.current++;
    };
  }, [loadDetail]);

  const caseState = detail?.case.state;
  useEffect(() => {
    if (!running) return;
    // SSE emits the conclusion before the final case update is persisted.
    const poll = setInterval(() => void loadDetail(), 3500);
    const timeout = setTimeout(() => {
      setRunning(false);
      setActionError(
        "Investigasi belum selesai. Segarkan status sebelum mencoba lagi.",
      );
    }, 125000);
    return () => {
      clearInterval(poll);
      clearTimeout(timeout);
    };
  }, [running, loadDetail]);
  const shouldStream =
    caseState === "dugaan" ||
    caseState === "investigasi" ||
    caseState === "insiden";

  useEffect(() => {
    if (!shouldStream) {
      return;
    }

    let refresh: number | undefined;
    const unsubscribe = subscribeCaseTraces(caseId, {
      onStatusChange: (status) => {
        setStreamStatus(status);
      },
      onTrace: (incoming) => {
        setTraces((prev) => {
          if (prev.some((t) => t.id === incoming.id)) {
            return prev;
          }
          return [...prev, incoming];
        });
        if (
          incoming.event_type === "conclusion" &&
          !seen.current.has(incoming.id)
        ) {
          seen.current.add(incoming.id);
          clearTimeout(refresh);
          refresh = window.setTimeout(loadDetail, 250);
        }
      },
      onDone: () => {
        void loadDetail();
      },
    });

    return () => {
      clearTimeout(refresh);
      unsubscribe();
    };
  }, [caseId, shouldStream, loadDetail, streamAttempt]);

  const loadInbox = useCallback(async () => {
    setInboxLoading(true);
    setInboxError("");
    try {
      const res = await api.listInbox();
      setInboxNotices(res.notices ?? []);
    } catch (err) {
      setInboxError(
        err instanceof ApiError ? err.message : "Server tidak dapat dihubungi.",
      );
      pushToast({
        tone: "error",
        title: "Gagal memuat inbox simulasi",
        description:
          err instanceof ApiError ? err.message : "Terjadi kesalahan server.",
      });
    } finally {
      setInboxLoading(false);
    }
  }, [pushToast]);

  const handleOpenInbox = () => {
    setInboxOpen(true);
    void loadInbox();
  };

  const handleStartInvestigation = async () => {
    setStartingInvestigation(true);
    setActionError("");
    try {
      await api.startInvestigation(caseId);
      setRunning(true);
      pushToast({
        tone: "info",
        title:
          caseState === "insiden"
            ? "Penyusunan draf dimulai"
            : "Investigasi agen dimulai",
        description:
          "Jejak pemanggilan tool dan hasil termasking mengalir secara live.",
      });
      await loadDetail();
    } catch (err) {
      setActionError(
        err instanceof ApiError ? err.message : "Server tidak dapat dihubungi.",
      );
      pushToast({
        tone: "error",
        title: "Gagal Memulai Investigasi",
        description:
          err instanceof ApiError ? err.message : "Terjadi kesalahan server.",
      });
    } finally {
      setStartingInvestigation(false);
    }
  };

  const handleHitl1Decision = async (payload: Hitl1DecisionPayload) => {
    setSubmittingHitl1(true);
    setActionError("");
    try {
      const res = await api.submitHitl1Decision(caseId, payload);
      pushToast({
        tone: "success",
        title: "Keputusan HITL 1 Disimpan",
        description:
          res.case.state === "investigasi"
            ? "Pilih Mulai Investigasi untuk menjalankan agen lagi."
            : `Status kasus kini: ${res.case.state}.`,
      });
      await loadDetail();
    } catch (err) {
      setActionError(
        err instanceof ApiError ? err.message : "Server tidak dapat dihubungi.",
      );
      pushToast({
        tone: "error",
        title: "Keputusan HITL 1 Gagal",
        description:
          err instanceof ApiError ? err.message : "Terjadi kesalahan server.",
      });
    } finally {
      setSubmittingHitl1(false);
    }
  };

  const handleSaveDraft = async (
    draftId: string,
    payload: UpdateDraftPayload,
  ) => {
    setSavingDraft(true);
    setActionError("");
    try {
      if (draftId) await api.updateDraft(draftId, payload);
      else
        await api.createDraft(caseId, {
          ...payload,
          recipient_type: "regulator",
          evidence_refs: detail?.evidences.map((x) => x.id) ?? [],
        });
      setDraftDirty(false);
      pushToast({
        tone: "success",
        title: "Revisi Draf Disimpan",
        description:
          "Hash SHA-256 diperbarui. Silakan tinjau pada panel HITL 2.",
      });
      await loadDetail();
    } catch (err) {
      setActionError(
        err instanceof ApiError ? err.message : "Server tidak dapat dihubungi.",
      );
      pushToast({
        tone: "error",
        title: "Gagal Menyimpan Draf",
        description:
          err instanceof ApiError ? err.message : "Terjadi kesalahan server.",
      });
    } finally {
      setSavingDraft(false);
    }
  };

  const reviewDraft = async (
    approve: boolean,
    draftId: string,
    reason: string,
    contentHash: string,
  ) => {
    setProcessingHitl2(true);
    setActionError("");
    try {
      // Approval takes an immutable draft ID and reason. Check the current version
      // before submission and confirm the server-bound hash afterwards.
      const { drafts } = await api.listDrafts(caseId);
      const latest = [...(drafts ?? [])].sort(
        (a, b) => b.version - a.version,
      )[0];
      if (latest?.id !== draftId || latest.content_hash !== contentHash) {
        throw new ApiError(
          "Versi draf berubah. Segarkan kasus dan tinjau kembali.",
          409,
        );
      }
      const submit = approve ? api.approveDraft : api.rejectDraft;
      const result = await submit(draftId, { reason });
      if (result.approval.content_hash !== contentHash)
        throw new ApiError("Hash persetujuan berbeda. Segarkan kasus.", 409);
      pushToast(
        approve
          ? {
              tone: "success",
              title: "Draf disetujui",
              description: "Dispatcher dapat mengirim versi yang disetujui.",
            }
          : {
              tone: "warning",
              title: "Draf dikembalikan untuk revisi",
              description: reason,
            },
      );
      await loadDetail();
    } catch (err) {
      const message =
        err instanceof ApiError ? err.message : "Server tidak dapat dihubungi.";
      setActionError(message);
      pushToast({
        tone: "error",
        title: "Keputusan HITL 2 gagal",
        description: message,
      });
    } finally {
      setProcessingHitl2(false);
    }
  };

  const handleDispatchDraft = async (draftId: string) => {
    setProcessingHitl2(true);
    setActionError("");
    try {
      let approvedList = approvals.filter(
        (a) => a.draft_id === draftId && a.decision === "approved",
      );
      if (approvedList.length === 0) {
        const fresh = await api.getDraft(draftId);
        approvedList = (fresh.approvals ?? []).filter(
          (a) => a.draft_id === draftId && a.decision === "approved",
        );
      }
      const hitlToken = approvedList[approvedList.length - 1]?.id ?? "";
      if (!hitlToken) {
        throw new ApiError(
          "Token persetujuan HITL 2 (hitl_token) berstatus approved tidak ditemukan.",
          403,
        );
      }

      await api.dispatchDraft(draftId, hitlToken);
      pushToast({
        tone: "success",
        title: "Surat Terkirim ke Inbox Simulasi",
        description: "Pengiriman dicatat pada rantai audit log append-only.",
      });
      await loadDetail();
      handleOpenInbox();
    } catch (err) {
      setActionError(
        err instanceof ApiError ? err.message : "Server tidak dapat dihubungi.",
      );
      pushToast({
        tone: "error",
        title: "Pengiriman Gagal",
        description:
          err instanceof ApiError ? err.message : "Terjadi kesalahan server.",
      });
    } finally {
      setProcessingHitl2(false);
    }
  };

  const activeDraft = useMemo(() => {
    if (!detail?.drafts || detail.drafts.length === 0) return null;
    return (
      detail.drafts.find((d) => d.id === selectedDraftId) ?? detail.drafts[0]
    );
  }, [detail?.drafts, selectedDraftId]);

  const latestApprovedHash = useMemo(() => {
    if (!activeDraft || !approvals) return undefined;
    const approved = approvals.filter(
      (a) => a.draft_id === activeDraft.id && a.decision === "approved",
    );
    return approved[approved.length - 1]?.content_hash;
  }, [activeDraft, approvals]);

  if (loading) {
    return (
      <div className="space-y-4">
        <button
          type="button"
          onClick={onBack}
          className="inline-flex items-center gap-1.5 text-sm font-medium text-[var(--sekura-ink-secondary)] hover:text-[var(--sekura-ink)] cursor-pointer"
        >
          <ArrowLeft className="w-4 h-4" />
          Kembali ke Daftar Kasus
        </button>
        <LoadingSkeleton variant="detail" />
      </div>
    );
  }

  if (error || !detail) {
    return (
      <div className="space-y-4">
        <button
          type="button"
          onClick={onBack}
          className="inline-flex items-center gap-1.5 text-sm font-medium text-[var(--sekura-ink-secondary)] hover:text-[var(--sekura-ink)] cursor-pointer"
        >
          <ArrowLeft className="w-4 h-4" />
          Kembali ke Daftar Kasus
        </button>
        <ErrorBanner
          title="Gagal Memuat Detail Kasus"
          message={error ?? "Kasus tidak ditemukan."}
          onRetry={() => {
            void loadDetail();
          }}
        />
      </div>
    );
  }

  const {
    case: item,
    evidences,
    match_results: matchResults,
    manual_reports: reports,
    drafts,
  } = detail;

  const count = verifiedSubjects(traces);
  const canWrite =
    currentUser.role !== "engineer" &&
    ["insiden", "draf_disusun", "menunggu_approval", "gagal_kirim"].includes(
      item.state,
    );
  return (
    <div className="space-y-6">
      {confirm && (
        <Confirm
          title={confirm.title}
          close={() => setConfirm(null)}
          accept={confirm.action}
        >
          {confirm.message}
        </Confirm>
      )}
      <div className="flex flex-wrap items-center justify-between gap-3">
        <button
          type="button"
          onClick={onBack}
          className="inline-flex items-center gap-1.5 text-sm font-semibold text-[var(--sekura-ink-secondary)] hover:text-[var(--sekura-ink)] cursor-pointer"
        >
          <ArrowLeft className="w-4 h-4" />
          Kembali ke Daftar Kasus
        </button>

        <div className="flex flex-wrap items-center gap-2">
          <button
            type="button"
            onClick={handleOpenInbox}
            className="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs font-semibold rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border-strong)] bg-[var(--sekura-surface)] text-[var(--sekura-ink-secondary)] hover:bg-[var(--sekura-surface-muted)] cursor-pointer"
          >
            <Inbox className="w-3.5 h-3.5" />
            Lihat Inbox Simulasi
          </button>
          <button
            type="button"
            disabled={
              refreshing || draftDirty || savingDraft || processingHitl2
            }
            onClick={async () => {
              setRefreshing(true);
              if (streamStatus === "error") reconnect((n) => n + 1);
              await loadDetail();
              setRefreshing(false);
            }}
            className="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs font-semibold rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border-strong)] bg-[var(--sekura-surface)] text-[var(--sekura-ink-secondary)] hover:bg-[var(--sekura-surface-muted)] cursor-pointer"
          >
            <RefreshCw className="w-3.5 h-3.5" />
            {refreshing ? "Memuat…" : "Segarkan"}
          </button>
        </div>
      </div>

      {/* Header Kasus */}
      <section className="sekura-card p-6 space-y-4">
        <div className="flex flex-wrap items-start justify-between gap-4">
          <div className="space-y-1.5 min-w-0 grow basis-72">
            <div className="flex flex-wrap items-center gap-2">
              <span className="text-xs font-mono text-[var(--sekura-ink-muted)]">
                ID: {item.id}
              </span>
              <PriorityBadge priority={item.priority} />
              <SourceBadge source={item.source} />
            </div>
            <h1 className="text-xl font-bold text-[var(--sekura-ink)] break-words">
              {item.title}
            </h1>
          </div>

          <div className="flex flex-wrap items-center gap-2.5">
            <StateBadge state={item.state} />
            <Countdown72hBadge
              knownAt={item.known_at}
              deadlineAt={item.deadline_at}
              state={item.state}
            />
          </div>
        </div>

        <p className="text-sm text-[var(--sekura-ink-secondary)] leading-relaxed">
          {item.summary}
        </p>

        <p className="muted font-mono text-xs">
          known_at ·{" "}
          {item.known_at
            ? "Terkunci " + new Date(item.known_at).toLocaleString("id-ID")
            : "Belum ditetapkan"}
        </p>
        <CaseProgress state={item.state} />
        {item.agent_conclusion ? (
          <div className="rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-status-info-border)] bg-[var(--sekura-status-info-bg)] p-4 text-[var(--sekura-status-info-fg)]">
            <div className="flex flex-wrap items-center justify-between gap-2 mb-1">
              <p className="text-xs font-bold uppercase tracking-wider">
                Kesimpulan Agen AI
              </p>
              {item.confidence ? (
                <span className="text-xs font-semibold px-2 py-0.5 rounded-full bg-[var(--sekura-surface)] border border-[var(--sekura-status-info-border)]">
                  Keyakinan: {item.confidence}
                </span>
              ) : null}
            </div>
            <p className="text-sm leading-relaxed">
              {redact(item.agent_conclusion)}
            </p>
          </div>
        ) : null}
      </section>

      <SodWarningBanner
        currentUser={currentUser}
        involvedUserId={item.involved_user_id}
        onQuickSwitchRole={onSwitchRole}
      />

      <div className="investigation">
        <div className="lg:col-span-7 space-y-6 min-w-0">
          <AgentTracePanel
            traces={traces}
            streamStatus={shouldStream ? streamStatus : "closed"}
            draftMode={caseState === "insiden"}
            isStarting={startingInvestigation || running}
            disabled={draftDirty || savingDraft}
            canStartInvestigation={
              item.state === "dugaan" ||
              item.state === "investigasi" ||
              item.state === "insiden"
            }
            onStartInvestigation={handleStartInvestigation}
          />
        </div>
        <section className="sekura-card p-5 space-y-4 min-w-0">
          <div className="flex items-center gap-2">
            <Database className="w-4 h-4 text-[var(--sekura-accent)]" />
            <h2 className="text-base font-semibold text-[var(--sekura-ink)]">
              Ringkasan Bukti
            </h2>
          </div>

          {count !== undefined && (
            <div className="verified">
              <strong>{count}</strong> subjek unik terverifikasi{" "}
              <code>count_affected_subjects</code>
            </div>
          )}
          {evidences.length === 0 && matchResults.length === 0 ? (
            <EmptyState
              icon={<FileSearch className="w-5 h-5" />}
              title="Belum ada bukti pencocokan"
              description="Jalankan investigasi agen atau lampirkan file sampel untuk melihat persentase pencocokan dan jumlah subjek terdampak."
            />
          ) : (
            <div className="space-y-4">
              {[
                ...new Map(
                  [...matchResults]
                    .sort((a, b) => a.created_at.localeCompare(b.created_at))
                    .map((m) => [m.evidence_id, m]),
                ).values(),
              ].map((m) => (
                <div
                  key={m.id}
                  className="rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border-strong)] bg-[var(--sekura-canvas)] p-4 space-y-3"
                >
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <div>
                      <p className="text-xs font-semibold uppercase tracking-wider text-[var(--sekura-ink-muted)]">
                        Tabel yang diperiksa
                      </p>
                      <p className="text-sm font-mono font-bold text-[var(--sekura-ink)] mt-0.5">
                        {m.matched_table}
                      </p>
                    </div>
                    <span className="tag">
                      {m.match_percentage}% Cocok ({m.confidence_level})
                    </span>
                  </div>

                  <div className="grid grid-cols-2 sm:grid-cols-3 gap-3 text-xs">
                    <div className="p-2.5 rounded-[var(--sekura-radius-sm)] bg-[var(--sekura-surface)] border border-[var(--sekura-border)]">
                      <p className="text-[var(--sekura-ink-muted)]">
                        Subjek Unik Terdampak
                      </p>
                      <p className="text-base font-bold text-[var(--sekura-ink)] mt-0.5">
                        {m.unique_subject_count} orang
                      </p>
                    </div>
                    <div className="p-2.5 rounded-[var(--sekura-radius-sm)] bg-[var(--sekura-surface)] border border-[var(--sekura-border)]">
                      <p className="text-[var(--sekura-ink-muted)]">
                        Baris Sampel
                      </p>
                      <p className="text-base font-bold text-[var(--sekura-ink)] mt-0.5">
                        {m.sample_row_count} baris
                      </p>
                    </div>
                    <div className="p-2.5 rounded-[var(--sekura-radius-sm)] bg-[var(--sekura-surface)] border border-[var(--sekura-border)] col-span-2 sm:col-span-1">
                      <p className="text-[var(--sekura-ink-muted)]">
                        Data Spesifik UU PDP
                      </p>
                      <p className="text-base font-bold text-[var(--sekura-ink)] mt-0.5">
                        {m.is_specific_data ? "Ya (Sensitif)" : "Umum"}
                      </p>
                    </div>
                  </div>

                  <div className="flex flex-wrap gap-1.5">
                    {m.matched_columns?.map((col) => (
                      <span
                        key={col}
                        className="px-2 py-0.5 rounded-[var(--sekura-radius-sm)] text-[11px] font-mono bg-[var(--sekura-surface)] border border-[var(--sekura-border)] text-[var(--sekura-ink-secondary)]"
                      >
                        kolom: {col}
                      </span>
                    ))}
                    {m.data_categories?.map((cat) => (
                      <span
                        key={cat}
                        className="px-2 py-0.5 rounded-[var(--sekura-radius-sm)] text-[11px] font-semibold bg-[var(--sekura-accent-soft)] border border-[var(--sekura-accent-border)] text-[var(--sekura-accent)]"
                      >
                        {cat}
                      </span>
                    ))}
                  </div>
                </div>
              ))}

              {evidences.map((ev) => (
                <div
                  key={ev.id}
                  className="rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border)] bg-[var(--sekura-surface)] p-3.5 text-xs space-y-1.5"
                >
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <span className="font-semibold text-[var(--sekura-ink)]">
                      Bukti: {ev.filename || ev.kind}
                    </span>
                    <span className="font-mono text-[11px] text-[var(--sekura-ink-muted)]">
                      SHA-256: {ev.content_hash.slice(0, 14)}...
                    </span>
                  </div>
                  {ev.headers && ev.headers.length > 0 ? (
                    <p className="text-[var(--sekura-ink-muted)] font-mono">
                      Header terdeteksi: {ev.headers.join(", ")}
                    </p>
                  ) : null}
                </div>
              ))}
            </div>
          )}

          {reports.length > 0 ? (
            <div className="pt-3 border-t border-[var(--sekura-border)] space-y-2">
              <p className="text-xs font-semibold uppercase tracking-wider text-[var(--sekura-ink-muted)]">
                Laporan Manual Terkait ({reports.length})
              </p>
              {reports.map((rep) => (
                <div
                  key={rep.id}
                  className="p-3 rounded-[var(--sekura-radius-sm)] bg-[var(--sekura-surface-muted)] border border-[var(--sekura-border)] text-xs space-y-1"
                >
                  <div className="flex flex-wrap justify-between gap-2">
                    <span className="font-semibold text-[var(--sekura-ink)]">
                      Sumber: {rep.source_type}
                    </span>
                    <span className="text-[var(--sekura-ink-muted)]">
                      Diketahui:{" "}
                      {new Date(rep.discovered_at).toLocaleString("id-ID")}
                    </span>
                  </div>
                  <p className="text-[var(--sekura-ink-secondary)]">
                    {rep.description}
                  </p>
                </div>
              ))}
            </div>
          ) : null}
        </section>
      </div>

      <div className="space-y-6 min-w-0">
        <Hitl1DecisionPanel
          caseItem={item}
          currentUser={currentUser}
          isSubmitting={submittingHitl1}
          onSubmitDecision={async (payload) =>
            setConfirm({
              title:
                currentUser.id === item.involved_user_id
                  ? "Uji penolakan HTTP 403?"
                  : "Konfirmasi keputusan HITL 1",
              message:
                currentUser.id === item.involved_user_id
                  ? "Permintaan keputusan akan dikirim ke server sebagai akun yang terlibat."
                  : (payload.decision === "insiden"
                      ? "Tetapkan insiden? known_at akan dikunci dan tenggat 72 jam dimulai."
                      : "Simpan keputusan " +
                        payload.decision.replaceAll("_", " ") +
                        "?") +
                    " Alasan: " +
                    payload.reason,
              action: () => void handleHitl1Decision(payload),
            })
          }
        />

        {actionError && (
          <ErrorBanner
            title="Permintaan ditolak atau gagal"
            message={actionError}
          />
        )}
        {drafts.length === 0 && canWrite && !running ? (
          <NoticeEditor
            key="new"
            isSaving={savingDraft}
            onSaveDraft={handleSaveDraft}
            onDirtyChange={setDraftDirty}
            draft={{
              id: "",
              version: 0,
              case_id: caseId,
              recipient_type: "regulator",
              recipient_addr: "",
              subject: "Pemberitahuan insiden data pribadi",
              body_markdown:
                "1. Data yang terungkap\n\n2. Waktu dan cara pengungkapan\n\n3. Penanganan dan pemulihan\n",
              status: "draf_disusun",
              content_hash: "",
              created_at: "",
              updated_at: "",
              created_by: "",
              evidence_refs: [],
            }}
          />
        ) : drafts.length === 0 ? (
          <section className="sekura-card p-5">
            <div className="flex items-center gap-2 mb-2">
              <ShieldCheck className="w-4 h-4 text-[var(--sekura-ink-muted)]" />
              <h3 className="text-sm font-semibold text-[var(--sekura-ink)]">
                Draf Surat Pemberitahuan (HITL 2)
              </h3>
            </div>
            <p className="text-xs text-[var(--sekura-ink-muted)] leading-relaxed">
              Penyusunan draf tersedia setelah keputusan insiden. Gunakan tombol
              Susun Draf di panel agen atau minta approver menyusun surat.
            </p>
          </section>
        ) : (
          <div className="space-y-4">
            {drafts.length > 1 ? (
              <div className="flex flex-wrap gap-2">
                {drafts.map((d) => {
                  const active = activeDraft?.id === d.id;
                  return (
                    <button
                      key={d.id}
                      type="button"
                      disabled={draftDirty || savingDraft || processingHitl2}
                      onClick={() => setSelectedDraftId(d.id)}
                      className={`px-3 py-1.5 text-xs font-semibold rounded-[var(--sekura-radius-sm)] border transition-colors cursor-pointer ${
                        active
                          ? "bg-[var(--sekura-accent)] text-[var(--sekura-ink-inverse)] border-[var(--sekura-accent)]"
                          : "bg-[var(--sekura-surface)] text-[var(--sekura-ink-secondary)] border-[var(--sekura-border-strong)] hover:bg-[var(--sekura-surface-muted)]"
                      }`}
                    >
                      {d.recipient_type === "regulator"
                        ? "Surat Regulator (Komdigi)"
                        : "Surat Subjek Data"}{" "}
                      (v{d.version})
                    </button>
                  );
                })}
              </div>
            ) : null}

            {activeDraft ? (
              <>
                <div className="investigation">
                  <NoticeEditor
                    key={activeDraft.id}
                    readOnly={
                      !canWrite ||
                      activeDraft.id !== drafts[0].id ||
                      processingHitl2
                    }
                    draft={activeDraft}
                    approvedHash={latestApprovedHash}
                    isSaving={savingDraft}
                    onDirtyChange={setDraftDirty}
                    onSaveDraft={handleSaveDraft}
                  />

                  {activeDraft.id === drafts[0].id ? (
                    <Hitl2ApprovalPanel
                      key={"review-" + activeDraft.id}
                      caseItem={item}
                      draft={activeDraft}
                      approvals={approvals}
                      currentUser={currentUser}
                      hasUnsavedChanges={draftDirty}
                      pdfUrl={api.getDraftPdfUrl(activeDraft.id)}
                      isProcessing={processingHitl2}
                      onApprove={async (id, r, h) =>
                        setConfirm({
                          title:
                            currentUser.id === item.involved_user_id
                              ? "Uji penolakan HTTP 403?"
                              : "Setujui draf?",
                          message: "Permintaan persetujuan untuk SHA-256 " + h,
                          action: () => void reviewDraft(true, id, r, h),
                        })
                      }
                      onReject={async (id, r, h) =>
                        setConfirm({
                          title: "Tolak draf?",
                          message: r,
                          action: () => void reviewDraft(false, id, r, h),
                        })
                      }
                      onDispatch={async (id) =>
                        setConfirm({
                          title: "Kirim ke Inbox Simulasi?",
                          message:
                            activeDraft.subject +
                            " · " +
                            activeDraft.recipient_addr,
                          action: () => void handleDispatchDraft(id),
                        })
                      }
                    />
                  ) : (
                    <p>
                      Arsip versi sebelumnya. Pilih versi terbaru untuk meninjau
                      persetujuan.
                    </p>
                  )}
                </div>
              </>
            ) : null}
          </div>
        )}
      </div>

      <SimulatedInboxDrawer
        open={inboxOpen}
        onClose={() => setInboxOpen(false)}
        notices={inboxNotices}
        error={inboxError}
        loading={inboxLoading}
        filterCaseId={item.id}
        onRefresh={loadInbox}
      />
    </div>
  );
}
