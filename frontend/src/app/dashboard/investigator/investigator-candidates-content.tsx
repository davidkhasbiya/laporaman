"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import {
  AlertCircle,
  ChevronLeft,
  ChevronRight,
  Clock3,
  LoaderCircle,
  RotateCcw,
  Search,
  ShieldAlert,
} from "lucide-react";
import {
  getInvestigatorCandidates,
  type InvestigatorCandidatePage,
} from "../../../lib/api/investigator-dashboard";
import { createClient } from "../../../lib/supabase/client";

const pageLimit = 20;

const reportStatuses = [
  ["pending_review", "Menunggu Pemeriksaan"],
  ["under_review", "Sedang Ditinjau"],
  ["internally_verified", "Terverifikasi Internal"],
  ["need_more_information", "Perlu Informasi Tambahan"],
  ["duplicate", "Duplikat"],
  ["completed", "Selesai Ditinjau"],
] as const;

const reportCategories = [
  ["online_gambling", "Judi Online"],
  ["phishing", "Phishing"],
  ["digital_fraud", "Penipuan Digital"],
  ["other", "Lainnya"],
] as const;

const categoryLabels = Object.fromEntries(reportCategories);
const statusLabels = Object.fromEntries(reportStatuses);

function formatDate(value: string) {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "Tanggal tidak tersedia";
  return new Intl.DateTimeFormat("id-ID", {
    dateStyle: "medium",
    timeStyle: "short",
  }).format(date);
}

function statusClassName(status: string) {
  if (status === "internally_verified" || status === "completed") return "is-complete";
  if (status === "under_review") return "is-in-progress";
  if (status === "need_more_information" || status === "duplicate") return "is-attention";
  return "is-pending";
}

