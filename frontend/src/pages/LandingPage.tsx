import { useEffect, useState } from "react";
import {
  Activity,
  ArrowRight,
  ArrowUpRight,
  Check,
  Clock3,
  Database,
  FileWarning,
  Github,
  Layers3,
  LoaderCircle,
  LockKeyhole,
  Menu,
  Scale,
  ShieldCheck,
  UserRoundCheck,
  Workflow,
  X,
  Pause,
  Play,
} from "lucide-react";
import { Logo } from "../components/layout/UI";
import { roles, useLogin, type LoginProps } from "./LoginPage";
const tools = [
  "check_authorization",
  "get_access_history",
  "match_leaked_data",
  "count_affected_subjects",
  "save_draft_notice",
];
function Preview() {
  const [now, setNow] = useState(6);
  const [paused, pause] = useState(
    () => matchMedia("(prefers-reduced-motion: reduce)").matches,
  );
  useEffect(() => {
    if (paused) return;
    let start = Date.now();
    const timer = setInterval(() => {
      const seconds = Math.floor((Date.now() - start) / 1000);
      start += seconds * 1000;
      setNow((prev) => prev + seconds);
    }, 1000);
    return () => clearInterval(timer);
  }, [paused]);
  const duration = Math.max(0, 259199 - now);
  const step = Math.floor(now / 3) % 5;
  return (
    <aside className="preview" aria-label="Simulasi Agent Trace">
      <div className="previewBar">
        <Activity size={19} />
        <b>
          Agent Trace <span>— Zero-PII</span>
        </b>
        <small>Simulasi</small>
        <button
          aria-label={paused ? "Putar simulasi" : "Jeda simulasi"}
          onClick={() => pause(!paused)}
        >
          {paused ? <Play size={15} /> : <Pause size={15} />}
        </button>
      </div>
      <div className="clock" data-paused={paused}>
        <span>
          <Clock3 size={15} />
          Tenggat 72 jam
        </span>
        <strong>
          {[duration / 3600, (duration / 60) % 60, duration % 60]
            .map((n) => String(Math.floor(n)).padStart(2, "0"))
            .join(":")}
        </strong>
        <span>
          <i />
          {step === 4 ? "Menunggu HITL" : "Investigasi berjalan"}
        </span>
      </div>
      <ol>
        {tools.slice(0, 4).map((tool, i) => (
          <li
            key={tool}
            className={step === i ? "current" : step < i ? "pending" : ""}
          >
            {step > i ? (
              <Check />
            ) : step === i ? (
              <LoaderCircle className={paused ? "" : "animate-spin"} />
            ) : (
              <span />
            )}
            <code>{tool}</code>
            <time>{step >= i ? "14:32:0" + i * 2 : "—"}</time>
          </li>
        ))}
      </ol>
      <footer>
        <ShieldCheck size={18} />0 PII Mentah ke LLM
      </footer>
    </aside>
  );
}
export function LandingPage(props: LoginProps) {
  const { run, busy, error } = useLogin(props);
  const [open, toggle] = useState(false);
  const [scrolled, setScrolled] = useState(false);
  useEffect(() => {
    const check = () => setScrolled(window.scrollY > 20);
    const esc = (e: KeyboardEvent) => {
      if (e.key === "Escape") toggle(false);
    };
    check();
    window.addEventListener("scroll", check);
    window.addEventListener("keydown", esc);
    const observer = new IntersectionObserver((entries) =>
      entries.forEach((e) => {
        if (e.isIntersecting) e.target.classList.add("seen");
      }),
    );
    document.querySelectorAll(".layer").forEach((x) => observer.observe(x));
    return () => {
      observer.disconnect();
      window.removeEventListener("scroll", check);
      window.removeEventListener("keydown", esc);
    };
  }, []);
  return (
    <div className="landing">
      <header className={scrolled || open ? "scrolled" : ""}>
        <div className="wrap">
          <Logo />
          <nav className={open ? "open" : ""} onClick={() => toggle(false)}>
            <a href="#arsitektur">Arsitektur</a>
            <a href="#batas">Batas Keamanan</a>
            <a href="#alur">Alur 72 Jam</a>
          </nav>
          <a href="/login">Masuk</a>
          <a className="btn ink" href="#demo">
            Coba Demo <ArrowUpRight />
          </a>
          <button
            className="mobile"
            aria-label="Menu"
            aria-expanded={open}
            onClick={() => toggle(!open)}
          >
            {open ? <X /> : <Menu />}
          </button>
        </div>
      </header>
      <main>
        <section className="hero">
          <div className="wrap">
            <div className="pitch">
              <div className="law">
                <Scale size={16} />
                UU 27/2022 Pasal 46 <span /> PP 33/2026 Pasal 114
              </div>
              <h1>
                Kendalikan respons insiden data dalam batas <em>3×24 jam.</em>
              </h1>
              <p>
                Untuk CTO startup SaaS tanpa DPO khusus. LLM untuk yang ambigu,
                kode untuk yang harus benar, manusia untuk yang
                dipertanggungjawabkan.
              </p>
              <div className="actions">
                <button
                  disabled={!!busy}
                  onClick={() => run("cto")}
                  className="btn primary"
                >
                  {busy === "cto" ? "Masuk sebagai CTO…" : "Coba Demo 1-Klik"}
                  <ArrowRight />
                </button>
                <a className="btn" href="#arsitektur">
                  <Layers3 />
                  Lihat Arsitektur
                </a>
              </div>
              {error && (
                <p role="alert" className="error">
                  {error}
                </p>
              )}
            </div>
            <Preview />
          </div>
        </section>
        <section className="wrap risks" id="alur">
          <div>
            <div className="eyebrow">
              <Clock3 />
              Alur 72 Jam
            </div>
            <h2>Waktu terbatas, keputusan harus tepat.</h2>
            <div className="stat">
              <strong>241</strong>
              <span>
                dugaan insiden kebocoran data
                <br />
                <a href="https://csirt.bangkalankab.go.id/posts/lanskap-keamanan-siber-indonesia-tahun-2024">
                  BSSN, 2024 <ArrowUpRight size={14} />
                </a>
              </span>
            </div>
            <p>
              Di Sekura, keputusan insiden mengunci <code>known_at</code> dan
              memulai hitung mundur 3×24 jam. Tinjau tiga unsur pemberitahuan
              Pasal 46 sebelum mengirim.
            </p>
            <ol>
              <li>Data pribadi yang terungkap</li>
              <li>Waktu dan cara data terungkap</li>
              <li>Upaya penanganan dan pemulihan</li>
            </ol>
          </div>
          <div>
            <div className="eyebrow">
              <FileWarning />
              Risiko AI umum
            </div>
            <h2>Apa risikonya jika file bocor ditempel ke AI?</h2>
            {(
              [
                [
                  Database,
                  "Paparan kedua",
                  "Data pribadi mentah ikut terkirim ke penyedia model.",
                ],
                [
                  UserRoundCheck,
                  "Jumlah subjek keliru",
                  "Model bisa menebak jumlah korban tanpa mencocokkan baris data.",
                ],
                [
                  Workflow,
                  "Prompt injection",
                  "Instruksi di dalam dokumen bisa mengubah arah analisis model.",
                ],
              ] as const
            ).map(([Icon, title, body]) => (
              <article key={title}>
                <Icon />
                <div>
                  <b>{title}</b>
                  <p>{body}</p>
                </div>
              </article>
            ))}
          </div>
        </section>
        <section className="architecture" id="arsitektur">
          <div className="wrap">
            <div className="eyebrow">
              <Layers3 />
              Arsitektur Sekura
            </div>
            <h2>Tiga lapisan kepercayaan</h2>
            <div className="layer">
              <span>01</span>
              <h3>Kode deterministik</h3>
              <div>
                Gerbang ekspor sekali pakai <br />
                Break-Glass darurat teraudit
                <br />
                Deduplikasi laporan
              </div>
            </div>
            <div className="layer" id="batas">
              <span>02</span>
              <div>
                <h3>Agen 5 tool</h3>
                <p>
                  Zero-PII Masking menyaring hasil tool sebelum agen menerima
                  data.
                </p>
                {tools.map((t) => (
                  <code key={t}>{t}</code>
                ))}
              </div>
              <aside>
                <LockKeyhole />
                <h4>Kemampuan yang Sengaja Dilarang bagi Agen</h4>
                {[
                  "Mengirim surat",
                  "Melepas data",
                  "Menjalankan SQL bebas",
                ].map((x) => (
                  <p key={x}>
                    <X size={15} />
                    {x}
                  </p>
                ))}
              </aside>
            </div>
            <div className="layer">
              <span>03</span>
              <div>
                <h3>Akuntabilitas manusia</h3>
                <p>
                  Separation of Duties mencegah pihak terlibat mengambil
                  keputusan. Minta tinjauan Approver Cadangan.
                </p>
              </div>
              <div>
                <b>HITL 1</b> · Keputusan insiden dan penguncian{" "}
                <code>known_at</code>
                <br />
                <b>HITL 2</b> · Persetujuan terikat <code>content_hash</code>{" "}
                SHA-256
                <br />
                Audit log append-only berantai SHA-256
              </div>
            </div>
          </div>
        </section>
        <section id="demo" className="wrap">
          <div className="eyebrow">
            <UserRoundCheck />
            Demo juri
          </div>
          <h2>Pilih peran Anda</h2>
          <p>
            Untuk menguji Separation of Duties, buat laporan sebagai CTO,
            jalankan investigasi, lalu coba putuskan kasus sendiri. Server akan
            menolak dengan HTTP 403.
          </p>
          <div className="roles">
            {roles.map(([role, label, Icon, scenario]) => (
              <button key={role} disabled={!!busy} onClick={() => run(role)}>
                <Icon />
                <h3>
                  {busy === role ? "Menghubungkan…" : label}
                  <ArrowRight />
                </h3>
                <p>{scenario}</p>
              </button>
            ))}
          </div>
          {error && (
            <p className="error" role="alert">
              {error}
            </p>
          )}
        </section>
      </main>
      <footer className="wrap">
        <Logo />
        <p>Sekura adalah alat bantu respons insiden, bukan nasihat hukum.</p>
        <span>Tech League 2026 · GDGoC IPB</span>
        <a href="https://github.com/Great-YUDZZ/Sekura">
          <Github size={17} />
          GitHub
        </a>
      </footer>
    </div>
  );
}
