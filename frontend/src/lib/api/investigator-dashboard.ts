export type InvestigatorReport = {
  id: string;
  url: string;
  category: string;
  status: string;
  createdAt: string;
};

export type InvestigatorReportDetail = InvestigatorReport & {
  description: string;
  updatedAt: string;
  allowedTransitions: string[];
  reviewHistory: InvestigatorReviewEvent[];
  reviewHistoryAvailable: boolean;
};

export type InvestigatorReviewEvent = {
  id: string;
  previousStatus: string;
  status: string;
  notes: string;
  createdAt: string;
};

export type InvestigatorReviewUpdate = InvestigatorReviewEvent & {
  reportId: string;
  updatedAt: string;
};

export type InvestigatorReportListFilter = {
  q: string;
  status: string;
  category: string;
  page: number;
  limit: number;
};

export type InvestigatorReportPage = {
  items: InvestigatorReport[];
  pagination: {
    page: number;
    limit: number;
    total: number;
    totalPages: number;
  };
};

export type InvestigatorCandidateCategoryCount = {
  category: string;
  count: number;
};

export type InvestigatorCandidateStatusCount = {
  status: string;
  count: number;
};

export type InvestigatorWebsiteCandidate = {
  domain: string;
  reportCount: number;
  verifiedReportCount: number;
  unverifiedReportCount: number;
  categories: InvestigatorCandidateCategoryCount[];
  statusCounts: InvestigatorCandidateStatusCount[];
  latestReportAt: string;
};

export type InvestigatorCandidateFilter = InvestigatorReportListFilter;

export type InvestigatorCandidatePage = {
  items: InvestigatorWebsiteCandidate[];
  pagination: InvestigatorReportPage["pagination"];
};

export type InvestigatorCandidateReviewEvent = {
  id: string;
  reportId: string;
  previousStatus: string;
  status: string;
  notes: string;
  createdAt: string;
};

export type InvestigatorWebsiteCandidateDetail = InvestigatorWebsiteCandidate & {
  reports: InvestigatorReport[];
  reportsTruncated: boolean;
  reviewHistory: InvestigatorCandidateReviewEvent[];
  reviewHistoryAvailable: boolean;
};

export type InvestigatorDashboardData = {
  stats: {
    totalReports: number;
    pendingReview: number;
    underReview: number;
    completedReview: number;
    needMoreInformation: number;
  };
  recentReports: InvestigatorReport[];
  candidates: InvestigatorReport[];
};

export type InvestigatorDashboardResult =
  | { ok: true; data: InvestigatorDashboardData }
  | { ok: false; message: string };

export type InvestigatorReportDetailResult =
  | { ok: true; report: InvestigatorReportDetail }
  | { ok: false; message: string; retryable: boolean };

export type InvestigatorReviewUpdateResult =
  | { ok: true; review: InvestigatorReviewUpdate }
  | { ok: false; message: string };

export type InvestigatorReportListResult =
  | { ok: true; data: InvestigatorReportPage }
  | { ok: false; message: string };

export type InvestigatorCandidateListResult =
  | { ok: true; data: InvestigatorCandidatePage }
  | { ok: false; message: string };

export type InvestigatorCandidateDetailResult =
  | { ok: true; candidate: InvestigatorWebsiteCandidateDetail }
  | { ok: false; message: string };

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null;
}

function isCount(value: unknown): value is number {
  return typeof value === "number" && Number.isInteger(value) && value >= 0;
}

function getApiBaseUrl(): string | null {
  const configuredUrl = process.env.NEXT_PUBLIC_API_URL?.trim();
  if (!configuredUrl) return null;

  try {
    const parsedUrl = new URL(configuredUrl);
    if (parsedUrl.protocol !== "http:" && parsedUrl.protocol !== "https:") {
      return null;
    }
    const baseUrl = configuredUrl.replace(/\/+$/, "");
    return baseUrl.endsWith("/api/v1") ? baseUrl : `${baseUrl}/api/v1`;
  } catch {
    return null;
  }
}

