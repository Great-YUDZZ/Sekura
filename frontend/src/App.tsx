import { useEffect, useState } from "react";
import { api, ApiError } from "./lib/api";
import type { User, UserRole } from "./types/sekura";
import { useToast } from "./components/boundary/ToastProvider";
import { LoadingSkeleton } from "./components/boundary/LoadingSkeleton";
import { AppShell, type AppNavRoute } from "./components/layout/AppShell";
import { LoginPage } from "./pages/LoginPage";
import { LandingPage } from "./pages/LandingPage";
import { CasesDashboardPage } from "./pages/CasesDashboardPage";
import { ExportGatePage } from "./pages/ExportGatePage";
import { ReportIntakePage } from "./pages/ReportIntakePage";
import { CaseDetailPage } from "./pages/CaseDetailPage";
import { AuditAndInboxPage } from "./pages/AuditAndInboxPage";
import { SetupWizardPage } from "./pages/SetupWizardPage";

function readPath() {
  if (location.hash.startsWith("#/"))
    history.replaceState(
      null,
      "",
      "/" + location.hash.slice(2).replace(/^\/+/, ""),
    );
  return location.pathname.replace(/\/$/, "") || "/";
}
export function App() {
  const [path, setPath] = useState(readPath);
  const [user, setUser] = useState<User | null>(null);
  const [busy, setBusy] = useState(false);
  const [checking, setChecking] = useState(true);
  const [failed, setFailed] = useState(false);
  const [setupCompleted, setSetupCompleted] = useState<boolean | null>(null);
  const { pushToast } = useToast();
  const publicPage = path === "/" || path === "/login";
  function go(url: string) {
    if (location.pathname !== url) history.pushState(null, "", url);
    setPath(url);
    window.scrollTo({ top: 0, behavior: "instant" });
  }
  useEffect(() => {
    let active = true;
    api
      .getSetupStatus()
      .then((res) => {
        if (active) setSetupCompleted(res.setup_completed);
      })
      .catch(() => {
        if (active) setSetupCompleted(true);
      });
    return () => {
      active = false;
    };
  }, []);
  useEffect(() => {
    const pop = () => setPath(readPath());
    const expire = () => {
      setUser(null);
      pushToast({
        tone: "warning",
        title: "Sesi berakhir. Silakan masuk kembali.",
      });
    };
    window.addEventListener("popstate", pop);
    window.addEventListener("hashchange", pop);
    window.addEventListener("sessionExpired", expire);
    return () => {
      window.removeEventListener("popstate", pop);
      window.removeEventListener("hashchange", pop);
      window.removeEventListener("sessionExpired", expire);
    };
  }, [pushToast]);
  useEffect(() => {
    if (publicPage || user) return;
    let active = true;
    api
      .me()
      .then((x) => {
        if (active) setUser(x.user);
      })
      .catch((e) => {
        if (active && e.status !== 401) setFailed(true);
      })
      .finally(() => {
        if (active) setChecking(false);
      });
    return () => {
      active = false;
    };
  }, [publicPage, user]);
  function login(u: User) {
    setUser(u);
    setChecking(false);
    if (publicPage) go("/cases");
  }
  async function switchAccount(role?: UserRole) {
    setBusy(true);
    try {
      if (role) {
        login((await api.demoLogin(role)).user);
        pushToast({ tone: "info", title: "Peran demo diperbarui" });
      } else {
        await api.logout();
        setUser(null);
        go("/login");
      }
    } catch (e) {
      pushToast({
        tone: "error",
        title: e instanceof ApiError ? e.message : "Server tidak terjangkau",
      });
    } finally {
      setBusy(false);
    }
  }
  if (setupCompleted === false) {
    return (
      <SetupWizardPage
        mode="first_run"
        onCompleted={() => {
          setSetupCompleted(true);
          go("/login");
        }}
      />
    );
  }
  if (path === "/") return <LandingPage onLoginSuccess={login} />;
  if (!publicPage && checking) return <LoadingSkeleton />;
  if (!publicPage && failed && !user)
    return (
      <div className="p-10">
        Sesi tidak dapat diperiksa.{" "}
        <button className="btn" onClick={() => location.reload()}>
          Coba lagi
        </button>
      </div>
    );
  if (!user || path === "/login") return <LoginPage onLoginSuccess={login} />;
  const detail = path.match(/^\/cases\/([^/]+)$/);
  const navigate = (nav: AppNavRoute) => go("/" + nav);
  const open = (id: string) => go("/cases/" + encodeURIComponent(id));
  return (
    <AppShell
      user={user}
      activeNav={detail ? "cases" : (path.slice(1) as AppNavRoute)}
      onNavigate={navigate}
      switchingRole={busy}
      onSwitchRole={switchAccount}
      onLogout={() => switchAccount()}
    >
      {detail ? (
        <CaseDetailPage
          caseId={detail[1]}
          currentUser={user}
          onBack={() => navigate("cases")}
          onSwitchRole={switchAccount}
        />
      ) : path === "/cases" ? (
        <CasesDashboardPage onSelectCase={open} onNavigate={navigate} />
      ) : path === "/report-intake" ? (
        <ReportIntakePage onCaseCreated={open} />
      ) : path === "/export-gate" ? (
        <ExportGatePage currentUser={user} onOpenCase={open} />
      ) : path === "/audit-inbox" ? (
        <AuditAndInboxPage />
      ) : path === "/setup" ? (
        <SetupWizardPage mode="settings" currentUser={user} />
      ) : (
        <h1>404 · Halaman tidak ditemukan</h1>
      )}
    </AppShell>
  );
}
