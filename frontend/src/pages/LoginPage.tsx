import { useState, type FormEvent } from "react";
import { KeyRound, Shield, ShieldCheck, UserCheck, Wrench } from "lucide-react";
import { ApiError, api } from "../lib/api";
import type { User, UserRole } from "../types/sekura";
import { useToast } from "../components/boundary/ToastProvider";
import { ErrorBanner } from "../components/boundary/ErrorBoundary";

interface LoginPageProps {
  onLoginSuccess: (user: User) => void;
}

const demoAccounts: Array<{
  role: UserRole;
  title: string;
  subtitle: string;
  icon: typeof ShieldCheck;
}> = [
  {
    role: "cto",
    title: "Masuk sebagai CTO (Utama)",
    subtitle: "Pengambil keputusan HITL 1 & approval HITL 2 utama.",
    icon: ShieldCheck,
  },
  {
    role: "backup_approver",
    title: "Masuk sebagai CEO / Legal (Backup)",
    subtitle: "Approver cadangan saat CTO terlibat konflik SoD.",
    icon: UserCheck,
  },
  {
    role: "engineer",
    title: "Masuk sebagai Engineer",
    subtitle: "Menjalankan ekspor, break-glass, dan laporan manual.",
    icon: Wrench,
  },
];

export function LoginPage({ onLoginSuccess }: LoginPageProps) {
  const { pushToast } = useToast();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [loading, setLoading] = useState(false);
  const [demoLoadingRole, setDemoLoadingRole] = useState<UserRole | null>(null);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setErrorMessage(null);
    setLoading(true);
    try {
      const res = await api.login(email.trim(), password);
      pushToast({
        tone: "success",
        title: "Berhasil masuk",
        description: `Selamat datang, ${res.user.name}.`,
      });
      onLoginSuccess(res.user);
    } catch (err) {
      const msg =
        err instanceof ApiError
          ? err.message
          : "Gagal menghubungi server autentikasi.";
      setErrorMessage(msg);
    } finally {
      setLoading(false);
    }
  };

  const handleDemoLogin = async (role: UserRole) => {
    setErrorMessage(null);
    setDemoLoadingRole(role);
    try {
      const res = await api.demoLogin(role);
      pushToast({
        tone: "success",
        title: "Masuk akun demo berhasil",
        description: `Aktif sebagai ${res.user.name} (${res.user.role}).`,
      });
      onLoginSuccess(res.user);
    } catch (err) {
      const msg =
        err instanceof ApiError
          ? err.message
          : "Gagal masuk menggunakan akun demo.";
      setErrorMessage(msg);
    } finally {
      setDemoLoadingRole(null);
    }
  };

  return (
    <div className="min-h-screen bg-[var(--sekura-canvas)] flex flex-col justify-center px-4 py-10 overflow-x-hidden">
      <div className="max-w-4xl w-full mx-auto grid grid-cols-1 md:grid-cols-12 gap-6 items-stretch">
        <div className="md:col-span-5 sekura-card p-6 flex flex-col justify-between bg-[var(--sekura-surface)]">
          <div>
            <div className="inline-flex items-center gap-2.5">
              <div className="w-10 h-10 rounded-[var(--sekura-radius-sm)] bg-[var(--sekura-accent)] text-[var(--sekura-ink-inverse)] flex items-center justify-center">
                <Shield className="w-5 h-5" />
              </div>
              <div>
                <h1 className="text-lg font-bold text-[var(--sekura-ink)]">
                  Sekura
                </h1>
                <p className="text-xs text-[var(--sekura-ink-muted)]">
                  Agen Respons Insiden 3x24 Jam UU PDP
                </p>
              </div>
            </div>

            <p className="mt-5 text-sm text-[var(--sekura-ink-secondary)] leading-relaxed">
              Sistem penahanan ekspor data anomali, investigasi dugaan kebocoran tanpa mengirim PII mentah ke LLM, dan persetujuan manusia dua tahap untuk pemberitahuan 3x24 jam (Pasal 46 UU 27/2022).
            </p>

            <div className="mt-6 space-y-3 border-t border-[var(--sekura-border)] pt-5">
              <p className="text-xs font-semibold uppercase tracking-wider text-[var(--sekura-ink-muted)]">
                Pilar Kontrol Sekura
              </p>
              <ul className="space-y-2 text-xs text-[var(--sekura-ink-secondary)]">
                <li>1. Gerbang ekspor deterministik dengan izin sekali pakai.</li>
                <li>2. Masking layer berbasis allowlist sebelum data dibaca agen.</li>
                <li>3. Separation of Duties: pihak terlibat dilarang menyetujui kasusnya.</li>
                <li>4. Approval surat terikat ke SHA-256 hash draf.</li>
              </ul>
            </div>
          </div>

          <p className="mt-6 text-[11px] text-[var(--sekura-ink-muted)]">
            Alat bantu operasional respons insiden. Bukan pengganti nasihat hukum resmi.
          </p>
        </div>

        <div className="md:col-span-7 sekura-card p-6 space-y-6">
          <div>
            <h2 className="text-lg font-bold text-[var(--sekura-ink)]">
              Masuk ke Ruang Kendali Sekura
            </h2>
            <p className="text-xs text-[var(--sekura-ink-muted)] mt-1">
              Gunakan kredensial akun atau pilih salah satu peran demo satu klik di bawah.
            </p>
          </div>

          {errorMessage ? (
            <ErrorBanner title="Autentikasi Gagal" message={errorMessage} />
          ) : null}

          <form onSubmit={(e) => void handleSubmit(e)} className="space-y-4">
            <div>
              <label
                htmlFor="login-email"
                className="block text-xs font-semibold text-[var(--sekura-ink-secondary)] mb-1"
              >
                Email
              </label>
              <input
                id="login-email"
                type="email"
                required
                autoComplete="email"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                placeholder="cto@sekura.local"
                className="w-full rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border-strong)] bg-[var(--sekura-surface)] px-3 py-2 text-sm text-[var(--sekura-ink)] sekura-focus-ring"
              />
            </div>

            <div>
              <label
                htmlFor="login-password"
                className="block text-xs font-semibold text-[var(--sekura-ink-secondary)] mb-1"
              >
                Kata Sandi
              </label>
              <input
                id="login-password"
                type="password"
                required
                autoComplete="current-password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                placeholder="Masukkan kata sandi"
                className="w-full rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border-strong)] bg-[var(--sekura-surface)] px-3 py-2 text-sm text-[var(--sekura-ink)] sekura-focus-ring"
              />
            </div>

            <button
              type="submit"
              disabled={loading || demoLoadingRole !== null}
              className="w-full inline-flex items-center justify-center gap-2 px-4 py-2.5 text-sm font-semibold rounded-[var(--sekura-radius-sm)] bg-[var(--sekura-accent)] text-[var(--sekura-ink-inverse)] hover:bg-[var(--sekura-accent-hover)] disabled:opacity-60 transition-colors cursor-pointer"
            >
              <KeyRound className="w-4 h-4" />
              {loading ? "Memverifikasi..." : "Masuk"}
            </button>
          </form>

          <div className="border-t border-[var(--sekura-border)] pt-5 space-y-3">
            <p className="text-xs font-semibold uppercase tracking-wider text-[var(--sekura-ink-muted)]">
              Akses Cepat Demo (1-Klik)
            </p>
            <div className="grid grid-cols-1 gap-2.5">
              {demoAccounts.map((acc) => {
                const Icon = acc.icon;
                const isBusy = demoLoadingRole === acc.role;
                return (
                  <button
                    key={acc.role}
                    type="button"
                    disabled={loading || demoLoadingRole !== null}
                    onClick={() => {
                      void handleDemoLogin(acc.role);
                    }}
                    className="w-full text-left p-3 rounded-[var(--sekura-radius-sm)] border border-[var(--sekura-border-strong)] bg-[var(--sekura-surface)] hover:bg-[var(--sekura-accent-soft)] hover:border-[var(--sekura-accent-border)] transition-colors flex items-start gap-3 cursor-pointer disabled:opacity-60"
                  >
                    <div className="w-8 h-8 rounded-[var(--sekura-radius-sm)] bg-[var(--sekura-surface-muted)] border border-[var(--sekura-border)] text-[var(--sekura-accent)] flex items-center justify-center shrink-0">
                      <Icon className="w-4 h-4" />
                    </div>
                    <div className="min-w-0 flex-1">
                      <p className="text-sm font-semibold text-[var(--sekura-ink)]">
                        {isBusy ? "Sedang masuk..." : acc.title}
                      </p>
                      <p className="text-xs text-[var(--sekura-ink-muted)] mt-0.5">
                        {acc.subtitle}
                      </p>
                    </div>
                  </button>
                );
              })}
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
