"use client";

import { type FormEvent, useCallback, useEffect, useState } from "react";
import Link from "next/link";
import {
  AlertCircle,
  ArrowLeft,
  CheckCircle2,
  ClipboardCheck,
  Clock3,
  LoaderCircle,
  RefreshCw,
  ShieldCheck,
} from "lucide-react";
import {
  getInvestigatorReportDetail,
  updateInvestigatorReportReview,
  type InvestigatorReportDetail,
} from "../../../lib/api/investigator-dashboard";
import { createClient } from "../../../lib/supabase/client";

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

const transitionsByStatus: Record<string, string[]> = {
  pending_review: ["under_review"],
  under_review: ["internally_verified", "need_more_information", "duplicate"],
  need_more_information: ["under_review"],
  internally_verified: ["completed"],
  duplicate: [],
  completed: [],
};

function formatDate(value: string) {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "Tanggal tidak tersedia";
  return new Intl.DateTimeFormat("id-ID", {
    dateStyle: "long",
    timeStyle: "short",
  }).format(date);
}

function statusClass(status: string) {
  if (status === "under_review") return "is-in-progress";
  if (status === "completed" || status === "internally_verified") return "is-complete";
  if (status === "need_more_information" || status === "duplicate") return "is-attention";
  return "is-pending";
}

class ReportDetailLoadError extends Error {
  constructor(message: string, readonly retryable: boolean) {
    super(message);
  }
}

