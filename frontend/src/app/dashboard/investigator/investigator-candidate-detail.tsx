"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import {
  AlertCircle,
  ArrowLeft,
  LoaderCircle,
  RotateCcw,
  ShieldCheck,
} from "lucide-react";
import {
  getInvestigatorCandidate,
  type InvestigatorWebsiteCandidateDetail as CandidateDetail,
} from "../../../lib/api/investigator-dashboard";
import { createClient } from "../../../lib/supabase/client";
import InvestigatorReportList from "./investigator-report-list";
import InvestigatorVirusTotalPanel from "./investigator-virustotal-panel";

const categoryLabels: Record<string, string> = {
  online_gambling: "Judi Online",
  phishing: "Phishing",
  digital_fraud: "Penipuan Digital",
  other: "Lainnya",
};

const statusLabels: Record<string, string> = {
  pending_review: "Menunggu Pemeriksaan",
  under_review: "Sedang Ditinjau",
  internally_verified: "Terverifikasi Internal",
  need_more_information: "Perlu Informasi Tambahan",
  duplicate: "Duplikat",
  completed: "Selesai Ditinjau",
};

function formatDate(value: string) {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "Tanggal tidak tersedia";
  return new Intl.DateTimeFormat("id-ID", {
    dateStyle: "medium",
    timeStyle: "short",
  }).format(date);
}

export default function InvestigatorCandidateDetail({ domain }: { domain: string }) {
  const [candidate, setCandidate] = useState<CandidateDetail | null>(null);
  const [error, setError] = useState("");
  const [isLoading, setIsLoading] = useState(true);
  const [retry, setRetry] = useState(0);

  useEffect(() => {
    const controller = new AbortController();
    let active = true;

    async function loadCandidate() {
      setIsLoading(true);
      setError("");
      setCandidate(null);
      try {
        const { data: sessionData, error: sessionError } = await createClient().auth.getSession();
        const accessToken = sessionData.session?.access_token;
        if (sessionError || !accessToken) {
          throw new Error("Sesi akun tidak tersedia. Silakan masuk kembali.");
        }
        const result = await getInvestigatorCandidate(accessToken, domain, controller.signal);
        if (!active || controller.signal.aborted) return;
        if (!result.ok) throw new Error(result.message);
        setCandidate(result.candidate);
      } catch (loadError) {
        if (active && !controller.signal.aborted) {
          setError(loadError instanceof Error ? loadError.message : "Detail kandidat belum dapat dimuat.");
        }
      } finally {
        if (active && !controller.signal.aborted) setIsLoading(false);
      }
    }

    void loadCandidate();
    return () => {
      active = false;
      controller.abort();
    };
  }, [domain, retry]);

  return (
    <>
      <div className="investigator-detail-back">
        <Link href="/dashboard/investigator/kandidat">
          <ArrowLeft size={16} /> Kembali ke Kandidat Website
        </Link>
      </div>
      <header className="dashboard-heading">
        <p className="eyebrow">KANDIDAT WEBSITE</p>
        <h1>{domain}</h1>
        <p>Ringkasan laporan yang mengarah ke domain ini. Status laporan bukan kesimpulan bahwa website berbahaya.</p>
      </header>

      {isLoading ? (
        <div className="investigator-list-loading" role="status">
          <LoaderCircle className="loading-icon" size={20} /> Memuat detail kandidat...
        </div>
      ) : error ? (
        <div className="investigator-data-error" role="alert">
          <AlertCircle size={18} />
          <div>
            <strong>Detail kandidat belum tersedia</strong>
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
      ) : candidate ? (
        <>
          <section className="investigator-candidate-detail-summary" aria-label="Ringkasan kandidat">
            <article>
              <span>Total laporan</span>
              <strong>{candidate.reportCount}</strong>
            </article>
            <article>
              <span>Terverifikasi internal</span>
              <strong>{candidate.verifiedReportCount}</strong>
            </article>
            <article>
              <span>Belum terverifikasi internal</span>
              <strong>{candidate.unverifiedReportCount}</strong>
            </article>
            <article>
              <span>Laporan terbaru</span>
              <strong className="investigator-candidate-date">{formatDate(candidate.latestReportAt)}</strong>
            </article>
          </section>

          <section className="investigator-dashboard-section">
            <div className="investigator-section-heading">
              <div>
                <h2>Ringkasan laporan</h2>
                <p>Pengelompokan berdasarkan hostname yang cocok secara persis.</p>
              </div>
            </div>
            <div className="investigator-candidate-breakdown">
              <div>
                <h3>Kategori</h3>
                <ul>
                  {candidate.categories.map(({ category, count }) => (
                    <li key={category}><span>{categoryLabels[category] ?? category}</span><strong>{count}</strong></li>
                  ))}
                </ul>
              </div>
              <div>
                <h3>Status laporan</h3>
                <ul>
                  {candidate.statusCounts.map(({ status, count }) => (
                    <li key={status}><span>{statusLabels[status] ?? status}</span><strong>{count}</strong></li>
                  ))}
                </ul>
              </div>
            </div>
          </section>

          <section className="investigator-dashboard-section">
            <div className="investigator-section-heading">
              <div>
                <h2>Laporan terkait</h2>
                <p>Setiap laporan dapat dibuka untuk melihat detail investigasi.</p>
              </div>
            </div>
            <InvestigatorReportList
              emptyDescription="Belum ada laporan yang terkait dengan domain ini."
              emptyTitle="Laporan tidak tersedia"
              reports={candidate.reports}
            />
            {candidate.reportsTruncated && (
              <p className="investigator-candidate-note">
                Daftar dibatasi pada 100 laporan terbaru. Ringkasan di atas menghitung seluruh laporan domain ini.
              </p>
            )}
          </section>

          <InvestigatorVirusTotalPanel initialDomain={candidate.domain} />

          <section className="investigator-dashboard-section">
            <div className="investigator-section-heading">
              <div>
                <h2>Riwayat peninjauan</h2>
                <p>Catatan internal perubahan status pada laporan terkait.</p>
              </div>
            </div>
            {!candidate.reviewHistoryAvailable ? (
              <div className="investigator-empty-workspace" role="status">
                <span className="investigator-empty-icon"><ShieldCheck size={19} /></span>
                <div>
                  <strong>Riwayat belum tersedia</strong>
                  <p>Skema penyimpanan riwayat review belum tersedia di backend. Detail kandidat dan laporan tetap dapat digunakan.</p>
                </div>
              </div>
            ) : candidate.reviewHistory.length > 0 ? (
              <ol className="investigator-candidate-history">
                {candidate.reviewHistory.map((event) => (
                  <li key={event.id}>
                    <div className="investigator-candidate-history-heading">
                      <strong>{statusLabels[event.previousStatus] ?? event.previousStatus} → {statusLabels[event.status] ?? event.status}</strong>
                      <time dateTime={event.createdAt}>{formatDate(event.createdAt)}</time>
                    </div>
                    <p>{event.notes}</p>
                    <Link href={`/dashboard/investigator/laporan/${encodeURIComponent(event.reportId)}`}>
                      Buka laporan terkait
                    </Link>
                  </li>
                ))}
              </ol>
            ) : (
              <div className="investigator-empty-workspace" role="status">
                <span className="investigator-empty-icon"><ShieldCheck size={19} /></span>
                <div><strong>Belum ada riwayat peninjauan</strong><p>Riwayat perubahan status untuk laporan domain ini akan tampil di sini.</p></div>
              </div>
            )}
          </section>
        </>
      ) : null}
    </>
  );
}
