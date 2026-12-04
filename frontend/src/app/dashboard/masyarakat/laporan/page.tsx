import { Suspense } from "react";
import { redirect } from "next/navigation";
import { connection } from "next/server";
import DashboardShell from "../../dashboard-shell";
import { CommunityReportsPage } from "./report-pages";
import { getUserProfile } from "../../../../lib/supabase/profiles";
import {
  hasCommunityAccess,
  hasInvestigatorAccess,
} from "../../../../lib/supabase/roles";
import {
  createClient,
  getAuthenticatedUser,
} from "../../../../lib/supabase/server";

export default function CommunityReportsPageRoute() {
  return (
    <Suspense fallback={<main className="dashboard-page-loading" role="status">Memuat Laporan Saya...</main>}>
      <CommunityReportsPageContent />
    </Suspense>
  );
}

async function CommunityReportsPageContent() {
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
      activeItem="my-reports"
      displayName={profileResult.profile.full_name?.trim() || undefined}
      email={user.email}
      role="masyarakat"
    >
      <CommunityReportsPage />
    </DashboardShell>
  );
}
