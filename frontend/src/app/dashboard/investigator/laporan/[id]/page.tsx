import { Suspense } from "react";
import { redirect } from "next/navigation";
import { connection } from "next/server";
import DashboardShell from "../../../dashboard-shell";
import InvestigatorReportDetail from "../../report-detail";
import { getUserProfile } from "../../../../../lib/supabase/profiles";
import { hasInvestigatorAccess } from "../../../../../lib/supabase/roles";
import { createClient, getAuthenticatedUser } from "../../../../../lib/supabase/server";

type InvestigatorReportPageProps = {
  params: Promise<{ id: string }>;
};

export default function InvestigatorReportPage({ params }: InvestigatorReportPageProps) {
  return (
    <Suspense fallback={<main className="dashboard-page-loading" role="status">Memuat detail laporan...</main>}>
      <InvestigatorReportPageContent params={params} />
    </Suspense>
  );
}

async function InvestigatorReportPageContent({ params }: InvestigatorReportPageProps) {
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
  const { id } = await params;

  return (
    <DashboardShell
      activeItem="reports"
      displayName={profileResult.profile.full_name?.trim() || undefined}
      email={user.email}
      role="investigator"
    >
      <InvestigatorReportDetail reportId={id} />
    </DashboardShell>
  );
}
