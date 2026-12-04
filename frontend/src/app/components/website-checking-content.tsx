import { ArrowRight, Database, SearchCheck, ShieldAlert } from "lucide-react";
import { WebsiteCheckingForm } from "./website-checking";

type WebsiteCheckingContentProps = {
    searchParams: Promise<{ url?: string | string[] }>;
};

const informationItems = [
    { title: "Laporan internal", description: "Pencocokan dilakukan pada domain yang sama, bukan sekadar teks URL yang mirip.", icon: Database },
    { title: "Status verifikasi", description: "Laporan terverifikasi dibedakan dari laporan yang belum diperiksa investigator.", icon: ShieldAlert },
    { title: "Reputasi eksternal", description: "Google Safe Browsing dan VirusTotal belum terhubung, sehingga tampil tidak tersedia.", icon: SearchCheck },
    { title: "Privasi pemeriksaan", description: "Layanan tidak membuka website yang dimasukkan atau menampilkan identitas pelapor.", icon: Database },
];

export async function WebsiteCheckingContent({ searchParams }: WebsiteCheckingContentProps) {
    const params = await searchParams;
    const initialUrl = Array.isArray(params.url) ? params.url[0] ?? "" : params.url ?? "";

    return (
        <main className="check-page">
            <div className="container check-page-container">
                <header className="check-page-heading">
                    <p className="eyebrow">PEMERIKSAAN WEBSITE</p>
                    <h1>Periksa Keamanan Website</h1>
                    <p>Masukkan alamat website untuk memeriksa indikasi dari sumber data yang tersedia. Hasil pemeriksaan bukan jaminan keamanan.</p>
                </header>

                <div className="check-layout">
                    <WebsiteCheckingForm key={initialUrl} initialUrl={initialUrl} />
                    <aside className="check-info-panel" aria-labelledby="check-info-title">
                        <p className="eyebrow">INFORMASI PEMERIKSAAN</p>
                        <h2 id="check-info-title">Sumber pemeriksaan</h2>
                        <ul className="check-info-list">
                            {informationItems.map(({ title, description, icon: Icon }) => (
                                <li key={title}>
                                    <span className="check-info-icon"><Icon size={18} /></span>
                                    <span><strong>{title}</strong><small>{description}</small></span>
                                </li>
                            ))}
                        </ul>
                        <p className="check-info-note"><ArrowRight size={15} /> Pemeriksaan bergantung pada data yang tersedia. Tidak semua informasi selalu dapat diperoleh.</p>
                    </aside>
                </div>

                <p className="check-disclaimer">
                    <ShieldAlert size={18} />
                    <span>Hasil pemeriksaan merupakan indikasi awal berdasarkan informasi yang tersedia dan bukan keputusan hukum mengenai legalitas suatu website.</span>
                </p>
            </div>
        </main>
    );
}

export function WebsiteCheckingFallback() {
    return (
        <main className="check-page">
            <div className="container check-page-container">
                <div className="check-page-loading" aria-live="polite">
                    <SearchCheck size={22} /> Memuat halaman pemeriksaan...
                </div>
            </div>
        </main>
    );
}
