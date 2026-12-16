import { useState, type ReactNode } from "react";
import {
  FileWarning,
  Inbox,
  LogOut,
  Menu,
  Shield,
  ShieldAlert,
  ShieldCheck,
  UserCheck,
  X,
} from "lucide-react";
import type { User, UserRole } from "../../types/sekura";

export type AppNavRoute =
  | "cases"
  | "export-gate"
  | "report-intake"
  | "audit-inbox";

interface AppShellProps {
  user: User;
  activeNav: AppNavRoute;
  onNavigate: (route: AppNavRoute) => void;
  onSwitchRole: (role: UserRole) => Promise<void>;
  onLogout: () => Promise<void>;
  switchingRole?: boolean;
  children: ReactNode;
}

const navItems: Array<{
  id: AppNavRoute;
  label: string;
  description: string;
  icon: typeof Shield;
}> = [
  {
    id: "cases",
    label: "Kasus & Countdown",
    description: "Daftar insiden & batas 72 jam",
    icon: ShieldAlert,
  },
  {
    id: "export-gate",
    label: "Gerbang Ekspor",
    description: "Simulasi izin & break-glass",
    icon: ShieldCheck,
  },
  {
    id: "report-intake",
    label: "Laporan Manual",
    description: "Pintu laporan dugaan bocor",
    icon: FileWarning,
  },
  {
    id: "audit-inbox",
    label: "Audit & Inbox",
    description: "Rantai hash & kotak surat",
    icon: Inbox,
  },
];

export function formatRoleLabel(role: UserRole): string {
  switch (role) {
    case "cto":
      return "CTO (Utama)";
    case "backup_approver":
      return "CEO / Legal (Cadangan)";
    case "engineer":
      return "Engineer";
  }
}

function RoleBadge({ role }: { role: UserRole }) {
  const styles: Record<UserRole, string> = {
    cto: "bg-[var(--sekura-status-info-bg)] text-[var(--sekura-status-info-fg)] border-[var(--sekura-status-info-border)]",
    backup_approver:
      "bg-[var(--sekura-status-warning-bg)] text-[var(--sekura-status-warning-fg)] border-[var(--sekura-status-warning-border)]",
    engineer:
      "bg-[var(--sekura-status-neutral-bg)] text-[var(--sekura-status-neutral-fg)] border-[var(--sekura-status-neutral-border)]",
  };

  return (
    <span
      className={`inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-xs font-semibold border ${styles[role]}`}
    >
      <UserCheck className="w-3.5 h-3.5 shrink-0" />
      {formatRoleLabel(role)}
    </span>
  );
}

