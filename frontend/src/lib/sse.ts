import type { AgentTrace } from "../types/sekura";

export interface TraceStreamHandlers {
  onTrace: (trace: AgentTrace) => void;
  onStatusChange?: (
    status: "connecting" | "connected" | "closed" | "error",
  ) => void;
  onDone?: () => void;
}

export function subscribeCaseTraces(
  caseId: string,
  handlers: TraceStreamHandlers,
): () => void {
  const url = `/api/cases/${encodeURIComponent(caseId)}/traces/stream`;
  handlers.onStatusChange?.("connecting");

  const source = new EventSource(url, { withCredentials: true });
  let closedByCaller = false;

  const handleParsedTrace = (rawData: string) => {
    try {
      const parsed = JSON.parse(rawData) as AgentTrace;
      if (
        !closedByCaller &&
        parsed?.case_id === caseId &&
        typeof parsed.id === "string" &&
        typeof parsed.message === "string"
      ) {
        handlers.onTrace(parsed);
      }
    } catch {
      // Abaikan frame non-JSON seperti heartbeat
    }
  };

  source.onopen = () => {
    if (!closedByCaller) {
      handlers.onStatusChange?.("connected");
    }
  };

  source.onmessage = (event: MessageEvent<string>) => {
    handleParsedTrace(event.data);
  };

  source.addEventListener("trace", (event: Event) => {
    const msgEvent = event as MessageEvent<string>;
    handleParsedTrace(msgEvent.data);
  });

  source.addEventListener("done", () => {
    handlers.onStatusChange?.("closed");
    handlers.onDone?.();
    closedByCaller = true;
    source.close();
  });

  source.onerror = () => {
    if (!closedByCaller) {
      handlers.onStatusChange?.("error");
    }
  };

  return () => {
    closedByCaller = true;
    source.close();
    handlers.onStatusChange?.("closed");
  };
}
