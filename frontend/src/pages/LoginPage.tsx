import { useEffect, useState } from "react";
import {
  ArrowRight,
  Eye,
  EyeOff,
  Fingerprint,
  KeyRound,
  UsersRound,
  Terminal,
  Scale,
  MonitorCog,
} from "lucide-react";
import { api, ApiError } from "../lib/api";
import type { UserRole, User } from "../types/sekura";
import { Logo } from "../components/layout/UI";

export type LoginProps = { onLoginSuccess: (user: User) => void };
export const roles = [
  [
    "cto",
    "CTO",
    MonitorCog,
    "Selidiki laporan engineer dan putuskan status insiden di HITL 1.",
  ],
  [
    "backup_approver",
    "CEO / Legal",
    Scale,
    "Sebagai approver cadangan, tinjau hash dan setujui draf di HITL 2.",
  ],
  [
    "engineer",
    "Backend Engineer",
    Terminal,
    "Uji gerbang ekspor dan Break-Glass, lalu periksa jejaknya di audit log.",
  ],
] as const;
export function useLogin({ onLoginSuccess }: LoginProps) {
  const [busy, setBusy] = useState("");
  const [error, setError] = useState("");
  async function run(role: UserRole | "form", data?: FormData) {
    if (busy) return;
    setBusy(role);
    setError("");
    try {
      const { user } = await (role === "form"
        ? api.login(
            String(data?.get("email")).trim(),
            String(data?.get("password")),
          )
        : api.demoLogin(role));
      onLoginSuccess(user);
    } catch (e) {
      setError(
        e instanceof ApiError
          ? e.message
          : "Server tidak terjangkau. Coba masuk lagi.",
      );
    } finally {
      setBusy("");
    }
  }
  return { run, busy, error };
}
export function LoginPage(props: LoginProps) {
  const { run, busy, error } = useLogin(props);
  const [visible, show] = useState(false);
  const [demoEnabled, setDemoEnabled] = useState(true);

  useEffect(() => {
    let active = true;
    api
      .getSetupStatus()
      .then((res) => {
        if (active && typeof res.demo_login_enabled === "boolean") {
          setDemoEnabled(res.demo_login_enabled);
        }
      })
      .catch(() => {
        // Fallback aman: tetap tampilkan form login normal.
      });
    return () => {
      active = false;
    };
  }, []);
  return (
    <main className="login">
      <section>
        <Logo />
        <div>
          <h1>Masuk ke Sekura</h1>
          <p>Lanjutkan ke ruang kerja respons insiden.</p>
          <form
            className="space-y-5 my-7"
            onSubmit={(e) => {
              e.preventDefault();
              void run("form", new FormData(e.currentTarget));
            }}
          >
            <label className="field">
              Email
              <input
                required
                type="email"
                name="email"
                placeholder="nama@perusahaan.id"
                autoComplete="email"
              />
            </label>
            <label className="field relative">
              Kata sandi
              <input
                className="pr-12"
                required
                name="password"
                type={visible ? "text" : "password"}
                autoComplete="current-password"
                placeholder="Masukkan kata sandi"
              />
              <button
                type="button"
                className="absolute right-3 bottom-3"
                aria-label={
                  visible ? "Sembunyikan kata sandi" : "Tampilkan kata sandi"
                }
                onClick={() => show(!visible)}
              >
                {visible ? <EyeOff size={18} /> : <Eye size={18} />}
              </button>
            </label>
            {error && (
              <p className="error" role="alert">
                {error}
              </p>
            )}
            <button disabled={!!busy} className="btn primary w-full">
              {busy === "form" ? "Memeriksa…" : "Masuk"} <ArrowRight />
            </button>
          </form>
          {demoEnabled && (
            <>
              <div className="eyebrow mb-3">Demo juri · Pilih peran</div>
              {roles.map(([role, label, Icon]) => (
                <button
                  key={role}
                  className="btn mb-2 w-full"
                  disabled={!!busy}
                  onClick={() => run(role)}
                >
                  <Icon />
                  {busy === role ? "Menghubungkan…" : label}
                  <ArrowRight className="ml-auto" />
                </button>
              ))}
            </>
          )}
        </div>
      </section>
      <aside>
        <div className="eyebrow">Keamanan sesi</div>
        <h2>Kontrol akses Sekura</h2>
        <p>
          <Fingerprint />
          Kata sandi di-hash dengan bcrypt
        </p>
        <p>
          <KeyRound />
          JWT dalam cookie HttpOnly
        </p>
        <p>
          <UsersRound />
          Server menegakkan Separation of Duties
        </p>
      </aside>
    </main>
  );
}