export default function InvestigatorCandidatesContent() {
  const [searchInput, setSearchInput] = useState("");
  const [query, setQuery] = useState("");
  const [status, setStatus] = useState("");
  const [category, setCategory] = useState("");
  const [page, setPage] = useState(1);
  const [retry, setRetry] = useState(0);
  const [data, setData] = useState<InvestigatorCandidatePage | null>(null);
  const [error, setError] = useState("");
  const [isLoading, setIsLoading] = useState(true);

  useEffect(() => {
    const timer = window.setTimeout(() => {
      setQuery(searchInput.trim());
      setPage(1);
    }, 300);
    return () => window.clearTimeout(timer);
  }, [searchInput]);

  useEffect(() => {
    const controller = new AbortController();
    let active = true;

    async function loadCandidates() {
      setIsLoading(true);
      setError("");
      setData(null);
      try {
        const { data: sessionData, error: sessionError } = await createClient().auth.getSession();
        const accessToken = sessionData.session?.access_token;
        if (sessionError || !accessToken) {
          throw new Error("Sesi akun tidak tersedia. Silakan masuk kembali.");
        }
        const result = await getInvestigatorCandidates(
          accessToken,
          { q: query, status, category, page, limit: pageLimit },
          controller.signal,
        );
        if (!active || controller.signal.aborted) return;
        if (!result.ok) throw new Error(result.message);
        setData(result.data);
      } catch (loadError) {
        if (active && !controller.signal.aborted) {
          setError(loadError instanceof Error ? loadError.message : "Daftar kandidat belum dapat dimuat.");
        }
      } finally {
        if (active && !controller.signal.aborted) setIsLoading(false);
      }
    }

    void loadCandidates();
    return () => {
      active = false;
      controller.abort();
    };
  }, [query, status, category, page, retry]);

  const hasFilters = Boolean(searchInput || status || category);
  const totalPages = data?.pagination.totalPages ?? 0;
  const firstItem = data && data.pagination.total > 0
    ? (data.pagination.page - 1) * data.pagination.limit + 1
    : 0;
  const lastItem = data && data.pagination.total > 0
    ? Math.min(data.pagination.page * data.pagination.limit, data.pagination.total)
    : 0;

  function resetFilters() {
    setSearchInput("");
    setQuery("");
    setStatus("");
    setCategory("");
    setPage(1);
  }

  return (
    <>
      <header className="dashboard-heading">
        <p className="eyebrow">INVESTIGASI</p>
        <h1>Kandidat Website</h1>
        <p>Domain unik yang muncul dalam laporan masyarakat. Jumlah laporan bukan kesimpulan bahwa website berbahaya.</p>
      </header>

      <section className="investigator-list-summary" aria-label="Ringkasan kandidat website">
        <span className="investigator-stat-icon is-blue"><ShieldAlert size={19} /></span>
        <div>
          <strong>{isLoading || error ? "—" : data?.pagination.total ?? 0}</strong>
          <span>{hasFilters ? "domain sesuai filter" : "domain kandidat"}</span>
        </div>
        {data && (
          <small>
            Menampilkan {firstItem}–{lastItem} dari {data.pagination.total}
          </small>
        )}
      </section>

      <section className="investigator-list-filters" aria-label="Pencarian dan filter kandidat">
        <label className="investigator-list-search">
          <span className="sr-only">Cari domain</span>
          <Search size={18} aria-hidden="true" />
          <input
            autoComplete="off"
            onChange={(event) => setSearchInput(event.target.value)}
            placeholder="Cari domain"
            type="search"
            value={searchInput}
          />
        </label>
        <label className="investigator-list-select">
          <span className="sr-only">Filter status laporan</span>
          <select
            onChange={(event) => {
              setStatus(event.target.value);
              setPage(1);
            }}
            value={status}
          >
            <option value="">Semua status</option>
            {reportStatuses.map(([value, label]) => <option key={value} value={value}>{label}</option>)}
          </select>
        </label>
        <label className="investigator-list-select">
          <span className="sr-only">Filter kategori laporan</span>
          <select
            onChange={(event) => {
              setCategory(event.target.value);
              setPage(1);
            }}
            value={category}
          >
            <option value="">Semua kategori</option>
            {reportCategories.map(([value, label]) => <option key={value} value={value}>{label}</option>)}
          </select>
        </label>
        {hasFilters && (
          <button className="investigator-list-reset" onClick={resetFilters} type="button">
            <RotateCcw size={15} /> Reset filter
          </button>
        )}
      </section>

      {isLoading ? (
        <div className="investigator-list-loading" role="status">
          <LoaderCircle className="loading-icon" size={20} /> Memuat kandidat website...
        </div>
      ) : error ? (
        <div className="investigator-data-error" role="alert">
          <AlertCircle size={18} />
          <div>
            <strong>Daftar kandidat belum tersedia</strong>
            <p>{error}</p>
            <button
              className="investigator-retry-button"
              onClick={() => setRetry((value) => value + 1)}
              type="button"
            >
              <RotateCcw size={15} /> Coba lagi
            </button>
          </div>
        </div>
      ) : data && data.items.length > 0 ? (
        <>
          <ul className="investigator-candidate-list">
            {data.items.map((candidate) => (
              <li className="investigator-candidate-row" key={candidate.domain}>
                <div className="investigator-candidate-main">
                  <Link
                    className="investigator-candidate-domain"
                    href={`/dashboard/investigator/kandidat/${encodeURIComponent(candidate.domain)}`}
                  >
                    {candidate.domain}
                  </Link>
                  <span>{candidate.reportCount} laporan · Terbaru {formatDate(candidate.latestReportAt)}</span>
                </div>
                <div className="investigator-candidate-metrics">
                  <span>{candidate.verifiedReportCount} terverifikasi internal</span>
                  <span>{candidate.unverifiedReportCount} belum terverifikasi</span>
                </div>
                <div className="investigator-candidate-tags" aria-label="Ringkasan kategori dan status">
                  {candidate.categories.map(({ category: key, count }) => (
                    <span className="investigator-candidate-tag" key={key}>
                      {categoryLabels[key] ?? "Lainnya"} · {count}
                    </span>
                  ))}
                  {candidate.statusCounts.map(({ status: key, count }) => (
                    <span
                      className={`investigator-report-status ${statusClassName(key)}`}
                      key={key}
                    >
                      {statusLabels[key] ?? key} · {count}
                    </span>
                  ))}
                </div>
                <Link
                  className="investigator-candidate-link"
                  href={`/dashboard/investigator/kandidat/${encodeURIComponent(candidate.domain)}`}
                >
                  Tinjau <ChevronRight size={16} />
                </Link>
              </li>
            ))}
          </ul>
          <nav className="investigator-pagination" aria-label="Halaman daftar kandidat">
            <span>Halaman {data.pagination.page} dari {totalPages}</span>
            <div>
              <button
                aria-label="Halaman sebelumnya"
                disabled={page <= 1}
                onClick={() => setPage((value) => Math.max(1, value - 1))}
                type="button"
              >
                <ChevronLeft size={17} /> Sebelumnya
              </button>
              <button
                aria-label="Halaman berikutnya"
                disabled={page >= totalPages}
                onClick={() => setPage((value) => value + 1)}
                type="button"
              >
                Berikutnya <ChevronRight size={17} />
              </button>
            </div>
          </nav>
        </>
      ) : (
        <div className="investigator-empty-workspace" role="status">
          <span className="investigator-empty-icon"><Clock3 size={19} /></span>
          <div>
            <strong>{hasFilters ? "Kandidat tidak ditemukan" : "Belum ada kandidat website"}</strong>
            <p>
              {hasFilters
                ? "Coba ubah pencarian atau reset filter untuk melihat domain lainnya."
                : "Domain dari laporan masyarakat akan tampil di halaman ini."}
            </p>
          </div>
        </div>
      )}
    </>
  );
}
