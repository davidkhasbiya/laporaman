"use client";

import { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import {
  AlertCircle,
  ArrowLeft,
  ArrowRight,
  FileText,
  LoaderCircle,
  RefreshCw,
  Search,
} from "lucide-react";
import {
  getCommunityReportDetail,
  getCommunityReportsPage,
  type CommunityReport,
  type CommunityReportDetail,
  type CommunityReportPage,
  type CommunityReportStatus,
} from "@/lib/api/community-reports";
import { createClient } from "@/lib/supabase/client";

const pageSize = 10;

const statusLabels: Record<CommunityReportStatus, string> = {
  pending_review: "Menunggu Pemeriksaan",
  under_review: "Sedang Ditinjau",
  internally_verified: "Terverifikasi Internal",
  need_more_information: "Perlu Informasi Tambahan",
  duplicate: "Duplikat",
  completed: "Selesai Ditinjau",
};

const categoryLabels: Record<string, string> = {
  online_gambling: "Judi Online",
  phishing: "Phishing",
  digital_fraud: "Penipuan Digital",
  other: "Lainnya",
};

function getDomain(url: string) {
  try {
    return new URL(url).hostname || url;
  } catch {
    return url;
  }
}

function formatDate(value: string) {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "Tanggal tidak tersedia";
  return new Intl.DateTimeFormat("id-ID", {
    dateStyle: "medium",
    timeStyle: "short",
  }).format(date);
}

function statusStyle(status: string) {
  switch (status) {
    case "internally_verified":
    case "completed":
      return "is-complete";
    case "under_review":
      return "is-in-progress";
    case "need_more_information":
    case "duplicate":
      return "is-attention";
    default:
      return "is-pending";
  }
}

function reportSearchTerm(value: string): string {
  const trimmed = value.trim();
  if (!trimmed) return "";
  try {
    const url = /^https?:\/\//i.test(trimmed) ? trimmed : `https://${trimmed}`;
    return new URL(url).hostname;
  } catch {
    return trimmed;
  }
}

function ReportSummaryCard({
  label,
  value,
  color,
}: {
  label: string;
  value: number | null;
  color: string;
}) {
  return (
    <article className="my-reports-summary-card">
      <span className={`my-reports-summary-mark ${color}`} aria-hidden="true" />
      <p>{label}</p>
      <strong>{value === null ? "—" : value}</strong>
    </article>
  );
}

function ReportListRow({ report }: { report: CommunityReport }) {
  return (
    <li className="my-reports-row">
      <span className="my-reports-row-icon"><FileText size={18} /></span>
      <div className="my-reports-row-main">
        <strong>{getDomain(report.url)}</strong>
        <span>
          {categoryLabels[report.category] ?? "Lainnya"}
          <span aria-hidden="true"> · </span>
          <time dateTime={report.createdAt}>{formatDate(report.createdAt)}</time>
        </span>
      </div>
      <span className={`my-reports-status ${statusStyle(report.status)}`}>
        {statusLabels[report.status]}
      </span>
      <Link
        className="my-reports-detail-link"
        href={`/dashboard/masyarakat/laporan/${encodeURIComponent(report.id)}`}
      >
        Lihat Detail <ArrowRight size={15} />
      </Link>
    </li>
  );
}

type SummaryCounts = {
  total: number;
  pending: number;
  reviewing: number;
  reviewed: number;
  needInformation: number;
};

export function CommunityReportsPage() {
  const [pageData, setPageData] = useState<CommunityReportPage | null>(null);
  const [summary, setSummary] = useState<SummaryCounts | null>(null);
  const [summaryError, setSummaryError] = useState("");
  const [status, setStatus] = useState("");
  const [search, setSearch] = useState("");
  const [debouncedSearch, setDebouncedSearch] = useState("");
  const [page, setPage] = useState(1);
  const [error, setError] = useState("");
  const [isLoading, setIsLoading] = useState(true);
  const [retry, setRetry] = useState(0);

  useEffect(() => {
    const timer = window.setTimeout(() => setDebouncedSearch(reportSearchTerm(search)), 250);
    return () => window.clearTimeout(timer);
  }, [search]);

  const loadSummary = useCallback(async (accessToken: string) => {
    const statuses: CommunityReportStatus[] = [
      "pending_review",
      "under_review",
      "internally_verified",
      "need_more_information",
      "duplicate",
      "completed",
    ];
    const [allResult, ...statusResults] = await Promise.all([
      getCommunityReportsPage(accessToken, { page: 1, limit: 1 }),
      ...statuses.map((item) =>
        getCommunityReportsPage(accessToken, { page: 1, limit: 1, status: item }),
      ),
    ]);
    const failed = [allResult, ...statusResults].find((result) => !result.ok);
    if (failed && !failed.ok) throw new Error(failed.message);
    if (!allResult.ok || statusResults.some((result) => !result.ok)) {
      throw new Error("Ringkasan laporan belum dapat dimuat. Silakan coba lagi.");
    }
    const counts = statusResults.map((result) => result.ok ? result.data.pagination.total : 0);
    return {
      total: allResult.data.pagination.total,
      pending: counts[0],
      reviewing: counts[1],
      reviewed: counts[2] + counts[4] + counts[5],
      needInformation: counts[3],
    };
  }, []);

  useEffect(() => {
    let active = true;
    async function load() {
      setSummaryError("");
      try {
        const { data, error: sessionError } = await createClient().auth.getSession();
        const accessToken = data.session?.access_token;
        if (sessionError || !accessToken) {
          throw new Error("Sesi akun tidak tersedia. Silakan masuk kembali.");
        }
        const counts = await loadSummary(accessToken);
        if (active) setSummary(counts);
      } catch (loadError) {
        if (active) {
          setSummaryError(loadError instanceof Error ? loadError.message : "Ringkasan laporan belum dapat dimuat.");
        }
      }
    }
    void load();
    return () => {
      active = false;
    };
  }, [loadSummary, retry]);

  useEffect(() => {
    let active = true;
    async function load() {
      setIsLoading(true);
      setError("");
      try {
        const supabase = createClient();
        const { data, error: sessionError } = await supabase.auth.getSession();
        const accessToken = data.session?.access_token;
        if (sessionError || !accessToken) {
          throw new Error("Sesi akun tidak tersedia. Silakan masuk kembali.");
        }
        const result = await getCommunityReportsPage(accessToken, {
          page,
          limit: pageSize,
          status: status || undefined,
          search: debouncedSearch || undefined,
        });
        if (!active) return;
        if (!result.ok) throw new Error(result.message);
        setPageData(result.data);
      } catch (loadError) {
        if (!active) return;
        setError(loadError instanceof Error ? loadError.message : "Laporan belum dapat dimuat. Silakan coba lagi.");
      } finally {
        if (active) setIsLoading(false);
      }
    }
    void load();
    return () => {
      active = false;
    };
  }, [debouncedSearch, page, retry, status]);

  const totalPages = pageData ? Math.max(1, Math.ceil(pageData.pagination.total / pageSize)) : 1;

  return (
    <>
      <header className="dashboard-heading">
        <p className="eyebrow">AKTIVITAS AKUN</p>
        <h1>Laporan Saya</h1>
        <p>Pantau laporan yang kamu kirim menggunakan akun ini. Laporan anonim tidak ditampilkan di halaman ini.</p>
      </header>

      <section className="my-reports-summary" aria-label="Ringkasan laporan">
        <ReportSummaryCard color="summary-blue" label="Total laporan" value={summary?.total ?? null} />
        <ReportSummaryCard color="summary-amber" label="Menunggu pemeriksaan" value={summary?.pending ?? null} />
        <ReportSummaryCard color="summary-violet" label="Sedang ditinjau" value={summary?.reviewing ?? null} />
        <ReportSummaryCard color="summary-green" label="Selesai ditinjau" value={summary?.reviewed ?? null} />
        <ReportSummaryCard color="summary-orange" label="Perlu informasi tambahan" value={summary?.needInformation ?? null} />
      </section>
      {summaryError && (
        <p className="my-reports-summary-error" role="status">
          {summaryError}{" "}
          <button onClick={() => setRetry((value) => value + 1)} type="button">Coba muat ulang</button>
        </p>
      )}

      <section className="my-reports-section" aria-labelledby="my-reports-heading">
        <div className="my-reports-section-heading">
          <div>
            <h2 id="my-reports-heading">Daftar laporan</h2>
            <p>Status selesai bukan jaminan bahwa website aman.</p>
          </div>
        </div>
        <div className="my-reports-filters">
          <label className="my-reports-search">
            <Search size={17} aria-hidden="true" />
            <span className="sr-only">Cari berdasarkan URL atau domain</span>
            <input
              onChange={(event) => {
                setSearch(event.target.value);
                setPage(1);
              }}
              placeholder="Cari URL atau domain"
              type="search"
              value={search}
            />
          </label>
          <label className="my-reports-status-filter">
            <span className="sr-only">Filter status</span>
            <select
              onChange={(event) => {
                setStatus(event.target.value);
                setPage(1);
              }}
              value={status}
            >
              <option value="">Semua status</option>
              {Object.entries(statusLabels).map(([value, label]) => (
                <option key={value} value={value}>{label}</option>
              ))}
            </select>
          </label>
        </div>

        {isLoading ? (
          <div className="my-reports-state" role="status">
            <LoaderCircle className="loading-icon" size={21} />
            <span>Memuat laporan...</span>
          </div>
        ) : error ? (
          <div className="my-reports-state is-error" role="alert">
            <AlertCircle size={21} />
            <div>
              <strong>Laporan belum dapat dimuat</strong>
              <p>{error}</p>
              <button className="my-reports-retry" onClick={() => setRetry((value) => value + 1)} type="button">
                <RefreshCw size={15} /> Coba lagi
              </button>
            </div>
          </div>
        ) : !pageData?.items.length ? (
          <div className="my-reports-state is-empty">
            <FileText size={23} />
            <div>
              <strong>{search || status ? "Tidak ada laporan yang cocok" : "Belum ada laporan dari akunmu"}</strong>
              <p>{search || status ? "Coba ubah pencarian atau filter status." : "Laporan yang dikirim menggunakan akun ini akan muncul di sini."}</p>
              {!search && !status && (
                <Link className="button button-primary" href="/dashboard/masyarakat/laporkan">Buat laporan</Link>
              )}
            </div>
          </div>
        ) : (
          <>
            <ul className="my-reports-list">
              {pageData.items.map((report) => <ReportListRow key={report.id} report={report} />)}
            </ul>
            <nav className="my-reports-pagination" aria-label="Halaman daftar laporan">
              <span>
                Menampilkan {(page - 1) * pageSize + 1}–{Math.min(page * pageSize, pageData.pagination.total)} dari {pageData.pagination.total}
              </span>
              <div>
                <button disabled={page <= 1} onClick={() => setPage((value) => value - 1)} type="button">Sebelumnya</button>
                <span>Halaman {page} dari {totalPages}</span>
                <button disabled={page >= totalPages} onClick={() => setPage((value) => value + 1)} type="button">Berikutnya</button>
              </div>
            </nav>
          </>
        )}
      </section>
    </>
  );
}

const statusDescriptions: Record<CommunityReportStatus, string> = {
  pending_review: "Laporan menunggu pemeriksaan awal oleh tim LaporAman.",
  under_review: "Laporan sedang ditinjau lebih lanjut oleh tim LaporAman.",
  internally_verified: "Informasi laporan telah diverifikasi secara internal. Ini bukan keputusan hukum.",
  need_more_information: "Tim membutuhkan informasi tambahan sebelum peninjauan dapat dilanjutkan.",
  duplicate: "Laporan ditandai sebagai duplikat setelah peninjauan internal.",
  completed: "Peninjauan internal telah selesai. Status ini bukan jaminan bahwa website aman.",
};

export function CommunityReportDetailPage({ reportId }: { reportId: string }) {
  const [report, setReport] = useState<CommunityReportDetail | null>(null);
  const [error, setError] = useState("");
  const [isLoading, setIsLoading] = useState(true);
  const [retry, setRetry] = useState(0);

  useEffect(() => {
    let active = true;
    async function load() {
      setIsLoading(true);
      setError("");
      try {
        const { data, error: sessionError } = await createClient().auth.getSession();
        const accessToken = data.session?.access_token;
        if (sessionError || !accessToken) {
          throw new Error("Sesi akun tidak tersedia. Silakan masuk kembali.");
        }
        const result = await getCommunityReportDetail(accessToken, reportId);
        if (!result.ok) throw new Error(result.message);
        if (active) setReport(result.data);
      } catch (loadError) {
        if (active) {
          setError(loadError instanceof Error ? loadError.message : "Detail laporan belum dapat dimuat.");
        }
      } finally {
        if (active) setIsLoading(false);
      }
    }
    void load();
    return () => {
      active = false;
    };
  }, [reportId, retry]);

  return (
    <>
      <header className="dashboard-heading">
        <p className="eyebrow">DETAIL LAPORAN</p>
        <h1>Detail Laporan</h1>
        <p>Informasi laporan yang dikirim menggunakan akunmu.</p>
      </header>
      <Link className="my-report-back-link" href="/dashboard/masyarakat/laporan">
        <ArrowLeft size={17} /> Kembali ke Laporan Saya
      </Link>
      {isLoading ? (
        <div className="my-reports-state" role="status">
          <LoaderCircle className="loading-icon" size={21} /> Memuat detail laporan...
        </div>
      ) : error ? (
        <div className="my-reports-state is-error" role="alert">
          <AlertCircle size={21} />
          <div>
            <strong>Detail laporan tidak tersedia</strong>
            <p>{error}</p>
            <button className="my-reports-retry" onClick={() => setRetry((value) => value + 1)} type="button">
              <RefreshCw size={15} /> Coba lagi
            </button>
          </div>
        </div>
      ) : report ? (
        <article className="my-report-detail-card">
          <div className="my-report-detail-heading">
            <div>
              <p className="eyebrow">NOMOR LAPORAN</p>
              <h2>{report.id}</h2>
            </div>
            <span className={`my-reports-status ${statusStyle(report.status)}`}>{statusLabels[report.status]}</span>
          </div>
          <dl className="my-report-detail-list">
            <div><dt>Website</dt><dd>{report.url}</dd></div>
            <div><dt>Kategori</dt><dd>{categoryLabels[report.category] ?? "Lainnya"}</dd></div>
            <div><dt>Tanggal pengiriman</dt><dd>{formatDate(report.createdAt)}</dd></div>
            <div><dt>Deskripsi atau kronologi</dt><dd className="my-report-description">{report.description || "Deskripsi tidak tersedia."}</dd></div>
          </dl>
          <section className="my-report-current-status" aria-labelledby="my-report-status-heading">
            <h3 id="my-report-status-heading">Status terbaru</h3>
            <strong>{statusLabels[report.status]}</strong>
            <p>{statusDescriptions[report.status]}</p>
          </section>
          <section className="my-report-history-note" aria-labelledby="my-report-history-heading">
            <h3 id="my-report-history-heading">Perkembangan peninjauan</h3>
            <p>Riwayat perubahan status belum tersedia. Informasi di atas menunjukkan status terbaru yang tercatat.</p>
          </section>
        </article>
      ) : null}
    </>
  );
}
