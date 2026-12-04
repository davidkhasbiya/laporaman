import Link from "next/link";
import { ArrowRight, CheckCircle2, FileCheck2, ShieldAlert } from "lucide-react";
import { ReportForm } from "./report-form";

type ReportPageContentProps = {
    searchParams: Promise<{ url?: string | string[] }>;
    allowAccountReporting: boolean;
    dashboardContext: boolean;
};

export async function ReportPageContent({
    searchParams,
    allowAccountReporting,
    dashboardContext,
}: ReportPageContentProps) {
    const params = await searchParams;
    const initialUrl = Array.isArray(params.url) ? params.url[0] ?? "" : params.url ?? "";

    return (
        <main className="report-page">
            <div className="container report-page-container">
                <header className="report-page-heading">
                    <p className="eyebrow">PELAPORAN WEBSITE</p>
                    <h1>Laporkan Website Mencurigakan</h1>
                    <p>Temukan website yang berpotensi merugikan masyarakat? Sampaikan laporan agar dapat ditinjau lebih lanjut.</p>
                </header>

                <div className="report-page-layout">
                    <ReportForm
                        allowAccountReporting={allowAccountReporting}
                        dashboardContext={dashboardContext}
                        initialUrl={initialUrl}
                    />
                    <aside className="report-guidance" aria-labelledby="report-guidance-heading">
                        <div className="report-guidance-icon"><FileCheck2 size={21} /></div>
                        <p className="eyebrow">PANDUAN LAPORAN</p>
                        <h2 id="report-guidance-heading">Ceritakan yang kamu ketahui.</h2>
                        <p className="report-guidance-copy">Laporan yang jelas dan faktual membantu proses peninjauan. Kamu tidak perlu memastikan sendiri apakah sebuah website melanggar hukum.</p>
                        <ul>
                            <li><CheckCircle2 size={17} /> Jelaskan apa yang kamu lihat atau alami.</li>
                            <li><CheckCircle2 size={17} /> Sertakan informasi yang diperoleh secara sah.</li>
                            <li><CheckCircle2 size={17} /> Hindari mengirim informasi rahasia atau pribadi.</li>
                        </ul>
                        <p className="report-guidance-note">
                            <ShieldAlert size={17} />
                            Laporan yang berhasil dikirim berstatus menunggu pemeriksaan dan belum tentu terbukti benar.
                        </p>
                        <Link className="text-link" href={dashboardContext ? "/dashboard/masyarakat/periksa" : "/periksa"}>
                            Kembali ke Periksa Website <ArrowRight size={15} />
                        </Link>
                        <Link
                            className="text-link report-track-link"
                            href={dashboardContext ? "/dashboard/masyarakat/lacak" : "/lacak"}
                        >
                            Lacak Laporan <ArrowRight size={15} />
                        </Link>
                    </aside>
                </div>
            </div>
        </main>
    );
}

export function ReportPageFallback() {
    return (
        <main className="report-page">
            <div className="container report-page-container">
                <p className="report-page-loading" aria-live="polite">Memuat formulir pelaporan...</p>
            </div>
        </main>
    );
}
