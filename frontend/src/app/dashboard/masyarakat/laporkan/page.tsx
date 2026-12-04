import { Suspense } from "react";
import { redirect } from "next/navigation";
import { connection } from "next/server";
import DashboardShell from "../../dashboard-shell";
import {
  ReportPageContent,
  ReportPageFallback,
} from "../../../components/report-page-content";
import { getUserProfile } from "../../../../lib/supabase/profiles";
import {
  hasCommunityAccess,
  hasInvestigatorAccess,
} from "../../../../lib/supabase/roles";
import {
  createClient,
  getAuthenticatedUser,
} from "../../../../lib/supabase/server";

type CommunityReportPageProps = {
  searchParams: Promise<{ url?: string | string[] }>;
};

export default function CommunityReportPage({
  searchParams,
}: CommunityReportPageProps) {
  return (
    <Suspense fallback={<main className="dashboard-page-loading" role="status">Memuat formulir laporan...</main>}>
      <CommunityReportPageContent searchParams={searchParams} />
    </Suspense>
  );
}

async function CommunityReportPageContent({
  searchParams,
}: CommunityReportPageProps) {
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

  const displayName = profileResult.profile.full_name?.trim() || undefined;

  return (
    <DashboardShell
      activeItem="report"
      displayName={displayName}
      email={user.email}
      role="masyarakat"
    >
      <Suspense fallback={<ReportPageFallback />}>
        <ReportPageContent
          allowAccountReporting
          dashboardContext
          searchParams={searchParams}
        />
      </Suspense>
    </DashboardShell>
  );
}
