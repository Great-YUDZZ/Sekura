import { useCallback, useEffect, useState } from "react";
import { ApiError, api } from "./lib/api";
import type { User, UserRole } from "./types/sekura";
import { useToast } from "./components/boundary/ToastProvider";
import { LoadingSkeleton } from "./components/boundary/LoadingSkeleton";
import { AppShell, type AppNavRoute } from "./components/layout/AppShell";
import { LoginPage } from "./pages/LoginPage";
import { CasesDashboardPage } from "./pages/CasesDashboardPage";
import { ExportGatePage } from "./pages/ExportGatePage";
import { ReportIntakePage } from "./pages/ReportIntakePage";
import { CaseDetailPage } from "./pages/CaseDetailPage";
import { AuditAndInboxPage } from "./pages/AuditAndInboxPage";

type AppRouteState =
  | { view: "cases" }
  | { view: "export-gate" }
  | { view: "report-intake" }
  | { view: "audit-inbox" }
  | { view: "case-detail"; caseId: string };

function parseHashRoute(): AppRouteState {
  const hash = window.location.hash.replace(/^#/, "");
  if (hash.startsWith("/cases/")) {
    const id = decodeURIComponent(hash.slice("/cases/".length));
    if (id) {
      return { view: "case-detail", caseId: id };
    }
  }
  if (hash === "/export-gate") return { view: "export-gate" };
  if (hash === "/report-intake") return { view: "report-intake" };
  if (hash === "/audit-inbox") return { view: "audit-inbox" };
  return { view: "cases" };
}

function writeHashRoute(route: AppRouteState) {
  let targetHash = "#/cases";
  switch (route.view) {
    case "cases":
      targetHash = "#/cases";
      break;
    case "export-gate":
      targetHash = "#/export-gate";
      break;
    case "report-intake":
      targetHash = "#/report-intake";
      break;
    case "audit-inbox":
      targetHash = "#/audit-inbox";
      break;
    case "case-detail":
      targetHash = `#/cases/${encodeURIComponent(route.caseId)}`;
      break;
  }
  if (window.location.hash !== targetHash) {
    window.location.hash = targetHash;
  }
}

export function App() {
  const { pushToast } = useToast();
  const [user, setUser] = useState<User | null>(null);
  const [checkingSession, setCheckingSession] = useState(true);
  const [switchingRole, setSwitchingRole] = useState(false);
  const [route, setRoute] = useState<AppRouteState>(() => parseHashRoute());

  const navigate = useCallback((next: AppRouteState) => {
    writeHashRoute(next);
    setRoute(next);
  }, []);

  useEffect(() => {
    const onHashChange = () => {
      setRoute(parseHashRoute());
    };
    window.addEventListener("hashchange", onHashChange);
    return () => window.removeEventListener("hashchange", onHashChange);
  }, []);

  useEffect(() => {
    let mounted = true;
    const verifySession = async () => {
      try {
        const res = await api.me();
        if (mounted) {
          setUser(res.user);
        }
      } catch {
        if (mounted) {
          setUser(null);
        }
      } finally {
        if (mounted) {
          setCheckingSession(false);
        }
      }
    };
    void verifySession();
    return () => {
      mounted = false;
    };
  }, []);

  const handleSwitchRole = async (role: UserRole) => {
    setSwitchingRole(true);
    try {
      const res = await api.demoLogin(role);
      setUser(res.user);
      pushToast({
        tone: "info",
        title: "Peran Demo Diperbarui",
        description: `Sekarang aktif sebagai ${res.user.name} (${res.user.role}).`,
      });
    } catch (err) {
      pushToast({
        tone: "error",
        title: "Gagal Mengganti Peran",
        description:
          err instanceof ApiError ? err.message : "Terjadi kesalahan server.",
      });
    } finally {
      setSwitchingRole(false);
    }
  };

  const handleLogout = async () => {
    try {
      await api.logout();
    } catch {
      // Tetap bersihkan sesi klien meskipun cookie sudah kedaluwarsa
    } finally {
      setUser(null);
      navigate({ view: "cases" });
      pushToast({
        tone: "info",
        title: "Sesi Diakhiri",
        description: "Anda telah keluar dari Sekura.",
      });
    }
  };

  if (checkingSession) {
    return (
      <div className="min-h-screen bg-[var(--sekura-canvas)] flex items-center justify-center p-6">
        <div className="w-full max-w-xl">
          <LoadingSkeleton variant="cards" rows={2} />
        </div>
      </div>
    );
  }

  if (!user) {
    return <LoginPage onLoginSuccess={(loggedInUser) => setUser(loggedInUser)} />;
  }

  const activeNav: AppNavRoute =
    route.view === "case-detail" ? "cases" : route.view;

  return (
    <AppShell
      user={user}
      activeNav={activeNav}
      onNavigate={(nav) => navigate({ view: nav })}
      onSwitchRole={handleSwitchRole}
      onLogout={handleLogout}
      switchingRole={switchingRole}
    >
      {route.view === "cases" ? (
        <CasesDashboardPage
          onSelectCase={(caseId) => navigate({ view: "case-detail", caseId })}
          onNavigate={(nav) => navigate({ view: nav })}
        />
      ) : null}

      {route.view === "export-gate" ? (
        <ExportGatePage
          currentUser={user}
          onOpenCase={(caseId) => navigate({ view: "case-detail", caseId })}
        />
      ) : null}

      {route.view === "report-intake" ? (
        <ReportIntakePage
          onCaseCreated={(caseId) => navigate({ view: "case-detail", caseId })}
        />
      ) : null}

      {route.view === "case-detail" ? (
        <CaseDetailPage
          caseId={route.caseId}
          currentUser={user}
          onBack={() => navigate({ view: "cases" })}
          onSwitchRole={handleSwitchRole}
        />
      ) : null}

      {route.view === "audit-inbox" ? <AuditAndInboxPage /> : null}
    </AppShell>
  );
}

export default App;
