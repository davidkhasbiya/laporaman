import { Suspense } from "react";
import { redirect } from "next/navigation";
import { connection } from "next/server";
import DashboardShell from "../../dashboard-shell";
import {
  WebsiteCheckingContent,
  WebsiteCheckingFallback,
} from "../../../components/website-checking-content";
import { getUserProfile } from "../../../../lib/supabase/profiles";
import {
  hasCommunityAccess,
  hasInvestigatorAccess,
} from "../../../../lib/supabase/roles";
import {
  createClient,
  getAuthenticatedUser,
} from "../../../../lib/supabase/server";

type CommunityWebsiteCheckPageProps = {
  searchParams: Promise<{ url?: string | string[] }>;
};

export default function CommunityWebsiteCheckPage({
  searchParams,
}: CommunityWebsiteCheckPageProps) {
  return (
    <Suspense fallback={<main className="dashboard-page-loading" role="status">Memuat pemeriksaan...</main>}>
      <CommunityWebsiteCheckPageContent searchParams={searchParams} />
    </Suspense>
  );
}

async function CommunityWebsiteCheckPageContent({
  searchParams,
}: CommunityWebsiteCheckPageProps) {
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
      activeItem="check"
      displayName={displayName}
      email={user.email}
      role="masyarakat"
    >
      <Suspense fallback={<WebsiteCheckingFallback />}>
        <WebsiteCheckingContent searchParams={searchParams} />
      </Suspense>
    </DashboardShell>
  );
}
