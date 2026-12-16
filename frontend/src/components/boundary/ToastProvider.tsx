import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
  type ReactNode,
} from "react";
import { AlertTriangle, CheckCircle2, Info, X, XCircle } from "lucide-react";

export type ToastTone = "success" | "error" | "warning" | "info";

export interface ToastInput {
  tone: ToastTone;
  title: string;
  description?: string;
  durationMs?: number;
}

interface ToastItem extends ToastInput {
  leaving?: boolean;
  id: string;
}

interface ToastContextValue {
  pushToast: (toast: ToastInput) => void;
  dismissToast: (id: string) => void;
}

const ToastContext = createContext<ToastContextValue | null>(null);

const toneClasses: Record<ToastTone, string> = {
  success:
    "border-[var(--sekura-status-success-border)] bg-[var(--sekura-surface)] text-[var(--sekura-ink)]",
  error:
    "border-[var(--sekura-status-danger-border)] bg-[var(--sekura-surface)] text-[var(--sekura-ink)]",
  warning:
    "border-[var(--sekura-status-warning-border)] bg-[var(--sekura-surface)] text-[var(--sekura-ink)]",
  info: "border-[var(--sekura-status-info-border)] bg-[var(--sekura-surface)] text-[var(--sekura-ink)]",
};

const iconColorClasses: Record<ToastTone, string> = {
  success: "text-[var(--sekura-status-success-fg)]",
  error: "text-[var(--sekura-status-danger-fg)]",
  warning: "text-[var(--sekura-status-warning-fg)]",
  info: "text-[var(--sekura-status-info-fg)]",
};

function ToastIcon({ tone }: { tone: ToastTone }) {
  const cls = `w-5 h-5 shrink-0 ${iconColorClasses[tone]}`;
  switch (tone) {
    case "success":
      return <CheckCircle2 className={cls} />;
    case "error":
      return <XCircle className={cls} />;
    case "warning":
      return <AlertTriangle className={cls} />;
    case "info":
      return <Info className={cls} />;
  }
}

export function ToastProvider({ children }: { children: ReactNode }) {
  const [toasts, setToasts] = useState<ToastItem[]>([]);
  const timersRef = useRef<Map<string, number>>(new Map());

  const dismissToast = useCallback((id: string) => {
    const timer = timersRef.current.get(id);
    if (timer !== undefined) {
      window.clearTimeout(timer);
      timersRef.current.delete(id);
    }
    setToasts((prev) =>
      prev.map((item) => (item.id === id ? { ...item, leaving: true } : item)),
    );
    timersRef.current.set(
      id,
      window.setTimeout(() => {
        setToasts((prev) => prev.filter((item) => item.id !== id));
        timersRef.current.delete(id);
      }, 160),
    );
  }, []);

  const pushToast = useCallback(
    (input: ToastInput) => {
      const id = `${Date.now()}-${Math.random().toString(36).slice(2, 8)}`;
      const durationMs = input.durationMs ?? 3400;
      setToasts((prev) => [...prev.slice(-1), { ...input, id }]);

      if (durationMs > 0) {
        const timer = window.setTimeout(() => {
          dismissToast(id);
        }, durationMs);
        timersRef.current.set(id, timer);
      }
    },
    [dismissToast],
  );

  useEffect(() => {
    const timers = timersRef.current;
    return () => {
      timers.forEach((timer) => window.clearTimeout(timer));
      timers.clear();
    };
  }, []);

  const value = useMemo(
    () => ({ pushToast, dismissToast }),
    [pushToast, dismissToast],
  );

  return (
    <ToastContext.Provider value={value}>
      {children}
      <div
        aria-live="polite"
        aria-atomic="false"
        className="fixed bottom-4 right-4 z-50 flex flex-col gap-2.5 w-[calc(100vw-2rem)] max-w-sm pointer-events-none"
      >
        {toasts.map((toast) => (
          <div
            key={toast.id}
            role="status"
            data-leaving={toast.leaving}
            className={`pointer-events-auto rounded-[var(--sekura-radius-md)] border p-3.5 shadow-[var(--sekura-shadow-md)] flex items-start gap-3 ${toneClasses[toast.tone]}`}
          >
            <ToastIcon tone={toast.tone} />
            <div className="flex-1 min-w-0">
              <p className="text-sm font-semibold leading-snug">
                {toast.title}
              </p>
              {toast.description ? (
                <p className="mt-0.5 text-xs text-[var(--sekura-ink-secondary)] break-words">
                  {toast.description}
                </p>
              ) : null}
            </div>
            <button
              type="button"
              onClick={() => dismissToast(toast.id)}
              aria-label="Tutup notifikasi"
              className="text-[var(--sekura-ink-muted)] hover:text-[var(--sekura-ink)] p-0.5 rounded cursor-pointer"
            >
              <X className="w-4 h-4" />
            </button>
          </div>
        ))}
      </div>
    </ToastContext.Provider>
  );
}

export function useToast(): ToastContextValue {
  const ctx = useContext(ToastContext);
  if (!ctx) {
    throw new Error("useToast harus dipanggil di dalam ToastProvider");
  }
  return ctx;
}
