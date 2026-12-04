import { NextResponse, type NextRequest } from "next/server";
import { createClient } from "../../../lib/supabase/server";

function loginRedirect(request: NextRequest, error: string) {
  const url = new URL("/login", request.url);
  url.searchParams.set("role", "masyarakat");
  url.searchParams.set("error", error);
  return NextResponse.redirect(url);
}

export async function GET(request: NextRequest) {
  const requestUrl = new URL(request.url);
  const code = requestUrl.searchParams.get("code");

  if (!code) {
    return loginRedirect(request, "oauth");
  }

  const supabase = await createClient();
  const { error: exchangeError } =
    await supabase.auth.exchangeCodeForSession(code);

  if (exchangeError) {
    return loginRedirect(request, "oauth");
  }

  const { data, error: userError } = await supabase.auth.getUser();
  if (userError || !data.user) {
    return loginRedirect(request, "oauth");
  }

  const nextPath = requestUrl.searchParams.get("next");
  const safeNextPath =
    nextPath?.startsWith("/") && !nextPath.startsWith("//")
      ? nextPath
      : "/dashboard/masyarakat";

  return NextResponse.redirect(new URL(safeNextPath, request.url));
}
