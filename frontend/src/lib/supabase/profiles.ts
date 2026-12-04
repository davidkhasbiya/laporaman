import type { SupabaseClient } from "@supabase/supabase-js";

export type ProfileRole = "masyarakat" | "investigator";

export type UserProfile = {
  id: string;
  full_name: string | null;
  email: string | null;
  role: ProfileRole;
  avatar_url: string | null;
  created_at: string;
};

export type UserProfileResult =
  | { ok: true; profile: UserProfile | null }
  | { ok: false; message: string };

export async function getUserProfile(
  supabase: SupabaseClient,
  userId: string,
): Promise<UserProfileResult> {
  const { data, error } = await supabase
    .from("profiles")
    .select("id, full_name, email, role, avatar_url, created_at")
    .eq("id", userId)
    .maybeSingle();

  if (error) {
    return {
      ok: false,
      message: "Profil belum dapat dibaca. Pastikan migrasi profiles sudah dijalankan.",
    };
  }

  if (!data) {
    return { ok: true, profile: null };
  }

  if (
    typeof data.id !== "string" ||
    (data.role !== "masyarakat" && data.role !== "investigator") ||
    (data.full_name !== null && typeof data.full_name !== "string") ||
    (data.email !== null && typeof data.email !== "string") ||
    (data.avatar_url !== null && typeof data.avatar_url !== "string") ||
    typeof data.created_at !== "string" ||
    Number.isNaN(Date.parse(data.created_at))
  ) {
    return {
      ok: false,
      message: "Data profil belum sesuai. Hubungi administrator untuk memeriksanya.",
    };
  }

  return {
    ok: true,
    profile: {
      id: data.id,
      full_name: data.full_name,
      email: data.email,
      role: data.role,
      avatar_url: data.avatar_url,
      created_at: data.created_at,
    },
  };
}

export async function updateCurrentUserFullName(
  supabase: SupabaseClient,
  value: string,
): Promise<UserProfileResult> {
  const fullName = value.trim();
  const nameLength = [...fullName].length;
  if (
    nameLength < 1 ||
    nameLength > 100 ||
    /[\u0000-\u001f\u007f]/u.test(fullName)
  ) {
    return {
      ok: false,
      message: "Nama lengkap wajib diisi dan maksimal 100 karakter.",
    };
  }

  const { data: userData, error: userError } = await supabase.auth.getUser();
  if (userError || !userData.user) {
    return {
      ok: false,
      message: "Sesi akun tidak tersedia. Silakan masuk kembali.",
    };
  }

  const { error: updateError } = await supabase
    .from("profiles")
    .update({ full_name: fullName })
    .eq("id", userData.user.id);
  if (updateError) {
    return {
      ok: false,
      message: "Nama belum dapat disimpan. Periksa koneksi lalu coba kembali.",
    };
  }

  const result = await getUserProfile(supabase, userData.user.id);
  if (!result.ok || !result.profile) {
    return {
      ok: false,
      message: result.ok
        ? "Nama tersimpan, tetapi profil belum dapat dimuat ulang."
        : result.message,
    };
  }
  return result;
}
