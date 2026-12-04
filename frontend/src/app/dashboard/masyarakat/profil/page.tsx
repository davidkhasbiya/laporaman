import { Suspense } from "react";
import { redirect } from "next/navigation";
import { connection } from "next/server";
import DashboardShell from "../../dashboard-shell";
import { CommunityProfileEditor } from "./profile-editor";
import { getUserProfile } from "../../../../lib/supabase/profiles";
import {
  hasCommunityAccess,
  hasInvestigatorAccess,
} from "../../../../lib/supabase/roles";
import {
  createClient,
  getAuthenticatedUser,
} from "../../../../lib/supabase/server";

export default function CommunityProfilePage() {
  return (
    <Suspense fallback={<main className="dashboard-page-loading" role="status">Memuat profil...</main>}>
      <CommunityProfilePageContent />
    </Suspense>
  );
}

async function CommunityProfilePageContent() {
  await connection();
  const user = await getAuthenticatedUser();
  if (!user) {
    redirect("/login?role=masyarakat");
  }

  const supabase = await createClient();
  const profileResult = await getUserProfile(supabase, user.id);
  if (!profileResult.ok || !profileResult.profile) {
    redirect("/login?role=masyarakat&error=profile");
  }
  if (hasInvestigatorAccess(profileResult.profile.role)) {
    redirect("/dashboard/investigator");
  }
  if (!hasCommunityAccess(profileResult.profile.role)) {
    redirect("/login?role=masyarakat&error=forbidden");
  }

  return (
    <DashboardShell
      activeItem="profile"
      displayName={profileResult.profile.full_name?.trim() || undefined}
      email={user.email}
      role="masyarakat"
    >
      <div className="community-profile-page">
        <header className="dashboard-heading">
          <p className="eyebrow">AKUN</p>
          <h1>Profil Saya</h1>
          <p>Kelola informasi dasar akun LaporAman.</p>
        </header>
        <CommunityProfileEditor
          email={profileResult.profile.email ?? user.email ?? ""}
          profile={profileResult.profile}
        />
      </div>
    </DashboardShell>
  );
}
