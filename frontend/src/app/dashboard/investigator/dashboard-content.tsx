import Link from "next/link";
import {
  AlertCircle,
  ArrowRight,
  CheckCircle2,
  Clock3,
  FileSearch,
  FileText,
  Flag,
  ShieldAlert,
  type LucideIcon,
} from "lucide-react";
import type {
  InvestigatorDashboardResult,
} from "../../../lib/api/investigator-dashboard";
import InvestigatorReportList from "./investigator-report-list";

function InvestigatorStatCard({
  icon: Icon,
  label,
  value,
  detail,
  tone,
}: {
  icon: LucideIcon;
  label: string;
  value: number | null;
  detail: string;
  tone: "blue" | "amber" | "green" | "slate" | "violet";
}) {
  return (
    <article className="investigator-stat-card">
      <span className={`investigator-stat-icon is-${tone}`}><Icon size={20} /></span>
      <div className="investigator-stat-copy">
        <p>{label}</p>
        <strong>{value === null ? "—" : value}</strong>
        <small>{detail}</small>
      </div>
    </article>
  );
}

export default function InvestigatorDashboardContent({
  displayName,
  email,
  result,
}: {
  displayName?: string;
  email?: string;
  result: InvestigatorDashboardResult;
}) {
  const data = result.ok ? result.data : null;
  const stats = data?.stats;

  return (
    <>
      <header className="dashboard-heading" id="profil">
        <p className="eyebrow">DASHBOARD INVESTIGATOR</p>
        <h1>{displayName ? `Selamat datang, ${displayName}` : "Selamat datang"}</h1>
        <p>
          {email ? `Akun Investigator ${email}. ` : ""}
          Pantau antrean pemeriksaan dan laporan yang memerlukan tindak lanjut.
        </p>
      </header>

      <section
        className="investigator-dashboard-section investigator-summary-section"
        aria-labelledby="investigator-statistics-heading"
      >
        <div className="investigator-section-heading">
          <div>
            <h2 id="investigator-statistics-heading">Ringkasan laporan</h2>
            <p>Data laporan terbaru dari basis data LaporAman.</p>
          </div>
        </div>
        {!result.ok && (
          <div className="investigator-data-error" role="alert">
            <AlertCircle size={18} />
            <span>{result.message}</span>
          </div>
        )}
        <div className="investigator-stat-grid">
          <InvestigatorStatCard
            detail="Semua laporan tercatat"
            icon={FileText}
            label="Total laporan"
            tone="blue"
            value={stats?.totalReports ?? null}
          />
          <InvestigatorStatCard
            detail="Menunggu pemeriksaan awal"
            icon={FileSearch}
            label="Menunggu pemeriksaan"
            tone="amber"
            value={stats?.pendingReview ?? null}
          />
          <InvestigatorStatCard
            detail="Sedang ditinjau investigator"
            icon={Clock3}
            label="Sedang ditinjau"
            tone="violet"
            value={stats?.underReview ?? null}
          />
          <InvestigatorStatCard
            detail="Termasuk verifikasi, duplikat, dan selesai"
            icon={CheckCircle2}
            label="Selesai ditinjau"
            tone="green"
            value={stats?.completedReview ?? null}
          />
          <InvestigatorStatCard
            detail="Memerlukan informasi tambahan"
            icon={ShieldAlert}
            label="Perlu informasi tambahan"
            tone="slate"
            value={stats?.needMoreInformation ?? null}
          />
        </div>
        <p className="investigator-status-note">
          Status selesai menunjukkan peninjauan internal telah ditutup, bukan jaminan bahwa website aman.
        </p>
      </section>

      <section
        className="investigator-dashboard-section"
        id="daftar-laporan"
        aria-labelledby="investigator-reports-heading"
      >
        <div className="investigator-section-heading">
          <div>
            <h2 id="investigator-reports-heading">Laporan terbaru</h2>
            <p>Laporan terbaru yang tercatat untuk ditinjau.</p>
          </div>
        </div>
        {data ? (
          <InvestigatorReportList
            emptyDescription="Laporan yang masuk akan tampil di bagian ini."
            emptyTitle="Belum ada laporan"
            reports={data.recentReports}
          />
        ) : (
          <div className="investigator-empty-workspace" role="status">
            <span className="investigator-empty-icon"><AlertCircle size={20} /></span>
            <div><strong>Data laporan belum tersedia</strong><p>Muat ulang halaman setelah layanan kembali tersedia.</p></div>
          </div>
        )}
      </section>

      <section
        className="investigator-dashboard-section"
        id="kandidat-website"
        aria-labelledby="investigator-candidates-heading"
      >
        <div className="investigator-section-heading">
          <div>
            <h2 id="investigator-candidates-heading">Laporan prioritas</h2>
            <p>Laporan dengan status yang memerlukan peninjauan atau tindak lanjut.</p>
          </div>
        </div>
        {data ? (
          <InvestigatorReportList
            emptyDescription="Saat ini tidak ada laporan dengan status yang memerlukan peninjauan."
            emptyTitle="Tidak ada kandidat untuk ditinjau"
            reports={data.candidates}
          />
        ) : (
          <div className="investigator-empty-workspace" role="status">
            <span className="investigator-empty-icon"><AlertCircle size={20} /></span>
            <div><strong>Data kandidat belum tersedia</strong><p>Kandidat ditampilkan ketika data dashboard berhasil dimuat.</p></div>
          </div>
        )}
      </section>

      <section
        className="investigator-dashboard-section"
        aria-labelledby="investigator-shortcuts-heading"
      >
        <div className="investigator-section-heading">
          <div>
            <h2 id="investigator-shortcuts-heading">Akses cepat</h2>
            <p>Langsung menuju daftar dan prioritas peninjauan.</p>
          </div>
        </div>
        <div className="investigator-shortcuts">
          <Link className="investigator-shortcut-card" href="/dashboard/investigator/laporan">
            <span className="investigator-shortcut-icon"><Flag size={20} /></span>
            <span>
              <strong>Daftar Laporan</strong>
              <small>Lihat laporan terbaru yang masuk.</small>
            </span>
            <ArrowRight size={18} />
          </Link>
          <Link className="investigator-shortcut-card" href="/dashboard/investigator/kandidat">
            <span className="investigator-shortcut-icon"><ShieldAlert size={20} /></span>
            <span>
              <strong>Kandidat Website</strong>
              <small>Lihat ringkasan domain unik dari laporan masyarakat.</small>
            </span>
            <ArrowRight size={18} />
          </Link>
        </div>
      </section>
    </>
  );
}
