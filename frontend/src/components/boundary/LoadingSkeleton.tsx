import type { HTMLAttributes } from "react";

interface SkeletonBlockProps extends HTMLAttributes<HTMLDivElement> {
  className?: string;
}

export function SkeletonBlock({ className = "", ...props }: SkeletonBlockProps) {
  return (
    <div
      aria-hidden="true"
      className={`sekura-skeleton rounded-[var(--sekura-radius-sm)] ${className}`}
      {...props}
    />
  );
}

export function SkeletonTable({ rows = 5 }: { rows?: number }) {
  return (
    <div
      className="sekura-card overflow-hidden"
      role="status"
      aria-label="Memuat daftar data"
    >
      <div className="border-b border-[var(--sekura-border)] bg-[var(--sekura-surface-muted)] px-4 py-3 flex items-center gap-4">
        <SkeletonBlock className="h-4 w-28" />
        <SkeletonBlock className="h-4 w-44 hidden sm:block" />
        <SkeletonBlock className="h-4 w-24 ml-auto" />
      </div>
      <div className="divide-y divide-[var(--sekura-border)]">
        {Array.from({ length: rows }).map((_, index) => (
          <div key={index} className="px-4 py-4 flex items-center gap-4">
            <div className="flex-1 min-w-0 space-y-2">
              <SkeletonBlock className="h-4 w-3/5 max-w-xs" />
              <SkeletonBlock className="h-3 w-2/5 max-w-[180px]" />
            </div>
            <SkeletonBlock className="h-6 w-24 rounded-full shrink-0" />
            <SkeletonBlock className="h-6 w-28 rounded-full hidden md:block shrink-0" />
          </div>
        ))}
      </div>
    </div>
  );
}

export function CaseDetailSkeleton() {
  return (
    <div className="space-y-6" role="status" aria-label="Memuat detail kasus">
      <div className="sekura-card p-6 space-y-4">
        <div className="flex flex-wrap items-center justify-between gap-4">
          <div className="space-y-2 flex-1 min-w-[200px]">
            <SkeletonBlock className="h-4 w-32" />
            <SkeletonBlock className="h-7 w-3/4 max-w-lg" />
          </div>
          <div className="flex items-center gap-3">
            <SkeletonBlock className="h-8 w-32 rounded-full" />
            <SkeletonBlock className="h-8 w-36 rounded-full" />
          </div>
        </div>
        <SkeletonBlock className="h-16 w-full" />
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-12 gap-6">
        <div className="lg:col-span-7 space-y-6">
          <div className="sekura-card p-5 space-y-4">
            <SkeletonBlock className="h-5 w-48" />
            <SkeletonBlock className="h-24 w-full" />
            <SkeletonBlock className="h-24 w-full" />
          </div>
        </div>
        <div className="lg:col-span-5 space-y-6">
          <div className="sekura-card p-5 space-y-4">
            <SkeletonBlock className="h-5 w-40" />
            <SkeletonBlock className="h-32 w-full" />
            <SkeletonBlock className="h-10 w-full" />
          </div>
        </div>
      </div>
    </div>
  );
}

export function LoadingSkeleton({
  variant = "table",
  rows = 5,
}: {
  variant?: "table" | "detail" | "cards";
  rows?: number;
}) {
  if (variant === "detail") {
    return <CaseDetailSkeleton />;
  }

  if (variant === "cards") {
    return (
      <div
        className="grid grid-cols-1 md:grid-cols-2 gap-4"
        role="status"
        aria-label="Memuat kartu data"
      >
        {Array.from({ length: rows }).map((_, idx) => (
          <div key={idx} className="sekura-card p-5 space-y-3">
            <SkeletonBlock className="h-4 w-1/3" />
            <SkeletonBlock className="h-5 w-4/5" />
            <SkeletonBlock className="h-12 w-full" />
          </div>
        ))}
      </div>
    );
  }

  return <SkeletonTable rows={rows} />;
}