export default function InvestigatorReportDetail({ reportId }: { reportId: string }) {
  const [report, setReport] = useState<InvestigatorReportDetail | null>(null);
  const [error, setError] = useState("");
  const [isLoading, setIsLoading] = useState(true);
  const [canRetry, setCanRetry] = useState(true);
  const [retry, setRetry] = useState(0);
  const [nextStatus, setNextStatus] = useState("");
  const [notes, setNotes] = useState("");
  const [isSaving, setIsSaving] = useState(false);
  const [saveError, setSaveError] = useState("");
  const [saveMessage, setSaveMessage] = useState("");
  const [refreshMessage, setRefreshMessage] = useState("");

  const loadReport = useCallback(async () => {
    const { data, error: sessionError } = await createClient().auth.getSession();
    const accessToken = data.session?.access_token;
    if (sessionError || !accessToken) {
      throw new ReportDetailLoadError("Sesi login tidak valid. Silakan masuk kembali.", false);
    }
    const result = await getInvestigatorReportDetail(accessToken, reportId);
    if (!result.ok) throw new ReportDetailLoadError(result.message, result.retryable);
    return { accessToken, report: result.report };
  }, [reportId]);

  useEffect(() => {
    let active = true;
    async function load() {
      setIsLoading(true);
      setError("");
      setRefreshMessage("");
      setSaveError("");
      setCanRetry(true);
      try {
        const result = await loadReport();
        if (active) {
          setReport(result.report);
          setNextStatus(result.report.allowedTransitions[0] ?? "");
        }
      } catch (loadError) {
        if (active) {
          setError(loadError instanceof Error ? loadError.message : "Detail laporan belum dapat dimuat.");
          setCanRetry(!(loadError instanceof ReportDetailLoadError) || loadError.retryable);
        }
      } finally {
        if (active) setIsLoading(false);
      }
    }
    void load();
    return () => {
      active = false;
    };
  }, [loadReport, retry]);

  async function handleReviewSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!report || !nextStatus || isSaving) return;

    const trimmedNotes = notes.trim();
    if (trimmedNotes.length < 10 || trimmedNotes.length > 2000) {
      setSaveError("Catatan harus berisi 10 hingga 2.000 karakter.");
      return;
    }
    const nextStatusLabel = statusLabels[nextStatus] ?? nextStatus;
    if (!window.confirm(`Ubah status laporan menjadi "${nextStatusLabel}"? Tindakan ini akan dicatat.`)) {
      return;
    }

    setIsSaving(true);
    setSaveError("");
    setSaveMessage("");
    setRefreshMessage("");
    try {
      const { accessToken } = await loadReport();
      const result = await updateInvestigatorReportReview(accessToken, reportId, {
        status: nextStatus,
        notes: trimmedNotes,
      });
      if (!result.ok) {
        setSaveError(result.message);
        return;
      }

      setReport((current) => current ? {
        ...current,
        status: result.review.status,
        updatedAt: result.review.updatedAt,
        allowedTransitions: transitionsByStatus[result.review.status] ?? [],
        reviewHistory: [{
          id: result.review.id,
          previousStatus: result.review.previousStatus,
          status: result.review.status,
          notes: result.review.notes,
          createdAt: result.review.createdAt,
        }, ...current.reviewHistory],
      } : current);
      setNextStatus(transitionsByStatus[result.review.status]?.[0] ?? "");
      setNotes("");
      setSaveMessage("Status laporan berhasil diperbarui.");
      try {
        const refreshed = await getInvestigatorReportDetail(accessToken, reportId);
        if (refreshed.ok) {
          setReport(refreshed.report);
          setNextStatus(refreshed.report.allowedTransitions[0] ?? "");
        } else {
          setRefreshMessage("Perubahan tersimpan. Detail terbaru belum dapat dimuat; coba muat ulang.");
        }
      } catch {
        setRefreshMessage("Perubahan tersimpan. Detail terbaru belum dapat dimuat; coba muat ulang.");
      }
    } catch (submitError) {
      setSaveError(submitError instanceof Error ? submitError.message : "Status belum dapat diperbarui.");
    } finally {
      setIsSaving(false);
    }
  }

  return (
    <>
      <header className="dashboard-heading">
        <p className="eyebrow">DETAIL INVESTIGASI</p>
        <h1>Detail Laporan</h1>
        <p>Informasi laporan dan catatan untuk proses peninjauan internal.</p>
      </header>
      <Link className="investigator-detail-back" href="/dashboard/investigator/laporan">
        <ArrowLeft size={17} /> Kembali ke Daftar Laporan
      </Link>
      {isLoading ? (
        <div className="investigator-empty-workspace" role="status">
          <LoaderCircle className="loading-icon" size={20} /> Memuat detail laporan...
        </div>
      ) : error ? (
        <div className="investigator-data-error" role="alert">
          <AlertCircle size={18} />
          <div>
            <strong>Detail laporan belum tersedia</strong>
            <p>{error}</p>
            {canRetry && (
              <button className="investigator-retry-button" onClick={() => setRetry((value) => value + 1)} type="button">
                <RefreshCw size={15} /> Coba lagi
              </button>
            )}
          </div>
        </div>
      ) : report ? (
        <div className="investigator-detail-layout">
          <article className="investigator-detail-card">
            <header>
              <div>
                <p className="eyebrow">NOMOR LAPORAN</p>
                <h2>{report.id}</h2>
              </div>
              <span className={`investigator-report-status ${statusClass(report.status)}`}>
                {statusLabels[report.status] ?? "Status belum tersedia"}
              </span>
            </header>
            <dl>
              <div><dt>Website</dt><dd>{report.url}</dd></div>
              <div><dt>Kategori</dt><dd>{categoryLabels[report.category] ?? "Lainnya"}</dd></div>
              <div><dt>Tanggal laporan</dt><dd>{formatDate(report.createdAt)}</dd></div>
              <div><dt>Terakhir diperbarui</dt><dd>{formatDate(report.updatedAt)}</dd></div>
              <div>
                <dt>Kronologi dari pelapor</dt>
                <dd className="investigator-detail-description">{report.description || "Deskripsi tidak disertakan."}</dd>
              </div>
            </dl>
            <p className="investigator-detail-note">
              Informasi di atas berasal dari laporan masyarakat dan tidak mencakup identitas pelapor.
            </p>
          </article>

          <section className="investigator-review-card" aria-labelledby="investigator-review-title">
            <div className="investigator-review-heading">
              <span className="investigator-review-icon"><ClipboardCheck size={19} /></span>
              <div>
                <h2 id="investigator-review-title">Tindakan Investigator</h2>
                <p>Perbarui tahap peninjauan dan tambahkan catatan internal.</p>
              </div>
            </div>
            {!report.reviewHistoryAvailable ? (
              <p className="investigator-review-terminal" role="status">
                Penyimpanan riwayat review belum tersedia. Administrator perlu menerapkan migration review di Supabase sebelum status dapat diubah.
              </p>
            ) : report.allowedTransitions.length > 0 ? (
              <form className="investigator-review-form" onSubmit={handleReviewSubmit}>
                <label htmlFor="investigator-next-status">Status berikutnya</label>
                <select
                  id="investigator-next-status"
                  value={nextStatus}
                  onChange={(event) => setNextStatus(event.target.value)}
                  disabled={isSaving}
                  required
                >
                  {report.allowedTransitions.map((status) => (
                    <option key={status} value={status}>{statusLabels[status] ?? status}</option>
                  ))}
                </select>
                <label htmlFor="investigator-review-notes">Catatan peninjauan</label>
                <textarea
                  id="investigator-review-notes"
                  value={notes}
                  onChange={(event) => setNotes(event.target.value)}
                  placeholder="Tuliskan alasan atau ringkasan tindakan peninjauan..."
                  minLength={10}
                  maxLength={2000}
                  rows={4}
                  disabled={isSaving}
                  required
                />
                <p className="investigator-review-hint">Catatan internal, 10–2.000 karakter. Tidak ditampilkan kepada pelapor.</p>
                {saveError && (
                  <div>
                    <p className="investigator-review-feedback is-error" role="alert">{saveError}</p>
                    <button className="investigator-retry-button" onClick={() => setRetry((value) => value + 1)} type="button">
                      <RefreshCw size={14} /> Muat ulang detail
                    </button>
                  </div>
                )}
                {saveMessage && <p className="investigator-review-feedback is-success" role="status"><CheckCircle2 size={16} />{saveMessage}</p>}
                {refreshMessage && (
                  <div>
                    <p className="investigator-review-feedback is-error" role="status">{refreshMessage}</p>
                    <button className="investigator-retry-button" onClick={() => setRetry((value) => value + 1)} type="button">
                      <RefreshCw size={14} /> Muat ulang detail
                    </button>
                  </div>
                )}
                <button className="investigator-review-submit" type="submit" disabled={isSaving || notes.trim().length < 10}>
                  {isSaving ? <><LoaderCircle className="loading-icon" size={16} /> Menyimpan...</> : "Simpan Perubahan"}
                </button>
              </form>
            ) : (
              <p className="investigator-review-terminal">
                Tidak ada perubahan status lanjutan yang tersedia. Status ini bersifat terminal.
              </p>
            )}
          </section>

          <section className="investigator-review-history" aria-labelledby="investigator-history-title">
            <div className="investigator-review-heading">
              <span className="investigator-review-icon"><ShieldCheck size={19} /></span>
              <div>
                <h2 id="investigator-history-title">Riwayat Peninjauan Internal</h2>
                <p>Catatan perubahan status yang hanya tersedia bagi Investigator.</p>
              </div>
            </div>
            {!report.reviewHistoryAvailable ? (
              <p className="investigator-review-terminal" role="status">
                Riwayat belum dapat ditampilkan sampai migration review diterapkan di Supabase.
              </p>
            ) : report.reviewHistory.length > 0 ? (
              <ol className="investigator-review-timeline">
                {report.reviewHistory.map((event) => (
                  <li key={event.id}>
                    <span className="investigator-timeline-marker"><Clock3 size={14} /></span>
                    <div className="investigator-timeline-content">
                      <div className="investigator-timeline-meta">
                        <strong>{statusLabels[event.previousStatus] ?? event.previousStatus} <span aria-hidden="true">→</span> {statusLabels[event.status] ?? event.status}</strong>
                        <time dateTime={event.createdAt}>{formatDate(event.createdAt)}</time>
                      </div>
                      <p>{event.notes}</p>
                    </div>
                  </li>
                ))}
              </ol>
            ) : (
              <p className="investigator-review-terminal">Belum ada catatan peninjauan internal.</p>
            )}
          </section>
          <p className="investigator-detail-disclaimer">
            Status internal bukan keputusan resmi. Status “Selesai Ditinjau” tidak menyatakan bahwa website aman.
            Fitur bukti belum tersedia pada alur pelaporan saat ini.
          </p>
        </div>
      ) : null}
    </>
  );
}
