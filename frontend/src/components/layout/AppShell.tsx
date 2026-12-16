import { useEffect, useState, type ReactNode } from "react";
import {
  PanelsTopLeft,
  FilePlus2,
  Inbox,
  LogOut,
  Menu,
  ShieldCheck,
  Server,
  ChevronsUpDown,
  SlidersHorizontal,
} from "lucide-react";
import { api } from "../../lib/api";
import type { User, UserRole } from "../../types/sekura";
import { Logo, Modal } from "./UI";
const navItems = [
  ["cases", "Dashboard Kasus", PanelsTopLeft],
  ["export-gate", "Gerbang Ekspor", ShieldCheck],
  ["report-intake", "Laporan Manual", FilePlus2],
  ["audit-inbox", "Audit Log & Inbox", Inbox],
  ["setup", "Setup & Integrasi", SlidersHorizontal],
] as const;
export type AppNavRoute = (typeof navItems)[number][0];
interface AppShellProps {
  user: User;
  activeNav: AppNavRoute;
  onNavigate: (route: AppNavRoute) => void;
  onSwitchRole: (role: UserRole) => Promise<void>;
  onLogout: () => Promise<void>;
  switchingRole?: boolean;
  children: ReactNode;
}
export function AppShell({
  user,
  activeNav,
  onNavigate,
  onSwitchRole,
  onLogout,
  switchingRole,
  children,
}: AppShellProps) {
  const [menu, setMenu] = useState(false);
  const [health, setHealth] = useState("Menghubungkan…");
  useEffect(() => {
    let active = true;
    const check = () =>
      api
        .health()
        .then((x) => {
          if (active) setHealth(x.storage_mode + " · " + x.llm_provider);
        })
        .catch(() => {
          if (active) setHealth("API tidak terjangkau");
        });
    check();
    const timer = setInterval(check, 60000);
    return () => {
      active = false;
      clearInterval(timer);
    };
  }, []);
  const visibleNavItems = navItems.filter(
    ([id]) =>
      id !== "setup" || user.role === "cto" || user.role === "backup_approver",
  );
  const nav = (
    <nav aria-label="Ruang kerja">
      {visibleNavItems.map(([id, title, Icon]) => (
        <button
          key={id}
          aria-current={activeNav === id ? "page" : undefined}
          onClick={() => {
            setMenu(false);
            onNavigate(id);
          }}
        >
          <Icon size={18} />
          {title}
        </button>
      ))}
    </nav>
  );
  return (
    <div className="workspace">
      <aside className="sidebar">
        <Logo />
        <div className="eyebrow">Ruang kerja</div>
        {nav}
        <small>
          <Server size={15} />
          {health}
        </small>
      </aside>
      {menu && (
        <Modal title="Navigasi" drawer close={() => setMenu(false)}>
          {nav}
          <p>{health}</p>
        </Modal>
      )}
      <div className="min-w-0">
        <header className="workbar">
          <button
            aria-label="Buka menu"
            className="btn icon mobile"
            onClick={() => setMenu(true)}
          >
            <Menu />
          </button>
          <div className="profile">
            <b>{user.name.split(" (")[0]}</b>
            <span>{user.email}</span>
          </div>
          <label className="role">
            <span>Peran demo</span>
            <select
              aria-label="Ganti peran demo"
              value={user.role}
              disabled={switchingRole}
              onChange={(e) => void onSwitchRole(e.target.value as UserRole)}
            >
              <option value="cto">CTO</option>
              <option value="backup_approver">CEO / Legal</option>
              <option value="engineer">Backend Engineer</option>
            </select>
            <ChevronsUpDown size={14} />
          </label>
          <button
            className="btn icon"
            aria-label="Keluar"
            data-tip="Keluar"
            disabled={switchingRole}
            onClick={() => void onLogout()}
          >
            <LogOut />
          </button>
        </header>
        <main
          key={location.pathname + user.id}
          className="workbody"
          inert={switchingRole}
        >
          {children}
        </main>
      </div>
    </div>
  );
}
