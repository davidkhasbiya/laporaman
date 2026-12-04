import { Suspense } from "react";
import { redirect } from "next/navigation";
import { connection } from "next/server";
import DashboardShell from "../../../dashboard-shell";
import { CommunityReportDetailPage } from "../report-pages";
import { getUserProfile } from "../../../../../lib/supabase/profiles";
import {
  hasCommunityAccess,
  hasInvestigatorAccess,
} from "../../../../../lib/supabase/roles";
import {
  createClient,
  getAuthenticatedUser,
} from "../../../../../lib/supabase/server";

type CommunityReportDetailRouteProps = {
  params: Promise<{ id: string }>;
};

export default function CommunityReportDetailRoute({
  params,
}: CommunityReportDetailRouteProps) {
  return (
    <Suspense fallback={<main className="dashboard-page-loading" role="status">Memuat detail laporan...</main>}>
      <CommunityReportDetailContent params={params} />
    </Suspense>
  );
}

async function CommunityReportDetailContent({
  params,
}: CommunityReportDetailRouteProps) {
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
  const { id } = await params;

  return (
    <DashboardShell
      activeItem="my-reports"
      displayName={profileResult.profile.full_name?.trim() || undefined}
      email={user.email}
      role="masyarakat"
    >
      <CommunityReportDetailPage reportId={id} />
    </DashboardShell>
  );
}
