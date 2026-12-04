import Link from "next/link";
import { ArrowRight, FileSearch, FileText } from "lucide-react";
import type { InvestigatorReport } from "../../../lib/api/investigator-dashboard";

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

function getDomain(url: string) {
  try {
    return new URL(url).hostname || url;
  } catch {
    return url;
  }
}

function formatReportDate(value: string) {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "Tanggal tidak tersedia";
  return new Intl.DateTimeFormat("id-ID", {
    dateStyle: "medium",
    timeStyle: "short",
  }).format(date);
}

function statusClassName(status: string) {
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

export default function InvestigatorReportList({
  reports,
  emptyTitle,
  emptyDescription,
}: {
  reports: InvestigatorReport[];
  emptyTitle: string;
  emptyDescription: string;
}) {
  if (reports.length === 0) {
    return (
      <div className="investigator-empty-workspace">
        <span className="investigator-empty-icon"><FileSearch size={20} /></span>
        <div>
          <strong>{emptyTitle}</strong>
          <p>{emptyDescription}</p>
        </div>
      </div>
    );
  }

  return (
    <ul className="investigator-report-list">
      {reports.map((report) => (
        <li className="investigator-report-row" key={report.id}>
          <span className="investigator-report-icon"><FileText size={18} /></span>
          <div className="investigator-report-copy">
            <strong>{getDomain(report.url)}</strong>
            <span>
              {categoryLabels[report.category] ?? "Lainnya"}
              <span aria-hidden="true"> · </span>
              <time dateTime={report.createdAt}>{formatReportDate(report.createdAt)}</time>
            </span>
          </div>
          <span className={`investigator-report-status ${statusClassName(report.status)}`}>
            {statusLabels[report.status] ?? "Status belum tersedia"}
          </span>
          <Link
            aria-label={`Lihat laporan ${getDomain(report.url)}`}
            className="investigator-report-link"
            href={`/dashboard/investigator/laporan/${encodeURIComponent(report.id)}`}
          >
            Lihat Detail <ArrowRight size={15} />
          </Link>
        </li>
      ))}
    </ul>
  );
}
