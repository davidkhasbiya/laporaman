import { Suspense } from "react";
import SignInPanel from "./sign-in-panel";

type SignInPageProps = {
  searchParams: Promise<{
    role?: string;
    error?: string;
  }>;
};

export default function SignInPage({ searchParams }: SignInPageProps) {
  return (
    <main className="auth-page">
      <Suspense fallback={<div className="auth-page-loading" role="status">Menyiapkan halaman masuk...</div>}>
        <SignInPageContent searchParams={searchParams} />
      </Suspense>
    </main>
  );
}

async function SignInPageContent({ searchParams }: SignInPageProps) {
  const { role, error } = await searchParams;

  return (
    <SignInPanel
      initialError={error}
      initialRole={role === "masyarakat" || role === "investigator" ? role : null}
    />
  );
}