function parseReports(value: unknown): InvestigatorReport[] | null {
  if (!Array.isArray(value)) return null;
  const reports: InvestigatorReport[] = [];
  for (const item of value) {
    if (
      !isRecord(item) ||
      typeof item.id !== "string" ||
      typeof item.url !== "string" ||
      typeof item.category !== "string" ||
      typeof item.status !== "string" ||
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
  return reports;
}

function parseReviewHistory(value: unknown): InvestigatorReviewEvent[] | null {
  if (!Array.isArray(value)) return null;
  const history: InvestigatorReviewEvent[] = [];
  for (const item of value) {
    if (
      !isRecord(item) ||
      typeof item.id !== "string" ||
      typeof item.previous_status !== "string" ||
      typeof item.status !== "string" ||
      typeof item.notes !== "string" ||
      typeof item.created_at !== "string"
    ) {
      return null;
    }
    history.push({
      id: item.id,
      previousStatus: item.previous_status,
      status: item.status,
      notes: item.notes,
      createdAt: item.created_at,
    });
  }
  return history;
}

function parseCandidateSummary(value: unknown): InvestigatorWebsiteCandidate | null {
  if (
    !isRecord(value) ||
    typeof value.domain !== "string" ||
    !isCount(value.report_count) ||
    value.report_count < 1 ||
    !isCount(value.verified_report_count) ||
    !isCount(value.unverified_report_count) ||
    value.verified_report_count + value.unverified_report_count !== value.report_count ||
    typeof value.latest_report_at !== "string" ||
    Number.isNaN(Date.parse(value.latest_report_at)) ||
    !Array.isArray(value.categories) ||
    !Array.isArray(value.status_counts)
  ) {
    return null;
  }

  const categories: InvestigatorCandidateCategoryCount[] = [];
  let categoryTotal = 0;
  for (const item of value.categories) {
    if (
      !isRecord(item) ||
      typeof item.category !== "string" ||
      !isCount(item.count) ||
      item.count < 1
    ) {
      return null;
    }
    categories.push({ category: item.category, count: item.count });
    categoryTotal += item.count;
  }

  const statusCounts: InvestigatorCandidateStatusCount[] = [];
  let statusTotal = 0;
  for (const item of value.status_counts) {
    if (
      !isRecord(item) ||
      typeof item.status !== "string" ||
      !isCount(item.count) ||
      item.count < 1
    ) {
      return null;
    }
    statusCounts.push({ status: item.status, count: item.count });
    statusTotal += item.count;
  }
  if (categoryTotal !== value.report_count || statusTotal !== value.report_count) {
    return null;
  }

  return {
    domain: value.domain,
    reportCount: value.report_count,
    verifiedReportCount: value.verified_report_count,
    unverifiedReportCount: value.unverified_report_count,
    categories,
    statusCounts,
    latestReportAt: value.latest_report_at,
  };
}

function parseCandidateSummaries(value: unknown): InvestigatorWebsiteCandidate[] | null {
  if (!Array.isArray(value)) return null;
  const candidates: InvestigatorWebsiteCandidate[] = [];
  const domains = new Set<string>();
  for (const item of value) {
    const candidate = parseCandidateSummary(item);
    if (!candidate || domains.has(candidate.domain)) return null;
    domains.add(candidate.domain);
    candidates.push(candidate);
  }
  return candidates;
}

function parseCandidateReviewHistory(value: unknown): InvestigatorCandidateReviewEvent[] | null {
  if (!Array.isArray(value)) return null;
  const history: InvestigatorCandidateReviewEvent[] = [];
  for (const item of value) {
    if (
      !isRecord(item) ||
      typeof item.id !== "string" ||
      typeof item.report_id !== "string" ||
      typeof item.previous_status !== "string" ||
      typeof item.status !== "string" ||
      typeof item.notes !== "string" ||
      typeof item.created_at !== "string"
    ) {
      return null;
    }
    history.push({
      id: item.id,
      reportId: item.report_id,
      previousStatus: item.previous_status,
      status: item.status,
      notes: item.notes,
      createdAt: item.created_at,
    });
  }
  return history;
}

export async function getInvestigatorDashboard(
  accessToken: string,
): Promise<InvestigatorDashboardResult> {
  const baseUrl = getApiBaseUrl();
  if (!baseUrl) {
    return { ok: false, message: "URL API backend belum dikonfigurasi." };
  }

  try {
    const response = await fetch(`${baseUrl}/investigator/dashboard`, {
      cache: "no-store",
      headers: { Authorization: `Bearer ${accessToken}` },
    });
    if (!response.ok) {
      if (response.status === 401 || response.status === 403) {
        return { ok: false, message: "Akses ditolak. Pastikan akun memiliki role Investigator." };
      }
      return { ok: false, message: "Data dashboard belum dapat dimuat. Silakan coba lagi nanti." };
    }

    const payload: unknown = await response.json();
    if (!isRecord(payload) || payload.success !== true || !isRecord(payload.data)) {
      return { ok: false, message: "Format data dashboard dari backend belum sesuai." };
    }
    const { stats, recent_reports: recentReports, candidates } = payload.data;
    if (!isRecord(stats)) {
      return { ok: false, message: "Ringkasan dashboard dari backend belum lengkap." };
    }
    const totalReports = stats.total_reports;
    const pendingReview = stats.pending_review;
    const underReview = stats.under_review;
    const completedReview = stats.completed_review;
    const needMoreInformation = stats.need_more_information;
    const parsedRecent = parseReports(recentReports);
    const parsedCandidates = parseReports(candidates);
    if (
      !isCount(totalReports) ||
      !isCount(pendingReview) ||
      !isCount(underReview) ||
      !isCount(completedReview) ||
      !isCount(needMoreInformation) ||
      !parsedRecent ||
      !parsedCandidates
    ) {
      return { ok: false, message: "Data dashboard dari backend belum lengkap." };
    }

    return {
      ok: true,
      data: {
        stats: {
          totalReports,
          pendingReview,
          underReview,
          completedReview,
          needMoreInformation,
        },
        recentReports: parsedRecent,
        candidates: parsedCandidates,
      },
    };
  } catch {
    return { ok: false, message: "Backend belum dapat dihubungi untuk memuat dashboard." };
  }
}

export async function getInvestigatorReportDetail(
  accessToken: string,
  reportId: string,
): Promise<InvestigatorReportDetailResult> {
  const baseUrl = getApiBaseUrl();
  if (!baseUrl) {
    return { ok: false, message: "URL API backend belum dikonfigurasi.", retryable: false };
  }

  try {
    const response = await fetch(
      `${baseUrl}/investigator/reports/${encodeURIComponent(reportId)}`,
      { cache: "no-store", headers: { Authorization: `Bearer ${accessToken}` } },
    );
    if (!response.ok) {
      if (response.status === 401) {
        return { ok: false, message: "Sesi login tidak valid. Silakan masuk kembali.", retryable: false };
      }
      if (response.status === 403) {
        return { ok: false, message: "Akses ditolak. Halaman ini hanya untuk Investigator.", retryable: false };
      }
      if (response.status === 400) {
        return { ok: false, message: "ID laporan tidak valid.", retryable: false };
      }
      if (response.status === 404) {
        return { ok: false, message: "Laporan tidak ditemukan.", retryable: false };
      }
      return {
        ok: false,
        message: "Server belum dapat memuat detail laporan. Silakan coba lagi nanti.",
        retryable: response.status >= 500 || response.status === 408 || response.status === 429,
      };
    }
    const payload: unknown = await response.json();
    if (
      !isRecord(payload) ||
      payload.success !== true ||
      !isRecord(payload.data) ||
      typeof payload.data.id !== "string" ||
      typeof payload.data.url !== "string" ||
      typeof payload.data.category !== "string" ||
      typeof payload.data.description !== "string" ||
      typeof payload.data.status !== "string" ||
      typeof payload.data.created_at !== "string" ||
      typeof payload.data.updated_at !== "string" ||
      !Array.isArray(payload.data.allowed_transitions)
    ) {
      return { ok: false, message: "Format detail laporan dari backend belum sesuai.", retryable: false };
    }
    if (
      payload.data.review_history_available !== undefined &&
      typeof payload.data.review_history_available !== "boolean"
    ) {
      return { ok: false, message: "Status ketersediaan riwayat review dari backend belum sesuai.", retryable: false };
    }
    const reviewHistoryAvailable = payload.data.review_history_available !== false;
    const allowedTransitions: string[] = [];
    for (const status of payload.data.allowed_transitions) {
      if (typeof status !== "string") {
        return { ok: false, message: "Daftar transisi status dari backend belum sesuai.", retryable: false };
      }
      allowedTransitions.push(status);
    }
    const reviewHistory = parseReviewHistory(payload.data.review_history);
    if (!reviewHistory) {
      return { ok: false, message: "Riwayat peninjauan laporan belum dapat dibaca.", retryable: false };
    }
    return {
      ok: true,
      report: {
        id: payload.data.id,
        url: payload.data.url,
        category: payload.data.category,
        description: payload.data.description,
        status: payload.data.status,
        createdAt: payload.data.created_at,
        updatedAt: payload.data.updated_at,
        allowedTransitions,
        reviewHistory,
        reviewHistoryAvailable,
      },
    };
  } catch {
    return { ok: false, message: "Backend belum dapat dihubungi untuk memuat detail laporan.", retryable: true };
  }
}

export async function updateInvestigatorReportReview(
  accessToken: string,
  reportId: string,
  request: { status: string; notes: string },
): Promise<InvestigatorReviewUpdateResult> {
  const baseUrl = getApiBaseUrl();
  if (!baseUrl) {
    return { ok: false, message: "URL API backend belum dikonfigurasi." };
  }

  try {
    const response = await fetch(
      `${baseUrl}/investigator/reports/${encodeURIComponent(reportId)}/review`,
      {
        method: "PATCH",
        cache: "no-store",
        headers: {
          Authorization: `Bearer ${accessToken}`,
          "Content-Type": "application/json",
        },
        body: JSON.stringify(request),
      },
    );
    if (!response.ok) {
      if (response.status === 401 || response.status === 403) {
        return { ok: false, message: "Akses ditolak. Pastikan akun memiliki role Investigator." };
      }
      if (response.status === 404) {
        return { ok: false, message: "Laporan tidak ditemukan." };
      }
      if (response.status === 409) {
        return { ok: false, message: "Status laporan berubah. Muat ulang halaman sebelum mencoba lagi." };
      }
      if (response.status === 400) {
        return { ok: false, message: "Status, transisi, atau catatan peninjauan tidak valid." };
      }
      return { ok: false, message: "Status belum dapat diperbarui. Silakan coba kembali." };
    }
    const payload: unknown = await response.json();
    if (
      !isRecord(payload) ||
      payload.success !== true ||
      !isRecord(payload.data) ||
      typeof payload.data.id !== "string" ||
      typeof payload.data.report_id !== "string" ||
      typeof payload.data.previous_status !== "string" ||
      typeof payload.data.status !== "string" ||
      typeof payload.data.notes !== "string" ||
      typeof payload.data.created_at !== "string" ||
      typeof payload.data.updated_at !== "string"
    ) {
      return { ok: false, message: "Konfirmasi pembaruan status dari backend belum sesuai." };
    }
    return {
      ok: true,
      review: {
        id: payload.data.id,
        reportId: payload.data.report_id,
        previousStatus: payload.data.previous_status,
        status: payload.data.status,
        notes: payload.data.notes,
        createdAt: payload.data.created_at,
        updatedAt: payload.data.updated_at,
      },
    };
  } catch {
    return { ok: false, message: "Backend belum dapat dihubungi untuk memperbarui status." };
  }
}

export async function getInvestigatorCandidates(
  accessToken: string,
  filter: InvestigatorCandidateFilter,
  signal?: AbortSignal,
): Promise<InvestigatorCandidateListResult> {
  const baseUrl = getApiBaseUrl();
  if (!baseUrl) {
    return { ok: false, message: "URL API backend belum dikonfigurasi." };
  }
  const query = new URLSearchParams({
    page: String(filter.page),
    limit: String(filter.limit),
  });
  if (filter.q) query.set("q", filter.q);
  if (filter.status) query.set("status", filter.status);
  if (filter.category) query.set("category", filter.category);

  try {
    const response = await fetch(`${baseUrl}/investigator/candidates?${query}`, {
      cache: "no-store",
      headers: { Authorization: `Bearer ${accessToken}` },
      signal,
    });
    if (!response.ok) {
      if (response.status === 401) {
        return { ok: false, message: "Sesi login tidak valid. Silakan masuk kembali." };
      }
      if (response.status === 403) {
        return { ok: false, message: "Akses halaman ini hanya tersedia untuk Investigator." };
      }
      if (response.status === 400) {
        return { ok: false, message: "Filter kandidat tidak valid. Periksa kembali pencarian dan filter." };
      }
      return { ok: false, message: "Daftar kandidat website belum dapat dimuat. Silakan coba lagi." };
    }

    const payload: unknown = await response.json();
    if (
      !isRecord(payload) ||
      payload.success !== true ||
      !isRecord(payload.data) ||
      !isRecord(payload.data.pagination)
    ) {
      return { ok: false, message: "Format daftar kandidat dari backend belum sesuai." };
    }
    const items = parseCandidateSummaries(payload.data.items);
    const page = payload.data.pagination.page;
    const limit = payload.data.pagination.limit;
    const total = payload.data.pagination.total;
    const totalPages = payload.data.pagination.total_pages;
    if (
      !items ||
      !isCount(page) ||
      page < 1 ||
      !isCount(limit) ||
      limit < 1 ||
      !isCount(total) ||
      !isCount(totalPages)
    ) {
      return { ok: false, message: "Data pagination kandidat belum lengkap." };
    }
    return {
      ok: true,
      data: { items, pagination: { page, limit, total, totalPages } },
    };
  } catch (error) {
    if (error instanceof DOMException && error.name === "AbortError") {
      return { ok: false, message: "Permintaan daftar kandidat dibatalkan." };
    }
    return { ok: false, message: "Backend belum dapat dihubungi untuk memuat kandidat." };
  }
}

export async function getInvestigatorCandidate(
  accessToken: string,
  domain: string,
  signal?: AbortSignal,
): Promise<InvestigatorCandidateDetailResult> {
  const baseUrl = getApiBaseUrl();
  if (!baseUrl) {
    return { ok: false, message: "URL API backend belum dikonfigurasi." };
  }
  try {
    const response = await fetch(
      `${baseUrl}/investigator/candidates/${encodeURIComponent(domain)}`,
      {
        cache: "no-store",
        headers: { Authorization: `Bearer ${accessToken}` },
        signal,
      },
    );
    if (!response.ok) {
      if (response.status === 401) {
        return { ok: false, message: "Sesi login tidak valid. Silakan masuk kembali." };
      }
      if (response.status === 403) {
        return { ok: false, message: "Akses halaman ini hanya tersedia untuk Investigator." };
      }
      if (response.status === 400) {
        return { ok: false, message: "Domain kandidat tidak valid." };
      }
      if (response.status === 404) {
        return { ok: false, message: "Kandidat website tidak ditemukan." };
      }
      return { ok: false, message: "Detail kandidat belum dapat dimuat. Silakan coba lagi." };
    }

    const payload: unknown = await response.json();
    if (!isRecord(payload) || payload.success !== true || !isRecord(payload.data)) {
      return { ok: false, message: "Format detail kandidat dari backend belum sesuai." };
    }
    const summary = parseCandidateSummary(payload.data);
    const reports = parseReports(payload.data.reports);
    const reviewHistory = parseCandidateReviewHistory(payload.data.review_history);
    if (
      !summary ||
      !reports ||
      typeof payload.data.reports_truncated !== "boolean" ||
      typeof payload.data.review_history_available !== "boolean" ||
      !reviewHistory
    ) {
      return { ok: false, message: "Data detail kandidat dari backend belum lengkap." };
    }
    return {
      ok: true,
      candidate: {
        ...summary,
        reports,
        reportsTruncated: payload.data.reports_truncated,
        reviewHistory,
        reviewHistoryAvailable: payload.data.review_history_available,
      },
    };
  } catch {
    return { ok: false, message: "Backend belum dapat dihubungi untuk memuat detail kandidat." };
  }
}

export async function getInvestigatorReports(
  accessToken: string,
  filter: InvestigatorReportListFilter,
  signal?: AbortSignal,
): Promise<InvestigatorReportListResult> {
  const baseUrl = getApiBaseUrl();
  if (!baseUrl) {
    return { ok: false, message: "URL API backend belum dikonfigurasi." };
  }

  const query = new URLSearchParams({
    page: String(filter.page),
    limit: String(filter.limit),
  });
  if (filter.q) query.set("q", filter.q);
  if (filter.status) query.set("status", filter.status);
  if (filter.category) query.set("category", filter.category);

  try {
    const response = await fetch(`${baseUrl}/investigator/reports?${query}`, {
      cache: "no-store",
      headers: { Authorization: `Bearer ${accessToken}` },
      signal,
    });
    if (!response.ok) {
      if (response.status === 401 || response.status === 403) {
        return { ok: false, message: "Akses ditolak. Pastikan akun memiliki role Investigator." };
      }
      if (response.status === 400) {
        return { ok: false, message: "Filter laporan tidak valid. Periksa kembali pencarian dan filter." };
      }
      if (response.status === 404) {
        return {
          ok: false,
          message: "Endpoint daftar laporan belum tersedia pada backend aktif. Restart atau deploy backend terbaru.",
        };
      }
      return { ok: false, message: "Daftar laporan belum dapat dimuat. Silakan coba lagi nanti." };
    }

    const payload: unknown = await response.json();
    if (
      !isRecord(payload) ||
      payload.success !== true ||
      !isRecord(payload.data) ||
      !isRecord(payload.data.pagination)
    ) {
      return { ok: false, message: "Format daftar laporan dari backend belum sesuai." };
    }
    const items = parseReports(payload.data.items);
    const page = payload.data.pagination.page;
    const limit = payload.data.pagination.limit;
    const total = payload.data.pagination.total;
    const totalPages = payload.data.pagination.total_pages;
    if (
      !items ||
      !isCount(page) ||
      page < 1 ||
      !isCount(limit) ||
      limit < 1 ||
      !isCount(total) ||
      !isCount(totalPages)
    ) {
      return { ok: false, message: "Data pagination laporan belum lengkap." };
    }
    return {
      ok: true,
      data: {
        items,
        pagination: { page, limit, total, totalPages },
      },
    };
  } catch (error) {
    if (error instanceof DOMException && error.name === "AbortError") {
      return { ok: false, message: "Permintaan daftar laporan dibatalkan." };
    }
    return { ok: false, message: "Backend belum dapat dihubungi untuk memuat daftar laporan." };
  }
}

export type VirusTotalAnalysisStats = {
  malicious: number;
  suspicious: number;
  harmless: number;
  undetected: number;
  timeout: number;
};

export type VirusTotalCheckResult = {
  domain: string;
  found: boolean;
  reputation: number | null;
  stats: VirusTotalAnalysisStats | null;
  lastAnalysisDate: string | null;
  registrar?: string;
};

export type VirusTotalCheckOutcome =
  | { ok: true; data: VirusTotalCheckResult }
  | { ok: false; message: string; retryable: boolean };

export async function checkInvestigatorVirusTotal(
  accessToken: string,
  domain: string,
  signal?: AbortSignal,
): Promise<VirusTotalCheckOutcome> {
  const baseUrl = getApiBaseUrl();
  if (!baseUrl) {
    return { ok: false, message: "URL API backend belum dikonfigurasi.", retryable: false };
  }

  try {
    const response = await fetch(`${baseUrl}/investigator/virustotal/check`, {
      method: "POST",
      cache: "no-store",
      headers: {
        Authorization: `Bearer ${accessToken}`,
        "Content-Type": "application/json",
      },
      body: JSON.stringify({ domain }),
      signal,
    });

    if (!response.ok) {
      if (response.status === 400) {
        return {
          ok: false,
          message: "Domain tidak valid. Pastikan format nama domain benar (contoh: example.com).",
          retryable: false,
        };
      }
      if (response.status === 401) {
        return {
          ok: false,
          message: "Sesi login tidak valid. Silakan masuk kembali.",
          retryable: false,
        };
      }
      if (response.status === 403) {
        return {
          ok: false,
          message: "Akses ditolak. Fitur ini hanya tersedia untuk Investigator.",
          retryable: false,
        };
      }
      if (response.status === 404) {
        return {
          ok: false,
          message: "Laporan domain tidak ditemukan pada VirusTotal.",
          retryable: false,
        };
      }
      if (response.status === 429) {
        return {
          ok: false,
          message: "Batas permintaan VirusTotal tercapai. Silakan coba beberapa saat lagi.",
          retryable: true,
        };
      }
      if (response.status === 504) {
        return {
          ok: false,
          message: "Permintaan ke VirusTotal melebihi batas waktu. Silakan coba lagi.",
          retryable: true,
        };
      }
      if (response.status === 503) {
        return {
          ok: false,
          message: "Layanan VirusTotal sedang tidak tersedia. Silakan coba lagi nanti.",
          retryable: true,
        };
      }
      return {
        ok: false,
        message: "Pemeriksaan VirusTotal belum dapat diproses. Silakan coba lagi.",
        retryable: true,
      };
    }

    const payload: unknown = await response.json();
    if (!isRecord(payload) || payload.success !== true || !isRecord(payload.data)) {
      return {
        ok: false,
        message: "Format hasil VirusTotal dari backend belum sesuai.",
        retryable: true,
      };
    }

    const data = payload.data;
    const rawStats = isRecord(data.last_analysis_stats) ? data.last_analysis_stats : null;
    const stats: VirusTotalAnalysisStats | null =
      rawStats &&
      isCount(rawStats.malicious) &&
      isCount(rawStats.suspicious) &&
      isCount(rawStats.harmless) &&
      isCount(rawStats.undetected) &&
      isCount(rawStats.timeout)
        ? {
            malicious: rawStats.malicious,
            suspicious: rawStats.suspicious,
            harmless: rawStats.harmless,
            undetected: rawStats.undetected,
            timeout: rawStats.timeout,
          }
        : null;

    return {
      ok: true,
      data: {
        domain: typeof data.domain === "string" && data.domain ? data.domain : domain,
        found: data.found === true,
        reputation: typeof data.reputation === "number" ? data.reputation : null,
        stats,
        lastAnalysisDate:
          typeof data.last_analysis_date === "string" ? data.last_analysis_date : null,
        registrar: typeof data.registrar === "string" ? data.registrar : undefined,
      },
    };
  } catch (error) {
    if (error instanceof DOMException && error.name === "AbortError") {
      return { ok: false, message: "Permintaan pemeriksaan VirusTotal dibatalkan.", retryable: true };
    }
    return {
      ok: false,
      message: "Backend belum dapat dihubungi untuk memeriksa domain.",
      retryable: true,
    };
  }
}
