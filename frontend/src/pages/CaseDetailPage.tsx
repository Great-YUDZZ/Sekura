import { useCallback, useEffect, useMemo, useState } from "react";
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
  const [inboxOpen, setInboxOpen] = useState(false);
  const [inboxLoading, setInboxLoading] = useState(false);
  const [inboxNotices, setInboxNotices] = useState<DispatchedNotice[]>([]);

  const loadDetail = useCallback(async () => {
    setError(null);
    try {
      const data = await api.getCaseDetail(caseId);
      setDetail(data);
      setTraces(data.traces ?? []);
      if (data.drafts && data.drafts.length > 0) {
        setSelectedDraftId((prev) =>
          prev && data.drafts.some((d) => d.id === prev)
            ? prev
            : data.drafts[0].id,
        );
      }
    } catch (err) {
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
  }, [loadDetail]);

  const caseState = detail?.case.state;
  const shouldStream =
    caseState === "dugaan" ||
    caseState === "investigasi" ||
    caseState === "insiden";

  useEffect(() => {
    if (!shouldStream) {
      return;
    }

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
        if (incoming.event_type === "conclusion") {
          void loadDetail();
        }
      },
      onDone: () => {
        void loadDetail();
      },
    });

    return () => {
      unsubscribe();
    };
  }, [caseId, shouldStream, loadDetail]);

  const loadInbox = useCallback(async () => {
    setInboxLoading(true);
    try {
      const res = await api.listInbox();
      setInboxNotices(res.notices ?? []);
    } catch (err) {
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
    try {
      await api.startInvestigation(caseId);
      pushToast({
        tone: "info",
        title: "Investigasi Agen Dimulai",
        description: "Jejak pemanggilan tool dan hasil termasking mengalir secara live.",
      });
      await loadDetail();
    } catch (err) {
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
    try {
      const res = await api.submitHitl1Decision(caseId, payload);
      pushToast({
        tone: "success",
        title: "Keputusan HITL 1 Disimpan",
        description: `Status kasus kini: ${res.case.state}.`,
      });
      await loadDetail();
    } catch (err) {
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
    try {
      await api.updateDraft(draftId, payload);
      pushToast({
        tone: "success",
        title: "Revisi Draf Disimpan",
        description: "Hash SHA-256 diperbarui. Silakan tinjau pada panel HITL 2.",
      });
      await loadDetail();
    } catch (err) {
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

  const handleApproveDraft = async (
    draftId: string,
    reason: string,
    contentHash: string,
  ) => {
    setProcessingHitl2(true);
    try {
      await api.approveDraft(draftId, { reason, content_hash: contentHash });
      pushToast({
        tone: "success",
        title: "Draf Disetujui (HITL 2)",
        description: "Approval terikat ke hash draf dan siap dikirim oleh Dispatcher.",
      });
      await loadDetail();
    } catch (err) {
      pushToast({
        tone: "error",
        title: "Approval Draf Gagal",
        description:
          err instanceof ApiError ? err.message : "Terjadi kesalahan server.",
      });
    } finally {
      setProcessingHitl2(false);
    }
  };

  const handleRejectDraft = async (
    draftId: string,
    reason: string,
    contentHash: string,
  ) => {
    setProcessingHitl2(true);
    try {
      await api.rejectDraft(draftId, { reason, content_hash: contentHash });
      pushToast({
        tone: "warning",
        title: "Draf Dikembalikan untuk Revisi",
        description: reason,
      });
      await loadDetail();
    } catch (err) {
      pushToast({
        tone: "error",
        title: "Penolakan Draf Gagal",
        description:
          err instanceof ApiError ? err.message : "Terjadi kesalahan server.",
      });
    } finally {
      setProcessingHitl2(false);
    }
  };

  const handleDispatchDraft = async (draftId: string) => {
    setProcessingHitl2(true);
    try {
      await api.dispatchDraft(draftId);
      pushToast({
        tone: "success",
        title: "Surat Terkirim ke Inbox Simulasi",
        description: "Pengiriman dicatat pada rantai audit log append-only.",
      });
      await loadDetail();
      handleOpenInbox();
    } catch (err) {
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
    if (!activeDraft || !detail?.approvals) return undefined;
    const approved = detail.approvals.filter(
      (a) => a.draft_id === activeDraft.id && a.decision === "approved",
    );
    return approved[approved.length - 1]?.content_hash;
  }, [activeDraft, detail?.approvals]);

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

  const { case: item, evidences, match_results: matchResults, reports, drafts, approvals } = detail;

  return (
    <div className="space-y-6">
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
            onClick={() => {
              void loadDetail();
            }}
            className="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs font-semibold rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border-strong)] bg-[var(--sekura-surface)] text-[var(--sekura-ink-secondary)] hover:bg-[var(--sekura-surface-muted)] cursor-pointer"
          >
            <RefreshCw className="w-3.5 h-3.5" />
            Segarkan
          </button>
        </div>
      </div>

      {/* Header Kasus */}
      <section className="sekura-card p-6 space-y-4">
        <div className="flex flex-wrap items-start justify-between gap-4">
          <div className="space-y-1.5 min-w-0 flex-1">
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

          <div className="flex flex-wrap items-center gap-2.5 shrink-0">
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
            <p className="text-sm leading-relaxed">{item.agent_conclusion}</p>
          </div>
        ) : null}
      </section>

      <SodWarningBanner
        currentUser={currentUser}
        involvedUserId={item.involved_user_id}
        onQuickSwitchRole={onSwitchRole}
      />

      <div className="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
        {/* Kolom Kiri: Jejak Agen, Bukti, & Hasil Pencocokan Deterministik */}
        <div className="lg:col-span-7 space-y-6 min-w-0">
          <AgentTracePanel
            traces={traces}
            streamStatus={streamStatus}
            isStarting={startingInvestigation}
            canStartInvestigation={
              item.state === "dugaan" ||
              item.state === "investigasi" ||
              item.state === "insiden"
            }
            onStartInvestigation={handleStartInvestigation}
          />

          <section className="sekura-card p-5 space-y-4">
            <div className="flex items-center gap-2">
              <Database className="w-4 h-4 text-[var(--sekura-accent)]" />
              <h2 className="text-base font-semibold text-[var(--sekura-ink)]">
                Bukti & Hasil Pencocokan Deterministik
              </h2>
            </div>

            {evidences.length === 0 && matchResults.length === 0 ? (
              <EmptyState
                icon={<FileSearch className="w-5 h-5" />}
                title="Belum ada bukti pencocokan"
                description="Jalankan investigasi agen atau lampirkan file sampel untuk melihat persentase pencocokan dan jumlah subjek terdampak."
              />
            ) : (
              <div className="space-y-4">
                {matchResults.map((m) => (
                  <div
                    key={m.id}
                    className="rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border-strong)] bg-[var(--sekura-canvas)] p-4 space-y-3"
                  >
                    <div className="flex flex-wrap items-center justify-between gap-2">
                      <div>
                        <p className="text-xs font-semibold uppercase tracking-wider text-[var(--sekura-ink-muted)]">
                          Tabel Cocok (Dihitung Query Deterministik)
                        </p>
                        <p className="text-sm font-mono font-bold text-[var(--sekura-ink)] mt-0.5">
                          {m.matched_table}
                        </p>
                      </div>
                      <span className="px-2.5 py-1 rounded-full text-xs font-semibold bg-[var(--sekura-status-danger-bg)] text-[var(--sekura-status-danger-fg)] border border-[var(--sekura-status-danger-border)]">
                        {m.match_percentage.toFixed(1)}% Cocok ({m.confidence_level})
                      </span>
                    </div>

                    <div className="grid grid-cols-2 sm:grid-cols-3 gap-3 text-xs">
                      <div className="p-2.5 rounded-[var(--sekura-radius-sm)] bg-[var(--sekura-surface)] border border-[var(--sekura-border)]">
                        <p className="text-[var(--sekura-ink-muted)]">Subjek Unik Terdampak</p>
                        <p className="text-base font-bold text-[var(--sekura-ink)] mt-0.5">
                          {m.unique_subject_count} orang
                        </p>
                      </div>
                      <div className="p-2.5 rounded-[var(--sekura-radius-sm)] bg-[var(--sekura-surface)] border border-[var(--sekura-border)]">
                        <p className="text-[var(--sekura-ink-muted)]">Baris Sampel</p>
                        <p className="text-base font-bold text-[var(--sekura-ink)] mt-0.5">
                          {m.sample_row_count} baris
                        </p>
                      </div>
                      <div className="p-2.5 rounded-[var(--sekura-radius-sm)] bg-[var(--sekura-surface)] border border-[var(--sekura-border)] col-span-2 sm:col-span-1">
                        <p className="text-[var(--sekura-ink-muted)]">Data Spesifik UU PDP</p>
                        <p className="text-base font-bold text-[var(--sekura-ink)] mt-0.5">
                          {m.is_specific_data ? "Ya (Sensitif)" : "Umum"}
                        </p>
                      </div>
                    </div>

                    <div className="flex flex-wrap gap-1.5">
                      {m.matched_columns.map((col) => (
                        <span
                          key={col}
                          className="px-2 py-0.5 rounded-[var(--sekura-radius-sm)] text-[11px] font-mono bg-[var(--sekura-surface)] border border-[var(--sekura-border)] text-[var(--sekura-ink-secondary)]"
                        >
                          kolom: {col}
                        </span>
                      ))}
                      {m.data_categories.map((cat) => (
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
                        Diketahui: {new Date(rep.discovered_at).toLocaleString("id-ID")}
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

        {/* Kolom Kanan: HITL 1, Editor Draf Surat, HITL 2 & Dispatcher */}
        <div className="lg:col-span-5 space-y-6 min-w-0">
          <Hitl1DecisionPanel
            caseItem={item}
            currentUser={currentUser}
            isSubmitting={submittingHitl1}
            onSubmitDecision={handleHitl1Decision}
          />

          {drafts.length === 0 ? (
            <section className="sekura-card p-5">
              <div className="flex items-center gap-2 mb-2">
                <ShieldCheck className="w-4 h-4 text-[var(--sekura-ink-muted)]" />
                <h3 className="text-sm font-semibold text-[var(--sekura-ink)]">
                  Draf Surat Pemberitahuan (HITL 2)
                </h3>
              </div>
              <p className="text-xs text-[var(--sekura-ink-muted)] leading-relaxed">
                Draf surat pemberitahuan 3x24 jam akan disusun otomatis setelah kasus ditetapkan sebagai <strong>Insiden</strong> pada gerbang HITL 1.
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
                  <NoticeEditor
                    draft={activeDraft}
                    approvedHash={latestApprovedHash}
                    isSaving={savingDraft}
                    onDirtyChange={setDraftDirty}
                    onSaveDraft={handleSaveDraft}
                  />

                  <Hitl2ApprovalPanel
                    caseItem={item}
                    draft={activeDraft}
                    approvals={approvals}
                    currentUser={currentUser}
                    hasUnsavedChanges={draftDirty}
                    pdfUrl={api.getDraftPdfUrl(activeDraft.id)}
                    isProcessing={processingHitl2}
                    onApprove={handleApproveDraft}
                    onReject={handleRejectDraft}
                    onDispatch={handleDispatchDraft}
                  />
                </>
              ) : null}
            </div>
          )}
        </div>
      </div>

      <SimulatedInboxDrawer
        open={inboxOpen}
        onClose={() => setInboxOpen(false)}
        notices={inboxNotices}
        loading={inboxLoading}
        filterCaseId={item.id}
        onRefresh={loadInbox}
      />
    </div>
  );
}
