import { Suspense } from "react";
import { redirect } from "next/navigation";
import { connection } from "next/server";
import DashboardShell from "../../../dashboard-shell";
import InvestigatorCandidateDetail from "../../investigator-candidate-detail";
import { getUserProfile } from "../../../../../lib/supabase/profiles";
import { hasInvestigatorAccess } from "../../../../../lib/supabase/roles";
import { createClient, getAuthenticatedUser } from "../../../../../lib/supabase/server";

type InvestigatorCandidatePageProps = {
  params: Promise<{ domain: string }>;
};

export default function InvestigatorCandidatePage({ params }: InvestigatorCandidatePageProps) {
  return (
    <Suspense fallback={<main className="dashboard-page-loading" role="status">Memuat detail kandidat...</main>}>
      <InvestigatorCandidatePageContent params={params} />
    </Suspense>
  );
}

async function InvestigatorCandidatePageContent({ params }: InvestigatorCandidatePageProps) {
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
  const { domain } = await params;

  return (
    <DashboardShell
      activeItem="candidates"
      displayName={profileResult.profile.full_name?.trim() || undefined}
      email={user.email}
      role="investigator"
    >
      <InvestigatorCandidateDetail domain={domain} />
    </DashboardShell>
  );
}
