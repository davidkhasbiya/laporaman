"use client";

import { useState, type FormEvent } from "react";
import { useRouter } from "next/navigation";
import Link from "next/link";
import {
  ArrowLeft,
  Eye,
  EyeOff,
  LoaderCircle,
  ShieldCheck,
  UserRound,
} from "lucide-react";
import { createClient } from "../../lib/supabase/client";
import { getUserProfile } from "../../lib/supabase/profiles";
import { hasInvestigatorAccess } from "../../lib/supabase/roles";

type RoleChoice = "masyarakat" | "investigator";

type SignInPanelProps = {
  initialRole: RoleChoice | null;
  initialError?: string;
};

function getErrorMessage(error?: string) {
  if (error === "oauth") {
    return "Masuk dengan Google belum berhasil. Silakan coba lagi.";
  }
  if (error === "forbidden") {
    return "Akun ini belum memiliki akses ke dashboard yang dipilih.";
  }
  if (error === "profile") {
    return "Profil akun belum tersedia. Pastikan migrasi profiles sudah dijalankan.";
  }
  return null;
}

export default function SignInPanel({
  initialRole,
  initialError,
}: SignInPanelProps) {
  const router = useRouter();
  const [role, setRole] = useState<RoleChoice | null>(
    initialRole === "investigator" ? "investigator" : null,
  );
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [showPassword, setShowPassword] = useState(false);
  const [isLoading, setIsLoading] = useState(false);
  const [errorMessage, setErrorMessage] = useState(
    getErrorMessage(initialError),
  );

  function returnToRoleSelection() {
    setRole(null);
    setErrorMessage(null);
  }

  async function signInWithGoogle() {
    setIsLoading(true);
    setErrorMessage(null);

    try {
      const supabase = createClient();
      const { data, error } = await supabase.auth.signInWithOAuth({
        provider: "google",
        options: {
          redirectTo: `${window.location.origin}/auth/callback?next=/dashboard/masyarakat`,
          skipBrowserRedirect: true,
        },
      });

      if (error || !data.url) {
        setErrorMessage("Belum bisa masuk dengan Google. Silakan coba lagi.");
        setIsLoading(false);
        return;
      }

      window.location.assign(data.url);
    } catch {
      setErrorMessage("Koneksi ke layanan masuk belum tersedia. Silakan coba lagi.");
      setIsLoading(false);
    }
  }

  async function signInAsInvestigator(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setIsLoading(true);
    setErrorMessage(null);

    try {
      const supabase = createClient();
      const { error: signInError } = await supabase.auth.signInWithPassword({
        email,
        password,
      });

      if (signInError) {
        setErrorMessage(
          signInError.message.toLowerCase().includes("invalid login credentials")
            ? "Email atau kata sandi belum benar."
            : "Belum bisa masuk. Periksa koneksi lalu coba lagi.",
        );
        setIsLoading(false);
        return;
      }

      const { data, error: verificationError } = await supabase.auth.getUser();
      if (verificationError) {
        setErrorMessage("Akun belum dapat diverifikasi. Silakan coba lagi.");
        setIsLoading(false);
        return;
      }

      if (!data.user) {
        const { error: signOutError } = await supabase.auth.signOut();
        setErrorMessage(
          signOutError
            ? "Akun ini tidak memiliki akses Investigator. Silakan hubungi administrator."
            : "Akun ini belum memiliki akses Investigator.",
        );
        setIsLoading(false);
        return;
      }

      const profileResult = await getUserProfile(supabase, data.user.id);
      if (!profileResult.ok || !profileResult.profile) {
        const { error: signOutError } = await supabase.auth.signOut();
        setErrorMessage(
          signOutError
            ? "Profil akun belum tersedia dan sesi belum dapat ditutup. Silakan coba lagi."
            : profileResult.ok
              ? "Profil akun belum tersedia. Hubungi administrator."
              : profileResult.message,
        );
        setIsLoading(false);
        return;
      }

      if (!hasInvestigatorAccess(profileResult.profile.role)) {
        const { error: signOutError } = await supabase.auth.signOut();
        setErrorMessage(
          signOutError
            ? "Akun ini tidak memiliki akses Investigator. Silakan hubungi administrator."
            : "Akun ini belum memiliki akses Investigator.",
        );
        setIsLoading(false);
        return;
      }

      router.replace("/dashboard/investigator");
      router.refresh();
    } catch {
      setErrorMessage("Layanan masuk belum tersedia. Silakan coba lagi.");
      setIsLoading(false);
    }
  }

  return (
    <section className="auth-card auth-card-wide" aria-labelledby="auth-title">
      <div className="auth-header">
        <Link className="auth-brand" href="/" aria-label="LaporAman, ke beranda">
          <span className="auth-brand-mark">
            <ShieldCheck size={21} strokeWidth={2.2} />
          </span>
          <span>
            Lapor<span className="brand-accent">Aman</span>
          </span>
        </Link>
        {!role && (
          <Link className="auth-back-link auth-home-link" href="/">
            <ArrowLeft size={16} /> Kembali ke beranda
          </Link>
        )}
      </div>

      {!role ? (
        <>
          <div className="auth-heading">
            <p className="eyebrow">AKUN LAPORAMAN</p>
            <h1 id="auth-title">Masuk untuk melanjutkan</h1>
            <p>Pilih jenis akun yang sesuai untuk melanjutkan.</p>
          </div>
          <div className="auth-role-list">
            <article className="auth-role-card">
              <span className="auth-role-icon"><UserRound size={22} /></span>
              <h2>Masyarakat</h2>
              <p>Periksa dan laporkan website mencurigakan.</p>
              {errorMessage && (
                <p className="auth-error" role="alert">{errorMessage}</p>
              )}
              <button
                className="auth-submit auth-google-button"
                disabled={isLoading}
                onClick={signInWithGoogle}
                type="button"
              >
                {isLoading ? (
                  <LoaderCircle className="auth-spinner" size={19} />
                ) : (
                  <GoogleIcon />
                )}
                {isLoading ? "Menghubungkan ke Google..." : "Lanjutkan dengan Google"}
              </button>
            </article>
            <article className="auth-role-card">
              <span className="auth-role-icon"><ShieldCheck size={22} /></span>
              <h2>Investigator</h2>
              <p>Kelola dan periksa laporan website.</p>
              <button
                className="auth-submit auth-primary-button"
                disabled={isLoading}
                onClick={() => {
                  setErrorMessage(null);
                  setRole("investigator");
                }}
                type="button"
              >
                Masuk sebagai Investigator
              </button>
            </article>
          </div>
        </>
      ) : (
        <>
          <button
            className="auth-back-link auth-back-button"
            onClick={returnToRoleSelection}
            type="button"
          >
            <ArrowLeft size={16} /> Pilih jenis akun lain
          </button>
          <div className="auth-heading auth-heading-selected auth-investigator-heading">
            <p className="eyebrow">
              AKUN INVESTIGATOR
            </p>
            <h1 id="auth-title">Masuk sebagai Investigator</h1>
            <p>Masuk menggunakan email dan kata sandi akun yang diberikan administrator.</p>
          </div>

          <div className="auth-investigator-form">
            <h2 className="auth-form-title">Masuk ke akun Anda</h2>
            {errorMessage && (
              <p className="auth-error" role="alert">{errorMessage}</p>
            )}
            <form className="auth-form" onSubmit={signInAsInvestigator}>
              <label className="auth-field">
                <span>Email</span>
                <input
                  autoComplete="username"
                  disabled={isLoading}
                  onChange={(event) => setEmail(event.target.value)}
                  placeholder="nama@email.com"
                  required
                  type="email"
                  value={email}
                />
              </label>
              <label className="auth-field">
                <span>Password</span>
                <span className="auth-password-wrap">
                  <input
                    autoComplete="current-password"
                    disabled={isLoading}
                    onChange={(event) => setPassword(event.target.value)}
                    placeholder="Masukkan kata sandi"
                    required
                    type={showPassword ? "text" : "password"}
                    value={password}
                  />
                  <button
                    aria-label={showPassword ? "Sembunyikan kata sandi" : "Tampilkan kata sandi"}
                    aria-pressed={showPassword}
                    className="auth-password-toggle"
                    onClick={() => setShowPassword((visible) => !visible)}
                    type="button"
                  >
                    {showPassword ? <EyeOff size={19} /> : <Eye size={19} />}
                  </button>
                </span>
              </label>
              <button
                className="auth-submit auth-primary-button"
                disabled={isLoading}
                type="submit"
              >
                {isLoading && <LoaderCircle className="auth-spinner" size={18} />}
                {isLoading
                  ? "Memverifikasi akun..."
                  : "Masuk"}
              </button>
            </form>
          </div>
        </>
      )}
    </section>
  );
}

function GoogleIcon() {
  return (
    <svg aria-hidden="true" className="auth-google-icon" viewBox="0 0 48 48">
      <path fill="#EA4335" d="M24 9.5c3.54 0 6.71 1.22 9.21 3.6l6.85-6.85C35.9 2.38 30.47 0 24 0 14.62 0 6.51 5.38 2.56 13.22l7.98 6.19C12.43 13.72 17.74 9.5 24 9.5Z" />
      <path fill="#4285F4" d="M46.98 24.55c0-1.57-.15-3.09-.38-4.55H24v9.02h12.94c-.58 2.96-2.26 5.48-4.76 7.18l7.73 6C44.42 37.96 46.98 31.7 46.98 24.55Z" />
      <path fill="#FBBC05" d="M10.53 28.59a14.4 14.4 0 0 1 0-9.18l-7.98-6.19a23.94 23.94 0 0 0 0 21.56l7.98-6.19Z" />
      <path fill="#34A853" d="M24 48c6.48 0 11.93-2.13 15.91-5.8l-7.73-6c-2.14 1.45-4.88 2.3-8.18 2.3-6.26 0-11.57-4.22-13.47-9.91l-7.98 6.19C6.51 42.62 14.62 48 24 48Z" />
    </svg>
  );
}
