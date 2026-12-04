export type CommunityReport = {
  id: string;
  url: string;
  category: string;
  status: CommunityReportStatus;
  createdAt: string;
};

export type CommunityReportStatus =
  | "pending_review"
  | "under_review"
  | "internally_verified"
  | "need_more_information"
  | "duplicate"
  | "completed";

const reportStatuses: readonly CommunityReportStatus[] = [
  "pending_review",
  "under_review",
  "internally_verified",
  "need_more_information",
  "duplicate",
  "completed",
];

function isCommunityReportStatus(value: unknown): value is CommunityReportStatus {
  return typeof value === "string" && reportStatuses.some((status) => status === value);
}

export type CommunityReportPage = {
  items: CommunityReport[];
  pagination: {
    page: number;
    limit: number;
    total: number;
  };
};

export type CommunityReportDetail = CommunityReport & {
  description: string;
  updatedAt: string;
};

export type CommunityReportApiResult<T> =
  | { ok: true; data: T }
  | { ok: false; message: string };

export type CommunityReportOverview = {
  total: number;
  inProgress: number;
  completed: number;
  recentReports: CommunityReport[];
};

export type CommunityReportResult =
  | { ok: true; data: CommunityReportOverview }
  | { ok: false; message: string };

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null;
}

function parseReportPage(payload: unknown): CommunityReportPage | null {
  if (!isRecord(payload) || payload.success !== true || !isRecord(payload.data)) {
    return null;
  }

  const { items, pagination } = payload.data;
  if (!Array.isArray(items) || !isRecord(pagination)) return null;

  const total = pagination.total;
  const page = pagination.page;
  const limit = pagination.limit;
  if (
    typeof total !== "number" ||
    !Number.isInteger(total) ||
    total < 0 ||
    typeof page !== "number" ||
    !Number.isInteger(page) ||
    page < 1 ||
    typeof limit !== "number" ||
    !Number.isInteger(limit) ||
    limit < 1
  ) {
    return null;
  }

  const reports: CommunityReport[] = [];
  for (const item of items) {
    if (
      !isRecord(item) ||
      typeof item.id !== "string" ||
      typeof item.url !== "string" ||
      typeof item.category !== "string" ||
      !isCommunityReportStatus(item.status) ||
      typeof item.created_at !== "string"
    ) {
      return null;
    }

    reports.push({
      id: item.id,
      url: item.url,
      category: item.category,
      status: item.status,
      createdAt: item.created_at,
    });
  }

  return { items: reports, pagination: { page, limit, total } };
}

function getReportsEndpoint(suffix = ""): string | null {
  const configuredUrl = process.env.NEXT_PUBLIC_API_URL?.trim();
  if (!configuredUrl) return null;

  try {
    const parsedUrl = new URL(configuredUrl);
    if (parsedUrl.protocol !== "http:" && parsedUrl.protocol !== "https:") {
      return null;
    }

    const baseUrl = configuredUrl.replace(/\/+$/, "");
    const versionedBaseUrl = baseUrl.endsWith("/api/v1")
      ? baseUrl
      : `${baseUrl}/api/v1`;
    return `${versionedBaseUrl}/reports${suffix}`;
  } catch {
    return null;
  }
}

async function fetchReportPage(
  endpoint: string,
  accessToken: string,
  query: URLSearchParams,
): Promise<{ ok: true; page: CommunityReportPage } | { ok: false; message: string }> {
  try {
    const response = await fetch(`${endpoint}?${query.toString()}`, {
      cache: "no-store",
      headers: { Authorization: `Bearer ${accessToken}` },
    });

    if (!response.ok) {
      return {
        ok: false,
        message:
          response.status === 404
            ? "Layanan daftar laporan belum tersedia di backend."
            : "Laporan belum dapat dimuat. Silakan coba lagi beberapa saat lagi.",
      };
    }

    const page = parseReportPage(await response.json());
    if (!page) {
      return {
        ok: false,
        message: "Format data laporan dari layanan belum sesuai.",
      };
    }

    return { ok: true, page };
  } catch {
    return {
      ok: false,
      message: "Layanan laporan belum dapat dihubungi. Silakan coba lagi nanti.",
    };
  }
}

