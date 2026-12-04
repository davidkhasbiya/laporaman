import { Suspense } from "react";
import { redirect } from "next/navigation";
import { connection } from "next/server";
import DashboardShell from "../../dashboard-shell";
import { getUserProfile } from "../../../../lib/supabase/profiles";
import { hasInvestigatorAccess } from "../../../../lib/supabase/roles";
import { createClient, getAuthenticatedUser } from "../../../../lib/supabase/server";
import InvestigatorCandidatesContent from "../investigator-candidates-content";

export default function InvestigatorCandidatesPage() {
  return (
    <Suspense fallback={<main className="dashboard-page-loading" role="status">Memuat kandidat website...</main>}>
      <InvestigatorCandidatesPageContent />
    </Suspense>
  );
}

async function InvestigatorCandidatesPageContent() {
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

  return (
    <DashboardShell
      activeItem="candidates"
      displayName={profileResult.profile.full_name?.trim() || undefined}
      email={user.email}
      role="investigator"
    >
      <InvestigatorCandidatesContent />
    </DashboardShell>
  );
}
