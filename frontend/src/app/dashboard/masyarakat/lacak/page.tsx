import { Suspense } from "react";
import type { Metadata } from "next";
import { redirect } from "next/navigation";
import { connection } from "next/server";
import DashboardShell from "../../dashboard-shell";
import { ReportTrackingPageContent } from "../../../components/report-tracking";
import { getUserProfile } from "../../../../lib/supabase/profiles";
import {
  hasCommunityAccess,
  hasInvestigatorAccess,
} from "../../../../lib/supabase/roles";
import {
  createClient,
  getAuthenticatedUser,
} from "../../../../lib/supabase/server";

export const metadata: Metadata = {
  title: "Lacak Laporan | LaporAman",
  description: "Pantau perkembangan laporan website menggunakan kode pelacakan.",
};

export default function CommunityReportTrackingPage() {
  return (
    <Suspense fallback={<main className="dashboard-page-loading" role="status">Memuat pelacakan laporan...</main>}>
      <CommunityReportTrackingPageContent />
    </Suspense>
  );
}

async function CommunityReportTrackingPageContent() {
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
      activeItem="tracking"
      displayName={profileResult.profile.full_name?.trim() || undefined}
      email={user.email}
      role="masyarakat"
    >
      <ReportTrackingPageContent dashboardContext />
    </DashboardShell>
  );
}
