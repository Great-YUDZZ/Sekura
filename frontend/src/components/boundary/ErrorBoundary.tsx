import { Component, type ErrorInfo, type ReactNode } from "react";
import { AlertTriangle, RefreshCw } from "lucide-react";

interface ErrorBoundaryProps {
  children: ReactNode;
  fallbackTitle?: string;
}

interface ErrorBoundaryState {
  hasError: boolean;
  errorMessage: string;
}

export class ErrorBoundary extends Component<
  ErrorBoundaryProps,
  ErrorBoundaryState
> {
  constructor(props: ErrorBoundaryProps) {
    super(props);
    this.state = {
      hasError: false,
      errorMessage: "",
    };
  }

  static getDerivedStateFromError(error: Error): ErrorBoundaryState {
    return {
      hasError: true,
      errorMessage: error.message || "Terjadi kesalahan pada komponen antarmuka.",
    };
  }

  componentDidCatch(_error: Error, _errorInfo: ErrorInfo) {
    // Error boundary menangani fallback UI secara aman tanpa membocorkan stack ke user
  }

  handleReset = () => {
    this.setState({ hasError: false, errorMessage: "" });
  };

  render() {
    if (this.state.hasError) {
      return (
        <div className="min-h-[280px] flex items-center justify-center p-6">
          <div
            role="alert"
            className="sekura-card max-w-lg w-full p-6 border-[var(--sekura-status-danger-border)] bg-[var(--sekura-surface)]"
          >
            <div className="flex items-start gap-3">
              <div className="w-10 h-10 rounded-full bg-[var(--sekura-status-danger-bg)] text-[var(--sekura-status-danger-fg)] flex items-center justify-center shrink-0">
                <AlertTriangle className="w-5 h-5" />
              </div>
              <div className="min-w-0 flex-1">
                <h2 className="text-base font-semibold text-[var(--sekura-ink)]">
                  {this.props.fallbackTitle ?? "Terjadi Gangguan Tampilan"}
                </h2>
                <p className="mt-1 text-sm text-[var(--sekura-ink-secondary)] break-words">
                  {this.state.errorMessage}
                </p>
                <div className="mt-4 flex flex-wrap gap-2">
                  <button
                    type="button"
                    onClick={this.handleReset}
                    className="inline-flex items-center gap-2 px-3.5 py-2 text-sm font-medium rounded-[var(--sekura-radius-sm)] bg-[var(--sekura-accent)] text-[var(--sekura-ink-inverse)] hover:bg-[var(--sekura-accent-hover)] transition-colors cursor-pointer"
                  >
                    <RefreshCw className="w-4 h-4" />
                    Coba Muat Ulang Komponen
                  </button>
                  <button
                    type="button"
                    onClick={() => window.location.reload()}
                    className="inline-flex items-center gap-2 px-3.5 py-2 text-sm font-medium rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border-strong)] bg-[var(--sekura-surface)] text-[var(--sekura-ink-secondary)] hover:bg-[var(--sekura-surface-muted)] transition-colors cursor-pointer"
                  >
                    Muat Ulang Halaman
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
      );
    }

    return this.props.children;
  }
}

export function ErrorBanner({
  title = "Gagal memuat data",
  message,
  onRetry,
}: {
  title?: string;
  message: string;
  onRetry?: () => void;
}) {
  return (
    <div
      role="alert"
      className="rounded-[var(--sekura-radius-md)] border border-[var(--sekura-status-danger-border)] bg-[var(--sekura-status-danger-bg)] p-4 text-[var(--sekura-status-danger-fg)]"
    >
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="flex items-start gap-2.5 min-w-0 flex-1">
          <AlertTriangle className="w-5 h-5 shrink-0 mt-0.5" />
          <div className="min-w-0">
            <p className="text-sm font-semibold">{title}</p>
            <p className="text-sm mt-0.5 break-words">{message}</p>
          </div>
        </div>
        {onRetry ? (
          <button
            type="button"
            onClick={onRetry}
            className="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs font-semibold rounded-[var(--sekura-radius-sm)] bg-[var(--sekura-surface)] text-[var(--sekura-status-danger-fg)] border border-[var(--sekura-status-danger-border)] hover:bg-[var(--sekura-surface-muted)] transition-colors cursor-pointer shrink-0"
          >
            <RefreshCw className="w-3.5 h-3.5" />
            Coba Lagi
          </button>
        ) : null}
      </div>
    </div>
  );
}