export async function getCommunityReportsPage(
  accessToken: string,
  options: { page: number; limit: number; status?: string; search?: string },
): Promise<CommunityReportApiResult<CommunityReportPage>> {
  const endpoint = getReportsEndpoint("/me");
  if (!endpoint) {
    return { ok: false, message: "Layanan laporan belum terhubung atau URL API belum dikonfigurasi." };
  }
  const query = new URLSearchParams({
    page: String(options.page),
    limit: String(options.limit),
  });
  if (options.status) query.set("status", options.status);
  if (options.search) query.set("search", options.search);
  const result = await fetchReportPage(endpoint, accessToken, query);
  return result.ok
    ? { ok: true, data: result.page }
    : { ok: false, message: result.message };
}

export async function getCommunityReportDetail(
  accessToken: string,
  reportId: string,
): Promise<CommunityReportApiResult<CommunityReportDetail>> {
  const endpoint = getReportsEndpoint(`/${encodeURIComponent(reportId)}`);
  if (!endpoint) {
    return { ok: false, message: "Layanan laporan belum terhubung atau URL API belum dikonfigurasi." };
  }
  try {
    const response = await fetch(endpoint, {
      cache: "no-store",
      headers: { Authorization: `Bearer ${accessToken}` },
    });
    const payload: unknown = await response.json();
    if (!response.ok) {
      return {
        ok: false,
        message:
          response.status === 404
            ? "Laporan tidak ditemukan atau tidak dapat diakses."
            : "Detail laporan belum dapat dimuat. Silakan coba lagi.",
      };
    }
    if (
      !isRecord(payload) ||
      payload.success !== true ||
      !isRecord(payload.data) ||
      typeof payload.data.id !== "string" ||
      typeof payload.data.url !== "string" ||
      typeof payload.data.category !== "string" ||
      typeof payload.data.description !== "string" ||
      !isCommunityReportStatus(payload.data.status) ||
      typeof payload.data.created_at !== "string" ||
      typeof payload.data.updated_at !== "string"
    ) {
      return { ok: false, message: "Format detail laporan dari layanan belum sesuai." };
    }
    return {
      ok: true,
      data: {
        id: payload.data.id,
        url: payload.data.url,
        category: payload.data.category,
        description: payload.data.description,
        status: payload.data.status,
        createdAt: payload.data.created_at,
        updatedAt: payload.data.updated_at,
      },
    };
  } catch {
    return { ok: false, message: "Layanan laporan belum dapat dihubungi. Silakan coba lagi nanti." };
  }
}

export async function getCommunityReportOverview(
  accessToken: string,
): Promise<CommunityReportResult> {
  const endpoint = getReportsEndpoint();
  if (!endpoint) {
    return {
      ok: false,
      message: "Layanan laporan belum terhubung atau URL API belum dikonfigurasi.",
    };
  }

  const queries = [
    new URLSearchParams({ page: "1", limit: "5" }),
    new URLSearchParams({ page: "1", limit: "1" }),
    new URLSearchParams({ page: "1", limit: "1", status: "pending_review" }),
    new URLSearchParams({ page: "1", limit: "1", status: "under_review" }),
    new URLSearchParams({ page: "1", limit: "1", status: "completed" }),
  ];
  const results = await Promise.all(
    queries.map((query) => fetchReportPage(endpoint + "/me", accessToken, query)),
  );
  const failedResult = results.find((result) => !result.ok);

  if (failedResult && !failedResult.ok) {
    return { ok: false, message: failedResult.message };
  }

  const [recent, total, pending, underReview, completed] = results;
  if (!recent.ok || !total.ok || !pending.ok || !underReview.ok || !completed.ok) {
    return {
      ok: false,
      message: "Ringkasan laporan belum dapat dimuat. Silakan coba lagi nanti.",
    };
  }

  return {
    ok: true,
    data: {
      total: total.page.pagination.total,
      inProgress: pending.page.pagination.total + underReview.page.pagination.total,
      completed: completed.page.pagination.total,
      recentReports: recent.page.items,
    },
  };
}
