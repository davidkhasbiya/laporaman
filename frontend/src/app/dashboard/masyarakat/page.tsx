import { Suspense } from "react";
import { redirect } from "next/navigation";
import { connection } from "next/server";
import DashboardShell from "../dashboard-shell";
import { getUserProfile } from "../../../lib/supabase/profiles";
import { hasCommunityAccess, hasInvestigatorAccess } from "../../../lib/supabase/roles";
import { getCommunityReportOverview } from "../../../lib/api/community-reports";
import { createClient, getAuthenticatedUser } from "../../../lib/supabase/server";
import CommunityDashboardView from "./dashboard-content";

export default async function CommunityDashboardPage() {
  return (
    <Suspense fallback={<main className="dashboard-page-loading" role="status">Memuat dashboard...</main>}>
      <CommunityDashboardPageContent />
    </Suspense>
  );
}

async function CommunityDashboardPageContent() {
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

  const { data: sessionData, error: sessionError } = await supabase.auth.getSession();
  const reports = sessionError
    ? {
        ok: false as const,
        message: "Sesi belum dapat digunakan untuk memuat laporan. Silakan masuk kembali.",
      }
    : !sessionData.session || sessionData.session.user.id !== user.id
      ? {
          ok: false as const,
          message: "Sesi akun tidak tersedia. Silakan masuk kembali untuk melihat laporan.",
        }
      : await getCommunityReportOverview(sessionData.session.access_token);
  const displayName = profileResult.profile.full_name?.trim() || undefined;

  return (
    <DashboardShell displayName={displayName} email={user.email} role="masyarakat">
      <CommunityDashboardView
        displayName={displayName}
        email={user.email}
        reports={reports}
      />
    </DashboardShell>
  );
}
