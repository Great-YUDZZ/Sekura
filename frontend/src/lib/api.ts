import type {
  Approval,
  AuditEvent,
  AuditVerifyResponse,
  Case,
  CaseDetailResponse,
  CreatePermitPayload,
  DispatchedNotice,
  DraftApprovalPayload,
  ExportGateResponse,
  ExportPermit,
  Hitl1DecisionPayload,
  ManualReport,
  NoticeDraft,
  RunBreakGlassPayload,
  RunExportGatePayload,
  SubmitReportPayload,
  UpdateDraftPayload,
  User,
  UserRole,
  SetupStatus,
  SetupUpdatePayload,
  TestDBResult,
  TestLLMResult,
  SetupDBMode,
  SetupAIProvider,
} from "../types/sekura";

export class ApiError extends Error {
  status: number;
  code?: string;
  details?: unknown;

  constructor(
    message: string,
    status: number,
    code?: string,
    details?: unknown,
  ) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
    this.details = details;
  }
}

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers);
  const isFormData =
    typeof FormData !== "undefined" && init.body instanceof FormData;

  if (!isFormData && init.body !== undefined && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }

  const response = await fetch(path, {
    ...init,
    headers,
    credentials: "include",
  });

  const contentType = response.headers.get("content-type") ?? "";
  const isJson = contentType.includes("application/json");

  let parsedBody: unknown = null;
  try {
    if (response.status !== 204) {
      parsedBody = isJson ? await response.json() : await response.text();
    }
  } catch {
    parsedBody = null;
  }

  if (!response.ok) {
    let message = `Permintaan gagal dengan status ${response.status}`;
    let code: string | undefined;

    if (parsedBody && typeof parsedBody === "object") {
      const record = parsedBody as Record<string, unknown>;
      if (typeof record.error === "string" && record.error.trim().length > 0) {
        message = record.error;
      } else if (
        typeof record.message === "string" &&
        record.message.trim().length > 0
      ) {
        message = record.message;
      }
      if (typeof record.code === "string") {
        code = record.code;
      }
    } else if (typeof parsedBody === "string" && parsedBody.trim().length > 0) {
      message = parsedBody;
    }

    if (response.status === 401 && !path.startsWith("/api/auth/"))
      window.dispatchEvent(new Event("sessionExpired"));
    if (response.status === 403)
      message = "HTTP 403 · Server menolak tindakan ini. " + message;
    if (response.status === 404) message = "Data tidak ditemukan. " + message;
    if (response.status === 422) message = "Periksa kembali isian. " + message;
    if (response.status >= 500)
      message =
        "Server tidak dapat memproses permintaan. Coba lagi (" +
        response.status +
        ").";
    throw new ApiError(message, response.status, code, parsedBody);
  }

  if (!parsedBody || !isJson)
    throw new ApiError(
      "Respons API tidak valid. Periksa koneksi backend.",
      502,
    );
  return parsedBody as T;
}