export function AppShell({
  user,
  activeNav,
  onNavigate,
  onSwitchRole,
  onLogout,
  switchingRole = false,
  children,
}: AppShellProps) {
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false);

  const handleSelectNav = (route: AppNavRoute) => {
    onNavigate(route);
    setMobileMenuOpen(false);
  };

  const sidebarContent = (
    <div className="flex flex-col h-full">
      <div className="px-4 py-5 border-b border-[var(--sekura-border)] flex items-center justify-between gap-2">
        <div className="flex items-center gap-2.5 min-w-0">
          <div className="w-9 h-9 rounded-[var(--sekura-radius-sm)] bg-[var(--sekura-accent)] text-[var(--sekura-ink-inverse)] flex items-center justify-center shrink-0">
            <Shield className="w-5 h-5" />
          </div>
          <div className="min-w-0">
            <p className="text-sm font-bold tracking-tight text-[var(--sekura-ink)] truncate">
              Sekura
            </p>
            <p className="text-xs text-[var(--sekura-ink-muted)] truncate">
              Respons Insiden UU PDP
            </p>
          </div>
        </div>
        <button
          type="button"
          onClick={() => setMobileMenuOpen(false)}
          aria-label="Tutup menu navigasi"
          className="lg:hidden p-1.5 rounded-[var(--sekura-radius-sm)] text-[var(--sekura-ink-muted)] hover:bg-[var(--sekura-surface-muted)] cursor-pointer"
        >
          <X className="w-5 h-5" />
        </button>
      </div>

      <nav aria-label="Navigasi utama" className="flex-1 p-3 space-y-1 overflow-y-auto">
        {navItems.map((item) => {
          const Icon = item.icon;
          const isActive = activeNav === item.id;
          return (
            <button
              key={item.id}
              type="button"
              onClick={() => handleSelectNav(item.id)}
              className={`w-full text-left px-3 py-2.5 rounded-[var(--sekura-radius-sm)] flex items-start gap-3 transition-colors cursor-pointer ${
                isActive
                  ? "bg-[var(--sekura-accent-soft)] text-[var(--sekura-accent)] border border-[var(--sekura-accent-border)]"
                  : "text-[var(--sekura-ink-secondary)] hover:bg-[var(--sekura-surface-muted)] border border-transparent"
              }`}
            >
              <Icon
                className={`w-4 h-4 mt-0.5 shrink-0 ${
                  isActive
                    ? "text-[var(--sekura-accent)]"
                    : "text-[var(--sekura-ink-muted)]"
                }`}
              />
              <div className="min-w-0">
                <p className="text-sm font-semibold leading-tight truncate">
                  {item.label}
                </p>
                <p className="text-xs text-[var(--sekura-ink-muted)] mt-0.5 truncate">
                  {item.description}
                </p>
              </div>
            </button>
          );
        })}
      </nav>

      <div className="p-3 border-t border-[var(--sekura-border)] bg-[var(--sekura-surface-muted)]">
        <p className="text-[11px] font-semibold uppercase tracking-wider text-[var(--sekura-ink-muted)]">
          Prinsip Keamanan
        </p>
        <p className="mt-1 text-xs text-[var(--sekura-ink-secondary)] leading-relaxed">
          PII mentah tidak pernah dikirim ke LLM. Keputusan final tetap di tangan manusia.
        </p>
      </div>
    </div>
  );

  return (
    <div className="min-h-screen flex bg-[var(--sekura-canvas)] text-[var(--sekura-ink)] overflow-x-hidden">
      {/* Desktop Sidebar */}
      <aside className="hidden lg:block w-64 shrink-0 bg-[var(--sekura-surface)] border-r border-[var(--sekura-border)]">
        <div className="sticky top-0 h-screen">{sidebarContent}</div>
      </aside>

      {/* Mobile Drawer */}
      {mobileMenuOpen ? (
        <div className="fixed inset-0 z-40 lg:hidden flex">
          <div
            className="fixed inset-0 bg-black/35"
            onClick={() => setMobileMenuOpen(false)}
          />
          <aside className="relative z-10 w-72 max-w-[85vw] bg-[var(--sekura-surface)] border-r border-[var(--sekura-border)] h-full">
            {sidebarContent}
          </aside>
        </div>
      ) : null}

      {/* Main Content Area */}
      <div className="flex-1 min-w-0 flex flex-col">
        <header className="sticky top-0 z-30 bg-[var(--sekura-surface)] border-b border-[var(--sekura-border)] px-4 sm:px-6 py-3">
          <div className="max-w-7xl mx-auto flex flex-wrap items-center justify-between gap-3">
            <div className="flex items-center gap-3 min-w-0">
              <button
                type="button"
                onClick={() => setMobileMenuOpen(true)}
                aria-label="Buka menu navigasi"
                className="lg:hidden p-2 rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border)] text-[var(--sekura-ink-secondary)] hover:bg-[var(--sekura-surface-muted)] cursor-pointer"
              >
                <Menu className="w-4 h-4" />
              </button>
              <div className="min-w-0">
                <p className="text-sm font-semibold text-[var(--sekura-ink)] truncate">
                  {user.name}
                </p>
                <p className="text-xs text-[var(--sekura-ink-muted)] truncate">
                  {user.email}
                </p>
              </div>
              <div className="hidden sm:block shrink-0">
                <RoleBadge role={user.role} />
              </div>
            </div>

            <div className="flex flex-wrap items-center gap-2">
              <div className="flex items-center gap-1.5">
                <label
                  htmlFor="demo-role-switcher"
                  className="text-xs font-medium text-[var(--sekura-ink-muted)] hidden md:inline"
                >
                  Ganti Peran Demo:
                </label>
                <select
                  id="demo-role-switcher"
                  value={user.role}
                  disabled={switchingRole}
                  onChange={(e) => {
                    void onSwitchRole(e.target.value as UserRole);
                  }}
                  className="text-xs font-medium rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border-strong)] bg-[var(--sekura-surface)] text-[var(--sekura-ink)] px-2.5 py-1.5 sekura-focus-ring cursor-pointer disabled:opacity-60"
                >
                  <option value="cto">CTO (Utama)</option>
                  <option value="backup_approver">CEO / Legal (Backup Approver)</option>
                  <option value="engineer">Engineer</option>
                </select>
              </div>

              <button
                type="button"
                onClick={() => {
                  void onLogout();
                }}
                className="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs font-semibold rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border-strong)] bg-[var(--sekura-surface)] text-[var(--sekura-ink-secondary)] hover:bg-[var(--sekura-surface-muted)] transition-colors cursor-pointer"
              >
                <LogOut className="w-3.5 h-3.5" />
                Keluar
              </button>
            </div>
          </div>
        </header>

        <main className="flex-1 min-w-0 px-4 sm:px-6 py-6">
          <div className="max-w-7xl mx-auto min-w-0">{children}</div>
        </main>
      </div>
    </div>
  );
}
