"use client";

import Image from "next/image";
import { useState, type FormEvent } from "react";
import { useRouter } from "next/navigation";
import { CheckCircle2, LoaderCircle, ShieldCheck, UserRound } from "lucide-react";
import type { UserProfile } from "@/lib/supabase/profiles";
import { updateCurrentUserFullName } from "@/lib/supabase/profiles";
import { createClient } from "@/lib/supabase/client";

function getSafeAvatarUrl(value: string | null) {
  if (!value) return null;
  try {
    const url = new URL(value);
    return url.protocol === "https:" && !url.username && !url.password ? url.toString() : null;
  } catch {
    return null;
  }
}

function getInitials(name: string | null) {
  const words = name?.trim().split(/\s+/).filter(Boolean) ?? [];
  return words.slice(0, 2).map((word) => word[0].toLocaleUpperCase("id-ID")).join("");
}

function formatJoinDate(value: string) {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "Tanggal tidak tersedia";
  return new Intl.DateTimeFormat("id-ID", { dateStyle: "long" }).format(date);
}

export function ProfileEditor({
  profile,
  email,
  roleLabel = "Masyarakat",
}: {
  profile: UserProfile;
  email: string;
  roleLabel?: string;
}) {
  const savedName = profile.full_name ?? "";
  const [name, setName] = useState(savedName);
  const [currentName, setCurrentName] = useState(savedName);
  const [error, setError] = useState("");
  const [success, setSuccess] = useState("");
  const [isSaving, setIsSaving] = useState(false);
  const [avatarFailed, setAvatarFailed] = useState(false);
  const router = useRouter();
  const avatarUrl = getSafeAvatarUrl(profile.avatar_url);
  const initials = getInitials(currentName);
  const hasChanges = name.trim() !== currentName.trim();

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");
    setSuccess("");
    setIsSaving(true);
    try {
      const result = await updateCurrentUserFullName(createClient(), name);
      if (!result.ok || !result.profile) {
        setError(result.ok ? "Profil belum dapat dimuat ulang." : result.message);
        return;
      }
      const updatedName = result.profile.full_name ?? "";
      setName(updatedName);
      setCurrentName(updatedName);
      setSuccess("Nama lengkap berhasil disimpan.");
      router.refresh();
    } catch {
      setError("Nama belum dapat disimpan. Periksa koneksi lalu coba kembali.");
    } finally {
      setIsSaving(false);
    }
  }

  function cancelEdit() {
    setName(currentName);
    setError("");
    setSuccess("");
  }

  return (
    <div className="community-profile-layout">
      <section className="community-profile-card" aria-labelledby="profile-heading">
        <header className="community-profile-card-heading">
          <div>
            <h2 id="profile-heading">Informasi Akun</h2>
            <p>Informasi akun yang terhubung dengan LaporAman.</p>
          </div>
        </header>
        <div className="community-profile-identity">
          <div className="community-profile-avatar" aria-label="Foto profil">
            {avatarUrl && !avatarFailed ? (
              <Image
                alt="Foto profil"
                height={80}
                onError={() => setAvatarFailed(true)}
                referrerPolicy="no-referrer"
                src={avatarUrl}
                unoptimized
                width={80}
              />
            ) : initials ? (
              <span aria-hidden="true">{initials}</span>
            ) : (
              <UserRound aria-hidden="true" size={32} />
            )}
          </div>
          <div className="community-profile-identity-copy">
            <h3>{currentName || roleLabel}</h3>
            <span className="community-profile-role">{roleLabel}</span>
          </div>
        </div>
        <dl className="community-profile-details">
          <div>
            <dt>Email akun</dt>
            <dd>{email || "Email tidak tersedia"}</dd>
          </div>
          <div>
            <dt>Bergabung sejak</dt>
            <dd>{formatJoinDate(profile.created_at)}</dd>
          </div>
        </dl>
        <p className="community-profile-avatar-note">
          {avatarUrl && !avatarFailed
            ? "Foto profil mengikuti penyedia login."
            : "Foto profil dari penyedia login tidak tersedia. Inisial nama digunakan sebagai avatar."}
        </p>
      </section>

      <div className="community-profile-secondary-grid">
        <section className="community-profile-card community-profile-edit-card" aria-labelledby="profile-edit-heading">
          <header className="community-profile-card-heading">
            <div>
              <h2 id="profile-edit-heading">Informasi Pribadi</h2>
              <p>Perbarui nama yang ditampilkan pada akun LaporAman.</p>
            </div>
          </header>
          <form className="community-profile-form" noValidate onSubmit={handleSubmit}>
            <label htmlFor="profile-name">Nama Lengkap</label>
            <input
              autoComplete="name"
              id="profile-name"
              maxLength={100}
              onChange={(event) => {
                setName(event.target.value);
                setError("");
                setSuccess("");
              }}
              required
              value={name}
            />
            <p className="community-profile-help">Nama ini akan ditampilkan pada akun LaporAman.</p>

            {error && <p className="community-profile-feedback is-error" role="alert">{error}</p>}
            {success && (
              <p className="community-profile-feedback is-success" role="status">
                <CheckCircle2 size={16} /> {success}
              </p>
            )}

            <div className="community-profile-actions">
              <button className="button button-primary" disabled={isSaving || !hasChanges} type="submit">
                {isSaving && <LoaderCircle className="loading-icon" size={17} />}
                {isSaving ? "Menyimpan..." : "Simpan Perubahan"}
              </button>
              <button
                className="community-profile-cancel"
                disabled={isSaving || !hasChanges}
                onClick={cancelEdit}
                type="button"
              >
                Batal
              </button>
            </div>
          </form>
        </section>

        <aside className="community-profile-card community-profile-security" aria-labelledby="profile-security-heading">
          <header className="community-profile-security-heading">
            <span className="community-profile-security-icon"><ShieldCheck size={20} /></span>
            <h2 id="profile-security-heading">Keamanan Akun</h2>
          </header>
          <ul>
            <li>Email dan role tidak dapat diubah melalui halaman profil.</li>
            <li>Foto profil saat ini mengikuti penyedia login.</li>
          </ul>
        </aside>
      </div>
    </div>
  );
}

export const CommunityProfileEditor = ProfileEditor;