export const api = {
  health: () =>
    request<{ storage_mode: string; llm_provider: string }>("/api/health"),

  // Setup Wizard & Integrasi Self-Hosted
  getSetupStatus(): Promise<SetupStatus> {
    return request<SetupStatus>("/api/setup/status");
  },

  testSetupDB(
    payload: {
      db_mode: SetupDBMode;
      target_db_url: string;
    },
    setupToken?: string,
  ): Promise<TestDBResult> {
    return request<TestDBResult>("/api/setup/test-db", {
      method: "POST",
      headers: setupToken ? { "X-Sekura-Setup-Token": setupToken } : undefined,
      body: JSON.stringify(payload),
    });
  },

  testSetupLLM(
    payload: {
      ai_provider: SetupAIProvider;
      ai_base_url: string;
      ai_model: string;
      ai_api_key: string;
    },
    setupToken?: string,
  ): Promise<TestLLMResult> {
    return request<TestLLMResult>("/api/setup/test-llm", {
      method: "POST",
      headers: setupToken ? { "X-Sekura-Setup-Token": setupToken } : undefined,
      body: JSON.stringify(payload),
    });
  },

  completeSetup(
    payload: SetupUpdatePayload,
    setupToken?: string,
  ): Promise<SetupStatus> {
    return request<SetupStatus>("/api/setup/complete", {
      method: "POST",
      headers: setupToken ? { "X-Sekura-Setup-Token": setupToken } : undefined,
      body: JSON.stringify(payload),
    });
  },

  updateSetupSettings(payload: SetupUpdatePayload): Promise<SetupStatus> {
    return request<SetupStatus>("/api/setup/settings", {
      method: "PUT",
      body: JSON.stringify(payload),
    });
  },

  // Manajemen Tim (khusus CTO / Approver Cadangan)
  listUsers(): Promise<{ users: User[] }> {
    return request<{ users: User[] }>("/api/users");
  },

  createUser(payload: {
    name: string;
    email: string;
    role: UserRole;
    password: string;
  }): Promise<{ user: User }> {
    return request<{ user: User }>("/api/users", {
      method: "POST",
      body: JSON.stringify(payload),
    });
  },

  // Autentikasi
  login(email: string, password: string): Promise<{ user: User }> {
    return request<{ user: User }>("/api/auth/login", {
      method: "POST",
      body: JSON.stringify({ email, password }),
    });
  },

  demoLogin(role: UserRole): Promise<{ user: User }> {
    return request<{ user: User }>("/api/auth/demo-login", {
      method: "POST",
      body: JSON.stringify({ role }),
    });
  },

  logout(): Promise<{ ok?: boolean }> {
    return request<{ ok?: boolean }>("/api/auth/logout", {
      method: "POST",
    });
  },

  me(): Promise<{ user: User }> {
    return request<{ user: User }>("/api/auth/me");
  },

  // Izin & Gerbang Ekspor
  listPermits(): Promise<{ permits: ExportPermit[] }> {
    return request<{ permits: ExportPermit[] }>("/api/permits");
  },

  createPermit(
    payload: CreatePermitPayload,
  ): Promise<{ permit: ExportPermit }> {
    return request<{ permit: ExportPermit }>("/api/permits", {
      method: "POST",
      body: JSON.stringify(payload),
    });
  },

  runExportGate(payload: RunExportGatePayload): Promise<ExportGateResponse> {
    return request<ExportGateResponse>("/api/export-gate/check", {
      method: "POST",
      body: JSON.stringify(payload),
    });
  },

  runBreakGlass(payload: RunBreakGlassPayload): Promise<ExportGateResponse> {
    return request<ExportGateResponse>("/api/export-gate/break-glass", {
      method: "POST",
      body: JSON.stringify(payload),
    });
  },

  // Pintu Laporan Manual
  submitReport(payload: SubmitReportPayload): Promise<{
    case: Case;
    report: ManualReport;
    deduplicated: boolean;
  }> {
    if (payload.file) {
      const formData = new FormData();
      formData.append("source_type", payload.source_type);
      formData.append("discovered_at", payload.discovered_at);
      formData.append("description", payload.description);

      formData.append("file", payload.file);
      return request<{
        case: Case;
        report: ManualReport;
        deduplicated: boolean;
      }>("/api/reports", {
        method: "POST",
        body: formData,
      });
    }

    return request<{ case: Case; report: ManualReport; deduplicated: boolean }>(
      "/api/reports",
      {
        method: "POST",
        body: JSON.stringify({
          source_type: payload.source_type,
          discovered_at: payload.discovered_at,
          description: payload.description,
        }),
      },
    );
  },

  // Manajemen Kasus & Investigasi Agen
  listCases(): Promise<{ cases: Case[] }> {
    return request<{ cases: Case[] }>("/api/cases");
  },

  getCaseDetail(caseId: string): Promise<CaseDetailResponse> {
    return request<CaseDetailResponse>(
      `/api/cases/${encodeURIComponent(caseId)}`,
    );
  },

  startInvestigation(
    caseId: string,
  ): Promise<{ case_id: string; status: "started" }> {
    return request<{ case_id: string; status: "started" }>(
      `/api/cases/${encodeURIComponent(caseId)}/investigate`,
      {
        method: "POST",
      },
    );
  },

  submitHitl1Decision(
    caseId: string,
    payload: Hitl1DecisionPayload,
  ): Promise<{ case: Case }> {
    return request<{ case: Case }>(
      `/api/cases/${encodeURIComponent(caseId)}/decision`,
      {
        method: "POST",
        body: JSON.stringify(payload),
      },
    );
  },

  // Draf Surat & HITL 2
  listDrafts(caseId: string): Promise<{ drafts: NoticeDraft[] }> {
    return request<{ drafts: NoticeDraft[] }>(
      `/api/cases/${encodeURIComponent(caseId)}/drafts`,
    );
  },

  getDraft(id: string) {
    return request<{ draft: NoticeDraft; approvals: Approval[] | null }>(
      `/api/drafts/${encodeURIComponent(id)}`,
    );
  },
  createDraft(
    caseId: string,
    payload: UpdateDraftPayload & {
      recipient_type: NoticeDraft["recipient_type"];
      evidence_refs: string[];
    },
  ) {
    return request<{ draft: NoticeDraft }>(
      `/api/cases/${encodeURIComponent(caseId)}/drafts`,
      { method: "POST", body: JSON.stringify(payload) },
    );
  },
  updateDraft(
    draftId: string,
    payload: UpdateDraftPayload,
  ): Promise<{ draft: NoticeDraft }> {
    return request<{ draft: NoticeDraft }>(
      `/api/drafts/${encodeURIComponent(draftId)}`,
      {
        method: "PUT",
        body: JSON.stringify(payload),
      },
    );
  },

  approveDraft(
    draftId: string,
    payload: DraftApprovalPayload,
  ): Promise<{ draft: NoticeDraft; approval: Approval; hitl_token?: string }> {
    return request<{
      draft: NoticeDraft;
      approval: Approval;
      hitl_token?: string;
    }>(`/api/drafts/${encodeURIComponent(draftId)}/approve`, {
      method: "POST",
      body: JSON.stringify(payload),
    });
  },

  rejectDraft(
    draftId: string,
    payload: DraftApprovalPayload,
  ): Promise<{ draft: NoticeDraft; approval: Approval }> {
    return request<{ draft: NoticeDraft; approval: Approval }>(
      `/api/drafts/${encodeURIComponent(draftId)}/reject`,
      {
        method: "POST",
        body: JSON.stringify(payload),
      },
    );
  },

  dispatchDraft(
    draftId: string,
    hitlToken: string,
  ): Promise<{ notice: DispatchedNotice }> {
    return request<{ notice: DispatchedNotice }>(
      `/api/drafts/${encodeURIComponent(draftId)}/dispatch`,
      {
        method: "POST",
        body: JSON.stringify({ hitl_token: hitlToken }),
      },
    );
  },

  getDraftPdfUrl(draftId: string): string {
    return `/api/drafts/${encodeURIComponent(draftId)}/pdf`;
  },

  // Audit Log & Inbox Simulasi
  listAudit(caseId?: string): Promise<{ events: AuditEvent[] }> {
    const query = caseId ? `?case_id=${encodeURIComponent(caseId)}` : "";
    return request<{ events: AuditEvent[] }>(`/api/audit${query}`);
  },

  verifyAuditChain(): Promise<AuditVerifyResponse> {
    return request<AuditVerifyResponse>("/api/audit/verify");
  },

  listInbox(): Promise<{ notices: DispatchedNotice[] }> {
    return request<{ notices: DispatchedNotice[] }>("/api/inbox");
  },
};
