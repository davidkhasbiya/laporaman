import { Suspense } from "react";
import { redirect } from "next/navigation";
import { connection } from "next/server";
import DashboardShell from "../../dashboard-shell";
import { ProfileEditor } from "../../masyarakat/profil/profile-editor";
import { getUserProfile } from "../../../../lib/supabase/profiles";
import { hasInvestigatorAccess } from "../../../../lib/supabase/roles";
import { createClient, getAuthenticatedUser } from "../../../../lib/supabase/server";

export default function InvestigatorProfilePage() {
  return (
    <Suspense fallback={<main className="dashboard-page-loading" role="status">Memuat profil...</main>}>
      <InvestigatorProfilePageContent />
    </Suspense>
  );
}

async function InvestigatorProfilePageContent() {
  await connection();
  const user = await getAuthenticatedUser();
  if (!user) {
    redirect("/login?role=investigator");
  }

  const supabase = await createClient();
  const profileResult = await getUserProfile(supabase, user.id);
  if (!profileResult.ok || !profileResult.profile) {
    redirect("/login?role=investigator&error=profile");
  }
  if (!hasInvestigatorAccess(profileResult.profile.role)) {
    redirect("/login?role=investigator&error=forbidden");
  }

  const profile = profileResult.profile;
  return (
    <DashboardShell
      activeItem="profile"
      displayName={profile.full_name?.trim() || undefined}
      email={user.email}
      role="investigator"
    >
      <div className="community-profile-page">
        <header className="dashboard-heading">
          <p className="eyebrow">AKUN INVESTIGATOR</p>
          <h1>Profil Saya</h1>
          <p>Kelola informasi dasar akun Investigator LaporAman.</p>
        </header>
        <ProfileEditor
          email={profile.email ?? user.email ?? ""}
          profile={profile}
          roleLabel="Investigator"
        />
      </div>
    </DashboardShell>
  );
}
