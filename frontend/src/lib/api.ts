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
} from "../types/sekura";

export class ApiError extends Error {
  status: number;
  code?: string;
  details?: unknown;

  constructor(message: string, status: number, code?: string, details?: unknown) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
    this.details = details;
  }
}

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers);
  const isFormData = typeof FormData !== "undefined" && init.body instanceof FormData;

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
      } else if (typeof record.message === "string" && record.message.trim().length > 0) {
        message = record.message;
      }
      if (typeof record.code === "string") {
        code = record.code;
      }
    } else if (typeof parsedBody === "string" && parsedBody.trim().length > 0) {
      message = parsedBody;
    }

    throw new ApiError(message, response.status, code, parsedBody);
  }

  return parsedBody as T;
}

export const api = {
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

  createPermit(payload: CreatePermitPayload): Promise<{ permit: ExportPermit }> {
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
    merged: boolean;
  }> {
    if (payload.file) {
      const formData = new FormData();
      formData.append("source_type", payload.source_type);
      formData.append("discovered_at", payload.discovered_at);
      formData.append("description", payload.description);
      if (payload.involved_user_id) {
        formData.append("involved_user_id", payload.involved_user_id);
      }
      formData.append("file", payload.file);
      return request<{ case: Case; report: ManualReport; merged: boolean }>(
        "/api/reports",
        {
          method: "POST",
          body: formData,
        },
      );
    }

    return request<{ case: Case; report: ManualReport; merged: boolean }>(
      "/api/reports",
      {
        method: "POST",
        body: JSON.stringify({
          source_type: payload.source_type,
          discovered_at: payload.discovered_at,
          description: payload.description,
          involved_user_id: payload.involved_user_id || undefined,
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

  startInvestigation(caseId: string): Promise<{ case: Case; started?: boolean }> {
    return request<{ case: Case; started?: boolean }>(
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
  ): Promise<{ draft: NoticeDraft; approval: Approval }> {
    return request<{ draft: NoticeDraft; approval: Approval }>(
      `/api/drafts/${encodeURIComponent(draftId)}/approve`,
      {
        method: "POST",
        body: JSON.stringify(payload),
      },
    );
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
  ): Promise<{ notice: DispatchedNotice; case: Case; draft: NoticeDraft }> {
    return request<{ notice: DispatchedNotice; case: Case; draft: NoticeDraft }>(
      `/api/drafts/${encodeURIComponent(draftId)}/dispatch`,
      {
        method: "POST",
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
