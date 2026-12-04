import Link from "next/link";
import {
  AlertCircle,
  ArrowRight,
  CheckCircle2,
  Clock3,
  FileText,
  Flag,
  Search,
  type LucideIcon,
} from "lucide-react";
import type {
  CommunityReport,
  CommunityReportResult,
} from "../../../lib/api/community-reports";

const categoryLabels: Record<string, string> = {
  online_gambling: "Judi Online",
  phishing: "Phishing",
  digital_fraud: "Penipuan Digital",
  other: "Lainnya",
};

const statusLabels: Record<string, string> = {
  pending_review: "Menunggu Pemeriksaan",
  under_review: "Sedang Diperiksa",
  internally_verified: "Terverifikasi Internal",
  need_more_information: "Perlu Informasi Tambahan",
  duplicate: "Duplikat",
  completed: "Selesai",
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

  return new Intl.DateTimeFormat("id-ID", { dateStyle: "medium" }).format(date);
}

function statusClassName(status: string) {
  switch (status) {
    case "completed":
    case "internally_verified":
      return "is-complete";
    case "under_review":
      return "is-in-progress";
    case "need_more_information":
      return "is-attention";
    default:
      return "is-pending";
  }
}

function ReportRow({ report }: { report: CommunityReport }) {
  const statusLabel = statusLabels[report.status] ?? "Status belum tersedia";
  return (
    <li className="community-report-row">
      <span className="community-report-icon"><FileText size={18} /></span>
      <div className="community-report-main">
        <strong className="community-report-domain">{getDomain(report.url)}</strong>
        <span className="community-report-meta">
          {categoryLabels[report.category] ?? "Kategori lainnya"}
          <span aria-hidden="true">·</span>
          <time dateTime={report.createdAt}>{formatReportDate(report.createdAt)}</time>
        </span>
      </div>
      <span className={`community-report-status ${statusClassName(report.status)}`}>{statusLabel}</span>
      <Link
        className="community-report-detail-link"
        href={`/dashboard/masyarakat/laporan/${encodeURIComponent(report.id)}`}
      >
        Lihat Detail <ArrowRight size={14} />
      </Link>
    </li>
  );
}

function SummaryCard({
  icon: Icon,
  label,
  value,
  description,
  color,
}: {
  icon: LucideIcon;
  label: string;
  value: number | null;
  description: string;
  color: string;
}) {
  return (
    <article className="community-summary-card">
      <span className={`community-summary-icon ${color}`}><Icon size={20} /></span>
      <p>{label}</p>
      <strong>{value === null ? "—" : value}</strong>
      <small>{description}</small>
    </article>
  );
}

export default function CommunityDashboardView({
  displayName,
  email,
  reports,
}: {
  displayName?: string;
  email?: string;
  reports: CommunityReportResult;
}) {
  const reportData = reports.ok ? reports.data : null;

  return (
    <>
      <header className="dashboard-heading" id="profil">
        <p className="eyebrow">DASHBOARD MASYARAKAT</p>
        <h1>{displayName ? `Selamat datang, ${displayName}` : "Selamat datang"}</h1>
        <p>
          Berikut ringkasan aktivitas pada akun{email ? ` ${email}` : "mu"}. Periksa
          website atau pantau laporan yang sudah kamu kirim.
        </p>
      </header>

      <section className="community-dashboard-section" aria-labelledby="community-summary-heading">
        <div className="community-section-heading">
          <div>
            <h2 id="community-summary-heading">Ringkasan laporan</h2>
            <p>Aktivitas laporan dari akunmu.</p>
          </div>
        </div>
        <div className="community-summary-grid">
          <SummaryCard
            color="summary-blue"
            description="Seluruh laporan dari akunmu"
            icon={FileText}
            label="Total laporan"
            value={reportData?.total ?? null}
          />
          <SummaryCard
            color="summary-amber"
            description="Menunggu atau sedang ditinjau"
            icon={Clock3}
            label="Sedang diperiksa"
            value={reportData?.inProgress ?? null}
          />
          <SummaryCard
            color="summary-green"
            description="Peninjauan internal selesai"
            icon={CheckCircle2}
            label="Sudah selesai"
            value={reportData?.completed ?? null}
          />
        </div>
      </section>

      <section className="community-dashboard-section" aria-labelledby="community-actions-heading">
        <div className="community-section-heading">
          <div>
            <h2 id="community-actions-heading">Aksi cepat</h2>
            <p>Pilih layanan yang ingin kamu gunakan.</p>
          </div>
        </div>
        <div className="community-quick-actions">
          <Link className="community-action-card" href="/dashboard/masyarakat/periksa">
            <span className="community-action-icon"><Search size={20} /></span>
            <span>
              <strong>Periksa Website</strong>
              <small>Lihat informasi awal tentang website.</small>
            </span>
            <ArrowRight className="community-action-arrow" size={18} />
          </Link>
          <Link className="community-action-card" href="/dashboard/masyarakat/laporkan">
            <span className="community-action-icon"><Flag size={20} /></span>
            <span>
              <strong>Laporkan Website</strong>
              <small>Sampaikan temuan website mencurigakan.</small>
            </span>
            <ArrowRight className="community-action-arrow" size={18} />
          </Link>
        </div>
      </section>

      <section
        className="community-dashboard-section community-reports-section"
        id="laporan-saya"
        aria-labelledby="community-reports-heading"
      >
        <div className="community-section-heading">
          <div>
            <h2 id="community-reports-heading">Laporan terbaru</h2>
            <p>Laporan terbaru yang dikirim dari akunmu.</p>
          </div>
        </div>

        {!reports.ok ? (
          <div className="community-report-state is-error" role="alert">
            <span className="community-state-icon"><AlertCircle size={20} /></span>
            <div>
              <strong>Laporan belum dapat dimuat</strong>
              <p>{reports.message}</p>
              <a className="community-retry-link" href="/dashboard/masyarakat">Coba muat ulang</a>
            </div>
          </div>
        ) : reports.data.recentReports.length === 0 ? (
          <div className="community-report-state is-empty">
            <span className="community-state-icon"><FileText size={20} /></span>
            <div>
              <strong>Belum ada laporan dari akunmu</strong>
              <p>Laporan yang kamu kirim setelah masuk akan muncul di sini.</p>
            </div>
            <Link className="button button-primary" href="/dashboard/masyarakat/laporkan">
              Mulai membuat laporan <ArrowRight size={16} />
            </Link>
          </div>
        ) : (
          <ul className="community-report-list">
            {reports.data.recentReports.map((report) => (
              <ReportRow key={report.id} report={report} />
            ))}
          </ul>
        )}
      </section>
    </>
  );
}
