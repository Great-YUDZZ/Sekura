import { useEffect, useState } from "react";
import {
  AlertTriangle,
  Building2,
  CheckCircle2,
  Cpu,
  Database,
  KeyRound,
  RefreshCw,
  ShieldCheck,
  Users,
} from "lucide-react";
import { ApiError, api } from "../lib/api";
import type {
  SetupAIProvider,
  SetupDBMode,
  SetupStatus,
  TestDBResult,
  TestLLMResult,
  User,
  UserRole,
} from "../types/sekura";
import { useToast } from "../components/boundary/ToastProvider";
import { LoadingSkeleton } from "../components/boundary/LoadingSkeleton";
import { Logo } from "../components/layout/UI";

interface SetupWizardPageProps {
  mode: "first_run" | "settings";
  currentUser?: User | null;
  onCompleted?: () => void;
}

export function SetupWizardPage({
  mode,
  currentUser,
  onCompleted,
}: SetupWizardPageProps) {
  const { pushToast } = useToast();
  const [loading, setLoading] = useState(true);
  const [status, setStatus] = useState<SetupStatus | null>(null);
  const [step, setStep] = useState<number>(1);
  const [saving, setSaving] = useState(false);
  const [testingDB, setTestingDB] = useState(false);
  const [testingLLM, setTestingLLM] = useState(false);
  const [dbTestResult, setDbTestResult] = useState<TestDBResult | null>(null);
  const [llmTestResult, setLlmTestResult] = useState<TestLLMResult | null>(null);
  const [errorMsg, setErrorMsg] = useState("");

  // Step 1: Profil Organisasi
  const [orgName, setOrgName] = useState("Sekura Demo Startup");
  const [regulatorName, setRegulatorName] = useState(
    "Komdigi - Pengawas Pelindungan Data Pribadi",
  );
  const [regulatorEmail, setRegulatorEmail] = useState(
    "pdp-pengawasan@komdigi.go.id",
  );
  const [monitoredTablesText, setMonitoredTablesText] = useState(
    "customers, transactions",
  );

  // Step 2: Database Target Read-Only
  const [dbMode, setDbMode] = useState<SetupDBMode>("builtin_sim");
  const [targetDBURL, setTargetDBURL] = useState("");

  // Step 3: AI Provider & API Key
  const [aiProvider, setAiProvider] = useState<SetupAIProvider>("gemini");
  const [aiBaseURL, setAiBaseURL] = useState("http://localhost:11434/v1");
  const [aiModel, setAiModel] = useState("gemini-2.5-flash");
  const [aiAPIKey, setAiAPIKey] = useState("");

  // Step 4: Akun Admin Pertama (khusus first_run)
  const [setupToken, setSetupToken] = useState("");
  const [ctoName, setCtoName] = useState("");
  const [ctoEmail, setCtoEmail] = useState("");
  const [ctoPassword, setCtoPassword] = useState("");
  const [backupName, setBackupName] = useState("");
  const [backupEmail, setBackupEmail] = useState("");
  const [backupPassword, setBackupPassword] = useState("");

  // Step 4 (settings): Manajemen Anggota Tim
  const [teamUsers, setTeamUsers] = useState<User[]>([]);
  const [teamLoading, setTeamLoading] = useState(false);
  const [creatingUser, setCreatingUser] = useState(false);
  const [newUserName, setNewUserName] = useState("");
  const [newUserEmail, setNewUserEmail] = useState("");
  const [newUserRole, setNewUserRole] = useState<UserRole>("engineer");
  const [newUserPassword, setNewUserPassword] = useState("");

  useEffect(() => {
    let active = true;
    api
      .getSetupStatus()
      .then((res) => {
        if (!active) return;
        setStatus(res);
        setOrgName(res.org_name || "Sekura Demo Startup");
        setRegulatorName(
          res.regulator_name || "Komdigi - Pengawas Pelindungan Data Pribadi",
        );
        setRegulatorEmail(res.regulator_email || "pdp-pengawasan@komdigi.go.id");
        setMonitoredTablesText((res.monitored_tables || []).join(", "));
        setDbMode(res.db_mode || "builtin_sim");
        setAiProvider(res.ai_provider || "mock");
        if (res.ai_base_url) setAiBaseURL(res.ai_base_url);
        setAiModel(res.ai_model || "gemini-2.5-flash");
      })
      .catch((e) => {
        if (active) {
          setErrorMsg(
            e instanceof ApiError
              ? e.message
              : "Gagal memuat konfigurasi integrasi.",
          );
        }
      })
      .finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, []);

  const canMutate =
    mode === "first_run" ||
    currentUser?.role === "cto" ||
    currentUser?.role === "backup_approver";

  useEffect(() => {
    if (mode !== "settings" || !canMutate) return;
    let active = true;
    setTeamLoading(true);
    api
      .listUsers()
      .then((res) => {
        if (active) setTeamUsers(res.users || []);
      })
      .catch(() => {
        // Biarkan kosong jika gagal memuat daftar tim.
      })
      .finally(() => {
        if (active) setTeamLoading(false);
      });
    return () => {
      active = false;
    };
  }, [mode, canMutate]);

  async function handleCreateUser() {
    setCreatingUser(true);
    setErrorMsg("");
    try {
      const res = await api.createUser({
        name: newUserName.trim(),
        email: newUserEmail.trim(),
        role: newUserRole,
        password: newUserPassword,
      });
      setTeamUsers((prev) => [...prev, res.user]);
      setNewUserName("");
      setNewUserEmail("");
      setNewUserRole("engineer");
      setNewUserPassword("");
      pushToast({
        tone: "success",
        title: "Anggota Tim Ditambahkan",
        description: `Akun ${res.user.email} (${res.user.role}) siap digunakan dan tercatat di audit log.`,
      });
    } catch (e) {
      setErrorMsg(
        e instanceof ApiError ? e.message : "Gagal menambahkan anggota tim.",
      );
    } finally {
      setCreatingUser(false);
    }
  }

  const activeSetupToken = mode === "first_run" ? setupToken.trim() : undefined;

  async function handleTestDB() {
    setTestingDB(true);
    setDbTestResult(null);
    setErrorMsg("");
    try {
      const res = await api.testSetupDB(
        {
          db_mode: dbMode,
          target_db_url: targetDBURL.trim(),
        },
        activeSetupToken,
      );
      setDbTestResult(res);
      pushToast({
        tone: res.connected && res.is_read_only ? "success" : "warning",
        title: res.connected ? "Hasil Uji Database" : "Koneksi Database Gagal",
        description: res.message,
      });
    } catch (e) {
      setErrorMsg(e instanceof ApiError ? e.message : "Gagal menguji database.");
    } finally {
      setTestingDB(false);
    }
  }

  async function handleTestLLM() {
    setTestingLLM(true);
    setLlmTestResult(null);
    setErrorMsg("");
    try {
      const res = await api.testSetupLLM(
        {
          ai_provider: aiProvider,
          ai_base_url: aiBaseURL.trim(),
          ai_model: aiModel.trim(),
          ai_api_key: aiAPIKey.trim(),
        },
        activeSetupToken,
      );
      setLlmTestResult(res);
      pushToast({
        tone: res.connected ? "success" : "error",
        title: res.connected ? "Koneksi AI Berhasil" : "Koneksi AI Gagal",
        description: res.message,
      });
    } catch (e) {
      setErrorMsg(e instanceof ApiError ? e.message : "Gagal menguji layanan AI.");
    } finally {
      setTestingLLM(false);
    }
  }

  async function handleDemoPreset() {
    setSaving(true);
    setErrorMsg("");
    try {
      const res = await api.completeSetup(
        { use_demo_preset: true },
        activeSetupToken,
      );
      setStatus(res);
      pushToast({
        tone: "success",
        title: "Lingkungan Demo Aktif",
        description: "Sekura siap digunakan dengan 3 akun demo dan data simulasi.",
      });
      onCompleted?.();
    } catch (e) {
      setErrorMsg(
        e instanceof ApiError ? e.message : "Gagal mengaktifkan mode demo.",
      );
    } finally {
      setSaving(false);
    }
  }

  async function handleSave() {
    setSaving(true);
    setErrorMsg("");
    const tables = monitoredTablesText
      .split(",")
      .map((s) => s.trim())
      .filter(Boolean);

    try {
      const payload = {
        org_name: orgName.trim(),
        regulator_name: regulatorName.trim(),
        regulator_email: regulatorEmail.trim(),
        monitored_tables: tables.length > 0 ? tables : ["customers"],
        db_mode: dbMode,
        target_db_url: targetDBURL.trim(),
        ai_provider: aiProvider,
        ai_base_url: aiBaseURL.trim(),
        ai_model: aiModel.trim(),
        ai_api_key: aiAPIKey.trim(),
      };

      let res: SetupStatus;
      if (mode === "first_run") {
        const hasAdminInput =
          ctoEmail.trim() !== "" || backupEmail.trim() !== "";
        res = await api.completeSetup(
          {
            ...payload,
            ...(hasAdminInput
              ? {
                  cto_account: {
                    name: ctoName.trim() || "CTO Organisasi",
                    email: ctoEmail.trim(),
                    password: ctoPassword,
                  },
                  backup_account: {
                    name: backupName.trim() || "Approver Cadangan",
                    email: backupEmail.trim(),
                    password: backupPassword,
                  },
                }
              : {}),
          },
          activeSetupToken,
        );
      } else {
        res = await api.updateSetupSettings(payload);
      }

      setStatus(res);
      setAiAPIKey("");
      setTargetDBURL("");
      pushToast({
        tone: "success",
        title: "Konfigurasi Diterapkan (Hot-Reload)",
        description: `Provider aktif sekarang: ${res.active_llm_provider}. Rahasia tersimpan terenkripsi AES-256-GCM.`,
      });
      onCompleted?.();
    } catch (e) {
      setErrorMsg(
        e instanceof ApiError
          ? e.message
          : "Gagal menyimpan konfigurasi integrasi.",
      );
    } finally {
      setSaving(false);
    }
  }

  if (loading) {
    return (
      <div className="p-6 max-w-4xl mx-auto">
        <LoadingSkeleton variant="cards" rows={2} />
      </div>
    );
  }

  const totalSteps = 4;
  const stepsMeta = [
    { id: 1, title: "Organisasi", icon: Building2 },
    { id: 2, title: "Database Target (RO)", icon: Database },
    { id: 3, title: "AI Provider & Key", icon: Cpu },
    mode === "first_run"
      ? { id: 4, title: "Akun CTO & Cadangan", icon: Users }
      : { id: 4, title: "Manajemen Tim", icon: Users },
  ];

  const content = (
    <div className="space-y-6">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div>
          {mode === "first_run" && (
            <div className="mb-3">
              <Logo />
            </div>
          )}
          <h1 className="text-2xl font-semibold tracking-tight">
            {mode === "first_run"
              ? "Setup Awal Instance Sekura"
              : "Setup & Integrasi Organisasi"}
          </h1>
          <p className="mt-1 text-sm opacity-75 max-w-2xl">
            Hubungkan database target secara read-only dan atur API key AI perusahaan Anda sendiri. Seluruh rahasia dienkripsi AES-256-GCM dan aktif langsung tanpa restart server.
          </p>
        </div>

        {mode === "first_run" && (
          <button
            type="button"
            disabled={saving}
            onClick={() => void handleDemoPreset()}
            className="btn"
          >
            Muat Konfigurasi Demo
          </button>
        )}
      </div>

      {/* Live Active Runtime Strip */}
      {status && (
        <div className="sekura-card p-4 flex flex-wrap items-center justify-between gap-3 text-xs">
          <div className="flex flex-wrap items-center gap-4">
            <span className="inline-flex items-center gap-1.5 font-medium">
              <ShieldCheck size={15} />
              Organisasi: <b>{status.org_name}</b>
            </span>
            <span className="inline-flex items-center gap-1.5">
              <Database size={14} />
              DB Target: <code>{status.db_mode}</code>
            </span>
            <span className="inline-flex items-center gap-1.5">
              <Cpu size={14} />
              AI Aktif: <code>{status.active_llm_provider}</code>
            </span>
          </div>
          {status.has_api_key && (
            <span className="inline-flex items-center gap-1.5 font-mono opacity-80">
              <KeyRound size={13} />
              Key tersimpan ({status.api_key_masked})
            </span>
          )}
        </div>
      )}

      {!canMutate && (
        <div className="sekura-card p-4 flex items-center gap-3 text-sm">
          <AlertTriangle size={18} />
          <span>
            Hanya peran CTO atau Approver Cadangan (CEO / Legal) yang dapat mengubah koneksi database dan API key AI.
          </span>
        </div>
      )}

      {mode === "first_run" && status?.setup_token_required && (
        <div className="sekura-card p-4 space-y-2">
          <div className="flex items-center gap-2 text-sm font-medium">
            <KeyRound size={16} />
            Token Setup Awal Wajib Diisi (Anti First-Run Hijacking)
          </div>
          <p className="text-xs opacity-75">
            Server ini mengaktifkan proteksi <code>SEKURA_SETUP_TOKEN</code>. Masukkan token dari file <code>.env</code> server untuk menguji koneksi dan menyelesaikan setup awal.
          </p>
          <input
            type="password"
            value={setupToken}
            onChange={(e) => setSetupToken(e.target.value)}
            placeholder="Masukkan SEKURA_SETUP_TOKEN dari server"
            className="w-full"
          />
        </div>
      )}

      {/* Stepper Navigation */}
      <div className="grid grid-cols-2 sm:grid-cols-4 gap-2">
        {stepsMeta.map((item) => {
          const Icon = item.icon;
          const active = step === item.id;
          return (
            <button
              key={item.id}
              type="button"
              onClick={() => setStep(item.id)}
              className={`sekura-card p-3 text-left flex items-center gap-2.5 cursor-pointer transition-opacity ${
                active ? "ring-2 ring-current opacity-100" : "opacity-70 hover:opacity-100"
              }`}
            >
              <Icon size={16} />
              <div className="min-w-0">
                <div className="text-[11px] font-mono opacity-70">
                  LANGKAH 0{item.id}
                </div>
                <div className="text-xs font-semibold truncate">{item.title}</div>
              </div>
            </button>
          );
        })}
      </div>

      {errorMsg && (
        <div className="error p-3 rounded-lg border text-sm" role="alert">
          {errorMsg}
        </div>
      )}

      {/* Step Panels */}
      <div className="sekura-card p-6 space-y-5">
        {step === 1 && (
          <div className="space-y-4">
            <h2 className="text-base font-semibold">
              1. Identitas Organisasi & Tujuan Pemberitahuan UU PDP
            </h2>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
              <label className="field">
                Nama Perusahaan / Startup
                <input
                  value={orgName}
                  disabled={!canMutate}
                  onChange={(e) => setOrgName(e.target.value)}
                  placeholder="PT Nusantara Data Teknologi"
                />
              </label>
              <label className="field">
                Tabel Target Diawasi (pisah koma)
                <input
                  value={monitoredTablesText}
                  disabled={!canMutate}
                  onChange={(e) => setMonitoredTablesText(e.target.value)}
                  placeholder="customers, transactions, employees"
                />
              </label>
              <label className="field">
                Nama Lembaga Pengawas Tujuan
                <input
                  value={regulatorName}
                  disabled={!canMutate}
                  onChange={(e) => setRegulatorName(e.target.value)}
                  placeholder="Komdigi - Pengawas Pelindungan Data Pribadi"
                />
              </label>
              <label className="field">
                Email / Kanal Regulator Default
                <input
                  type="email"
                  value={regulatorEmail}
                  disabled={!canMutate}
                  onChange={(e) => setRegulatorEmail(e.target.value)}
                  placeholder="pdp-pengawasan@komdigi.go.id"
                />
              </label>
            </div>
          </div>
        )}

        {step === 2 && (
          <div className="space-y-4">
            <h2 className="text-base font-semibold">
              2. Koneksi Database Target (Wajib Read-Only)
            </h2>
            <p className="text-xs opacity-75">
              Sekura hanya membaca data target melalui tool deterministik (match_leaked_data & count_affected_subjects). Gunakan role PostgreSQL khusus SELECT saja.
            </p>

            <div className="flex flex-wrap gap-3">
              <button
                type="button"
                disabled={!canMutate}
                onClick={() => setDbMode("builtin_sim")}
                className={`btn ${dbMode === "builtin_sim" ? "primary" : ""}`}
              >
                Database Simulasi Bawaan
              </button>
              <button
                type="button"
                disabled={!canMutate}
                onClick={() => setDbMode("external_postgres")}
                className={`btn ${dbMode === "external_postgres" ? "primary" : ""}`}
              >
                Hubungkan PostgreSQL Eksternal (Read-Only)
              </button>
            </div>

            {dbMode === "external_postgres" && (
              <label className="field">
                Connection String PostgreSQL Read-Only
                <input
                  type="password"
                  disabled={!canMutate}
                  value={targetDBURL}
                  onChange={(e) => setTargetDBURL(e.target.value)}
                  placeholder={
                    status?.has_target_db_url
                      ? "Tersimpan terenkripsi (biarkan kosong jika tidak diganti)"
                      : "postgres://readonly_user:password@db.perusahaan.id:5432/prod?sslmode=require"
                  }
                />
              </label>
            )}

            <div className="flex items-center gap-3">
              <button
                type="button"
                disabled={testingDB || !canMutate}
                onClick={() => void handleTestDB()}
                className="btn"
              >
                <RefreshCw size={15} />
                {testingDB
                  ? "Menguji Koneksi & Role..."
                  : "Uji Koneksi & Cek Read-Only"}
              </button>
            </div>

            {dbTestResult && (
              <div className="p-3.5 rounded-lg border text-xs space-y-1">
                <div className="font-semibold flex items-center gap-1.5">
                  {dbTestResult.connected && dbTestResult.is_read_only ? (
                    <CheckCircle2 size={15} />
                  ) : (
                    <AlertTriangle size={15} />
                  )}
                  {dbTestResult.message}
                </div>
                {dbTestResult.read_only_checked && (
                  <div className="font-mono opacity-80">
                    read_only: {String(dbTestResult.is_read_only)} | write_grants:{" "}
                    {dbTestResult.write_grant_count}
                  </div>
                )}
              </div>
            )}
          </div>
        )}

        {step === 3 && (
          <div className="space-y-4">
            <h2 className="text-base font-semibold">
              3. Konfigurasi AI Provider & API Key
            </h2>
            <p className="text-xs opacity-75">
              Seluruh data yang dikirim ke AI telah melewati Allowlist Masking Layer (0 PII mentah). API key dienkripsi AES-256-GCM dan tidak pernah dikirim ulang ke browser.
            </p>

            <div className="flex flex-wrap gap-2">
              <button
                type="button"
                disabled={!canMutate}
                onClick={() => {
                  setAiProvider("gemini");
                  if (!aiModel || aiModel === "llama3.1") {
                    setAiModel("gemini-2.5-flash");
                  }
                }}
                className={`btn ${aiProvider === "gemini" ? "primary" : ""}`}
              >
                Google Gemini API
              </button>
              <button
                type="button"
                disabled={!canMutate}
                onClick={() => {
                  setAiProvider("openai_compat");
                  if (aiModel.startsWith("gemini")) {
                    setAiModel("qwen2.5:7b");
                  }
                }}
                className={`btn ${aiProvider === "openai_compat" ? "primary" : ""}`}
              >
                Self-Hosted / OpenAI-Compatible (Ollama / vLLM)
              </button>
              <button
                type="button"
                disabled={!canMutate}
                onClick={() => setAiProvider("mock")}
                className={`btn ${aiProvider === "mock" ? "primary" : ""}`}
              >
                Mock Deterministik (Tanpa API Key)
              </button>
            </div>

            {aiProvider !== "mock" && (
              <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                {aiProvider === "openai_compat" && (
                  <label className="field md:col-span-2">
                    Base URL Endpoint (OpenAI-Compatible)
                    <input
                      disabled={!canMutate}
                      value={aiBaseURL}
                      onChange={(e) => setAiBaseURL(e.target.value)}
                      placeholder="http://localhost:11434/v1"
                    />
                  </label>
                )}
                <label className="field">
                  Nama Model
                  <input
                    disabled={!canMutate}
                    value={aiModel}
                    onChange={(e) => setAiModel(e.target.value)}
                    placeholder={
                      aiProvider === "gemini" ? "gemini-2.5-flash" : "qwen2.5:7b"
                    }
                  />
                </label>
                <label className="field">
                  API Key {aiProvider === "openai_compat" ? "(opsional untuk Ollama lokal)" : ""}
                  <input
                    type="password"
                    disabled={!canMutate}
                    value={aiAPIKey}
                    onChange={(e) => setAiAPIKey(e.target.value)}
                    placeholder={
                      status?.has_api_key
                        ? `Tersimpan (${status.api_key_masked}) - isi untuk mengganti`
                        : "Masukkan API key rahasia..."
                    }
                  />
                </label>
              </div>
            )}

            <div className="flex items-center gap-3">
              <button
                type="button"
                disabled={testingLLM || !canMutate}
                onClick={() => void handleTestLLM()}
                className="btn"
              >
                <RefreshCw size={15} />
                {testingLLM ? "Menguji Koneksi AI..." : "Uji Koneksi AI"}
              </button>
            </div>

            {llmTestResult && (
              <div className="p-3.5 rounded-lg border text-xs space-y-1">
                <div className="font-semibold flex items-center gap-1.5">
                  {llmTestResult.connected ? (
                    <CheckCircle2 size={15} />
                  ) : (
                    <AlertTriangle size={15} />
                  )}
                  {llmTestResult.message}
                </div>
                {llmTestResult.reply_preview && (
                  <div className="font-mono opacity-80">
                    Respons ({llmTestResult.provider_name}): {llmTestResult.reply_preview}
                  </div>
                )}
              </div>
            )}
          </div>
        )}

        {step === 4 && mode === "first_run" && (
          <div className="space-y-4">
            <h2 className="text-base font-semibold">
              4. Akun CTO & Approver Cadangan (Separation of Duties)
            </h2>
            <p className="text-xs opacity-75">
              Minimal dua akun dengan email berbeda diperlukan agar Separation of Duties aktif sejak hari pertama (kosongkan jika ingin memakai 3 akun demo bawaan).
            </p>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-5">
              <div className="space-y-3 p-4 rounded-lg border">
                <div className="text-xs font-semibold uppercase">
                  Akun Utama: CTO
                </div>
                <label className="field">
                  Nama Lengkap
                  <input
                    value={ctoName}
                    onChange={(e) => setCtoName(e.target.value)}
                    placeholder="Andi Pratama"
                  />
                </label>
                <label className="field">
                  Email CTO
                  <input
                    type="email"
                    value={ctoEmail}
                    onChange={(e) => setCtoEmail(e.target.value)}
                    placeholder="cto@perusahaan.id"
                  />
                </label>
                <label className="field">
                  Kata Sandi (min. 6 karakter)
                  <input
                    type="password"
                    value={ctoPassword}
                    onChange={(e) => setCtoPassword(e.target.value)}
                    placeholder="Kata sandi CTO"
                  />
                </label>
              </div>

              <div className="space-y-3 p-4 rounded-lg border">
                <div className="text-xs font-semibold uppercase">
                  Approver Cadangan: CEO / Legal
                </div>
                <label className="field">
                  Nama Lengkap
                  <input
                    value={backupName}
                    onChange={(e) => setBackupName(e.target.value)}
                    placeholder="Dewi Kusuma"
                  />
                </label>
                <label className="field">
                  Email Approver Cadangan (harus berbeda)
                  <input
                    type="email"
                    value={backupEmail}
                    onChange={(e) => setBackupEmail(e.target.value)}
                    placeholder="legal@perusahaan.id"
                  />
                </label>
                <label className="field">
                  Kata Sandi (min. 6 karakter)
                  <input
                    type="password"
                    value={backupPassword}
                    onChange={(e) => setBackupPassword(e.target.value)}
                    placeholder="Kata sandi Approver Cadangan"
                  />
                </label>
              </div>
            </div>
          </div>
        )}

        {/* Step 4 (settings): Manajemen Anggota Tim */}
        {step === 4 && mode === "settings" && (
          <div className="space-y-5">
            <div>
              <h2 className="text-base font-semibold">
                Manajemen Anggota Tim
              </h2>
              <p className="text-xs opacity-75 mt-1">
                Hanya CTO atau Approver Cadangan yang dapat menambahkan akun anggota internal. Setiap penambahan akun dicatat permanen di audit log.
              </p>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
              <div className="space-y-3 p-4 rounded-lg border">
                <div className="text-xs font-semibold uppercase">
                  Tambah Anggota Baru
                </div>
                <label className="field">
                  Nama Lengkap
                  <input
                    value={newUserName}
                    onChange={(e) => setNewUserName(e.target.value)}
                    disabled={!canMutate || creatingUser}
                    placeholder="Rina DevOps"
                  />
                </label>
                <label className="field">
                  Email Perusahaan
                  <input
                    type="email"
                    value={newUserEmail}
                    onChange={(e) => setNewUserEmail(e.target.value)}
                    disabled={!canMutate || creatingUser}
                    placeholder="rina@perusahaan.id"
                  />
                </label>
                <label className="field">
                  Peran (RBAC)
                  <select
                    value={newUserRole}
                    onChange={(e) => setNewUserRole(e.target.value as UserRole)}
                    disabled={!canMutate || creatingUser}
                  >
                    <option value="engineer">Backend Engineer (Gerbang Ekspor & Lapor Manual)</option>
                    <option value="cto">CTO (Approver Utama & Pengaturan)</option>
                    <option value="backup_approver">Approver Cadangan: CEO / Legal</option>
                  </select>
                </label>
                <label className="field">
                  Kata Sandi Awal (min. 8 karakter)
                  <input
                    type="password"
                    value={newUserPassword}
                    onChange={(e) => setNewUserPassword(e.target.value)}
                    disabled={!canMutate || creatingUser}
                    placeholder="Minimal 8 karakter"
                  />
                </label>
                <button
                  type="button"
                  disabled={!canMutate || creatingUser}
                  onClick={() => void handleCreateUser()}
                  className="btn primary w-full"
                >
                  {creatingUser ? "Menyimpan Akun..." : "Buat Akun Anggota"}
                </button>
              </div>

              <div className="space-y-3 p-4 rounded-lg border">
                <div className="text-xs font-semibold uppercase">
                  Daftar Akun Aktif ({teamUsers.length})
                </div>
                {teamLoading ? (
                  <p className="text-xs opacity-70">Memuat daftar anggota...</p>
                ) : teamUsers.length === 0 ? (
                  <p className="text-xs opacity-70">Belum ada anggota terdaftar.</p>
                ) : (
                  <div className="space-y-2 max-h-72 overflow-y-auto pr-1">
                    {teamUsers.map((u) => (
                      <div
                        key={u.id}
                        className="p-2.5 rounded border flex items-center justify-between gap-2 text-xs"
                      >
                        <div className="min-w-0">
                          <div className="font-medium truncate">{u.name}</div>
                          <div className="opacity-75 truncate">{u.email}</div>
                        </div>
                        <span className="font-mono uppercase px-2 py-0.5 rounded border shrink-0">
                          {u.role}
                        </span>
                      </div>
                    ))}
                  </div>
                )}
              </div>
            </div>
          </div>
        )}

        {/* Footer Actions */}
        <div className="pt-4 border-t flex flex-wrap items-center justify-between gap-3">
          <div className="flex gap-2">
            {step > 1 && (
              <button
                type="button"
                onClick={() => setStep((s) => Math.max(1, s - 1))}
                className="btn"
              >
                Sebelumnya
              </button>
            )}
            {step < totalSteps && (
              <button
                type="button"
                onClick={() => setStep((s) => Math.min(totalSteps, s + 1))}
                className="btn"
              >
                Lanjut Langkah 0{step + 1}
              </button>
            )}
          </div>

          <button
            type="button"
            disabled={saving || !canMutate}
            onClick={() => void handleSave()}
            className="btn primary"
          >
            {saving
              ? "Menyimpan & Hot-Reload..."
              : mode === "first_run"
                ? "Selesaikan Setup & Aktifkan Sekura"
                : "Simpan & Terapkan (Hot-Reload)"}
          </button>
        </div>
      </div>
    </div>
  );

  if (mode === "first_run") {
    return (
      <main className="min-h-screen p-6 sm:p-10 max-w-4xl mx-auto">
        {content}
      </main>
    );
  }

  return <div className="max-w-4xl">{content}</div>;
}
