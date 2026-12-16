import { ShieldAlert, UserCheck } from "lucide-react";
import type { User, UserRole } from "../../types/sekura";

interface SodWarningBannerProps {
  currentUser: User;
  involvedUserId: string;
  onQuickSwitchRole?: (role: UserRole) => Promise<void>;
}

export function isSodConflict(
  currentUser: User,
  involvedUserId: string,
): boolean {
  return Boolean(involvedUserId) && currentUser.id === involvedUserId;
}

export function canActAsApprover(
  currentUser: User,
  involvedUserId: string,
): boolean {
  if (isSodConflict(currentUser, involvedUserId)) {
    return false;
  }
  return currentUser.role === "cto" || currentUser.role === "backup_approver";
}

export function SodWarningBanner({
  currentUser,
  involvedUserId,
  onQuickSwitchRole,
}: SodWarningBannerProps) {
  const sodConflict = isSodConflict(currentUser, involvedUserId);
  const backup = currentUser.role === "backup_approver";

  if (!sodConflict) {
    return null;
  }

  return (
    <div
      role="alert"
      className="rounded-[var(--sekura-radius-md)] border border-[var(--sekura-status-danger-border)] bg-[var(--sekura-status-danger-bg)] p-4 text-[var(--sekura-status-danger-fg)]"
    >
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="flex items-start gap-2.5 min-w-0 grow basis-72">
          <ShieldAlert className="w-5 h-5 shrink-0 mt-0.5" />
          <div className="min-w-0">
            <p className="text-sm font-semibold">
              Pemisahan Tugas (Separation of Duties) Aktif
            </p>
            <p className="text-xs mt-1 leading-relaxed">
              Akun Anda ({currentUser.name}) tercatat sebagai pihak yang
              terlibat pada kasus ini ({involvedUserId}). Server menolak
              permintaan Anda untuk memutuskan status kasus (HITL 1) maupun
              menyetujui surat (HITL 2). Minta persetujuan dari akun yang tidak
              terlibat.
            </p>
          </div>
        </div>
        {onQuickSwitchRole ? (
          <button
            type="button"
            onClick={() => {
              void onQuickSwitchRole(backup ? "cto" : "backup_approver");
            }}
            className="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs font-semibold rounded-[var(--sekura-radius-sm)] bg-[var(--sekura-surface)] text-[var(--sekura-status-danger-fg)] border border-[var(--sekura-status-danger-border)] hover:bg-[var(--sekura-surface-muted)] transition-colors cursor-pointer"
          >
            <UserCheck className="w-3.5 h-3.5" />
            {backup
              ? "Alihkan ke CTO"
              : "Alihkan ke Approver Cadangan (CEO/Legal)"}
          </button>
        ) : null}
      </div>
    </div>
  );
}
