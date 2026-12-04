import { Suspense } from "react";
import { redirect } from "next/navigation";
import { connection } from "next/server";
import DashboardShell from "../dashboard-shell";
import { getUserProfile } from "../../../lib/supabase/profiles";
import { hasInvestigatorAccess } from "../../../lib/supabase/roles";
import { getInvestigatorDashboard } from "../../../lib/api/investigator-dashboard";
import { createClient, getAuthenticatedUser } from "../../../lib/supabase/server";
import InvestigatorDashboardContent from "./dashboard-content";

export default async function InvestigatorDashboardPage() {
  return (
    <Suspense fallback={<main className="dashboard-page-loading" role="status">Memuat dashboard...</main>}>
      <InvestigatorDashboardPageContent />
    </Suspense>
  );
}

async function InvestigatorDashboardPageContent() {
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

  const { data: sessionData, error: sessionError } = await supabase.auth.getSession();
  const dashboardData = sessionError
    ? {
        ok: false as const,
        message: "Sesi belum dapat digunakan untuk memuat statistik. Silakan masuk kembali.",
      }
    : !sessionData.session || sessionData.session.user.id !== user.id
      ? {
          ok: false as const,
          message: "Sesi akun tidak tersedia. Silakan masuk kembali.",
        }
      : await getInvestigatorDashboard(sessionData.session.access_token);
  const displayName = profileResult.profile.full_name?.trim() || undefined;

  return (
    <DashboardShell
      activeItem="dashboard"
      displayName={displayName}
      email={user.email}
      role="investigator"
    >
      <InvestigatorDashboardContent
        displayName={displayName}
        email={user.email}
        result={dashboardData}
      />
    </DashboardShell>
  );
}
