"use client";

import { useState, type FormEvent } from "react";
import Link from "next/link";
import {
    AlertCircle,
    ArrowRight,
    Eye,
    EyeOff,
    FileSearch,
    LoaderCircle,
    Search,
    ShieldAlert,
} from "lucide-react";

type ReportStatus =
    | "pending_review"
    | "under_review"
    | "internally_verified"
    | "need_more_information"
    | "duplicate"
    | "completed";

type ReportCategory = "online_gambling" | "phishing" | "digital_fraud" | "other";

export type TrackingHistoryEntry = {
    status: ReportStatus;
    occurred_at: string;
    description?: string;
};

export type TrackingResult = {
    id: string;
    url: string;
    status: ReportStatus;
    created_at: string;
    updated_at?: string;
    category?: ReportCategory;
    history?: TrackingHistoryEntry[];
};

type TrackingApiResponse = {
    success: boolean;
    message?: string;
    data?: unknown;
};

type TrackingResultPanelProps = {
    result: TrackingResult | null;
};

const statusLabels: Record<ReportStatus, string> = {
    pending_review: "Menunggu Pemeriksaan",
    under_review: "Sedang Diperiksa",
    internally_verified: "Terverifikasi Internal",
    need_more_information: "Perlu Informasi Tambahan",
    duplicate: "Duplikat",
    completed: "Selesai",
};

const statusDescriptions: Record<ReportStatus, string> = {
    pending_review: "Laporan menunggu peninjauan awal oleh tim LaporAman.",
    under_review: "Laporan sedang ditinjau lebih lanjut oleh tim LaporAman.",
    internally_verified: "Informasi telah terverifikasi secara internal. Ini bukan keputusan hukum.",
    need_more_information: "Tim memerlukan informasi tambahan untuk meninjau laporan.",
    duplicate: "Laporan ditandai sebagai duplikat setelah peninjauan internal.",
    completed: "Peninjauan internal laporan telah selesai.",
};

const categoryLabels: Record<ReportCategory, string> = {
    online_gambling: "Judi Online",
    phishing: "Phishing",
    digital_fraud: "Penipuan Digital",
    other: "Aktivitas Ilegal Lainnya",
};

function formatDate(value: string): string {
    const date = new Date(value);
    if (Number.isNaN(date.getTime())) return "Tanggal tidak tersedia";

    return new Intl.DateTimeFormat("id-ID", {
        dateStyle: "long",
        timeStyle: "short",
    }).format(date);
}

function isTrackingResult(value: unknown): value is TrackingResult {
    if (!value || typeof value !== "object") return false;
    const report = value as Record<string, unknown>;
    return typeof report.id === "string"
        && typeof report.url === "string"
        && typeof report.status === "string"
        && typeof report.created_at === "string";
}

function reportsTrackEndpoint(): string {
    const base = (process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080/api/v1")
        .trim()
        .replace(/\/+$/, "");
    const versionedBase = base.endsWith("/api/v1") ? base : `${base}/api/v1`;
    const parsed = new URL(versionedBase);
    if (parsed.protocol !== "http:" && parsed.protocol !== "https:") {
        throw new Error("Konfigurasi layanan pelacakan belum valid.");
    }
    return `${versionedBase}/reports/track`;
}

function maskReportId(id: string): string {
    if (id.length < 10) return "********";
    return `${id.slice(0, 4)}****${id.slice(-4)}`;
}

export function ReportTrackingForm() {
    const [trackingCode, setTrackingCode] = useState("");
    const [showCode, setShowCode] = useState(false);
    const [error, setError] = useState("");
    const [isLoading, setIsLoading] = useState(false);
    const [result, setResult] = useState<TrackingResult | null>(null);

    async function handleSubmit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        const code = trackingCode.trim();

        if (!code) {
            setError("Masukkan kode pelacakan laporan terlebih dahulu.");
            setResult(null);
            return;
        }

        setError("");
        setResult(null);
        setIsLoading(true);
        try {
            const response = await fetch(reportsTrackEndpoint(), {
                method: "POST",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify({ tracking_token: code }),
            });
            const payload = await response.json() as TrackingApiResponse;
            if (!response.ok || !payload.success || !isTrackingResult(payload.data)) {
                setError(payload.message || "Laporan tidak ditemukan. Periksa kembali kode pelacakan.");
                return;
            }
            setResult(payload.data);
        } catch {
            setError("Layanan pelacakan tidak dapat dihubungi. Periksa koneksi lalu coba kembali.");
        } finally {
            setIsLoading(false);
        }
    }

    return (
        <>
            <section className="tracking-form-panel" aria-labelledby="tracking-form-title">
                <div className="tracking-form-heading">
                    <span className="tracking-form-icon"><Search size={20} /></span>
                    <div>
                        <h2 id="tracking-form-title">Masukkan kode pelacakan</h2>
                        <p>Kode ini bersifat rahasia. Kode tidak ditambahkan ke alamat halaman.</p>
                    </div>
                </div>
                <form className="tracking-form" onSubmit={handleSubmit} noValidate>
                    <label className="tracking-label" htmlFor="tracking-code">Kode Pelacakan</label>
                    <div className={`tracking-input-wrap${error ? " has-error" : ""}`}>
                        <FileSearch size={19} aria-hidden="true" />
                        <input
                            autoComplete="off"
                            id="tracking-code"
                            onChange={(event) => {
                                setTrackingCode(event.target.value);
                                setError("");
                                setResult(null);
                            }}
                            placeholder="Masukkan kode pelacakan laporan"
                            spellCheck={false}
                            type={showCode ? "text" : "password"}
                            value={trackingCode}
                            aria-describedby={error ? "tracking-code-error" : "tracking-code-help"}
                            aria-invalid={Boolean(error)}
                        />
                        <button
                            aria-label={showCode ? "Sembunyikan kode pelacakan" : "Tampilkan kode pelacakan"}
                            className="tracking-visibility-button"
                            onClick={() => setShowCode((visible) => !visible)}
                            type="button"
                        >
                            {showCode ? <EyeOff size={17} /> : <Eye size={17} />}
                        </button>
                    </div>
                    {error ? (
                        <p className="tracking-field-error" id="tracking-code-error" role="alert">
                            <AlertCircle size={15} /> {error}
                        </p>
                    ) : (
                        <p className="tracking-field-help" id="tracking-code-help">Masukkan kode yang diberikan setelah laporan dikirim.</p>
                    )}
                    <button className="button button-primary tracking-submit" disabled={isLoading} type="submit">
                        {isLoading ? <LoaderCircle className="loading-icon" size={17} /> : <Search size={17} />}
                        {isLoading ? "Memeriksa kode..." : "Lacak Laporan"}
                    </button>
                </form>
            </section>

            {!result && !isLoading && (
                error ? (
                    <div className="tracking-unavailable-state" role="alert">
                        <AlertCircle size={20} />
                        <div>
                            <strong>Pelacakan belum berhasil.</strong>
                            <p>{error}</p>
                        </div>
                    </div>
                ) : <TrackingResultPanel result={null} />
            )}

            {isLoading && (
                <div className="tracking-loading-state" role="status" aria-live="polite" aria-busy="true">
                    <LoaderCircle className="loading-icon" size={20} /> Memeriksa kesiapan layanan pelacakan...
                </div>
            )}

            {result && !isLoading && <TrackingResultPanel result={result} />}
        </>
    );
}

export function TrackingResultPanel({ result }: TrackingResultPanelProps) {
    if (!result) {
        return (
            <section className="tracking-empty-state" aria-labelledby="tracking-empty-title" aria-live="polite">
                <span className="tracking-empty-icon"><FileSearch size={25} /></span>
                <h2 id="tracking-empty-title">Belum ada laporan yang dicari</h2>
                <p>Masukkan kode pelacakan untuk melihat perkembangan laporan. Kode tidak akan dicantumkan di URL.</p>
                <span className="tracking-service-note"><ShieldAlert size={15} /> Kode pelacakan digunakan untuk mencari laporan tanpa menampilkan identitas pelapor.</span>
            </section>
        );
    }

    return (
        <section className="tracking-result-panel" aria-labelledby="tracking-result-title" aria-live="polite">
            <div className="tracking-result-heading">
                <div>
                    <p className="eyebrow">HASIL PELACAKAN</p>
                    <h2 id="tracking-result-title">Perkembangan laporan</h2>
                </div>
                <span className={`tracking-status-badge status-${result.status}`}>{statusLabels[result.status]}</span>
            </div>
            <dl className="tracking-details">
                <div><dt>Kode laporan</dt><dd>{maskReportId(result.id)}</dd></div>
                <div><dt>Website</dt><dd>{result.url}</dd></div>
                {result.category && <div><dt>Kategori</dt><dd>{categoryLabels[result.category]}</dd></div>}
                <div><dt>Tanggal laporan</dt><dd>{formatDate(result.created_at)}</dd></div>
            </dl>
            <div className="tracking-current-status">
                <span className="tracking-current-dot" aria-hidden="true" />
                <div><strong>{statusLabels[result.status]}</strong><p>{statusDescriptions[result.status]}</p></div>
            </div>
            <TrackingStatusTimeline history={result.history ?? []} />
        </section>
    );
}

export function TrackingStatusTimeline({ history }: { history: TrackingHistoryEntry[] }) {
    return (
        <section className="tracking-timeline" aria-labelledby="tracking-timeline-title">
            <h3 id="tracking-timeline-title">Riwayat status</h3>
            {history.length === 0 ? (
                <p className="tracking-timeline-empty">Riwayat perubahan status belum tersedia.</p>
            ) : (
                <ol>
                    {history.map((entry, index) => (
                        <li key={`${entry.status}-${entry.occurred_at}-${index}`}>
                            <span className="tracking-timeline-marker" aria-hidden="true" />
                            {index < history.length - 1 && <span className="tracking-timeline-line" aria-hidden="true" />}
                            <div>
                                <strong>{statusLabels[entry.status]}</strong>
                                <time dateTime={entry.occurred_at}>{formatDate(entry.occurred_at)}</time>
                                {entry.description && <p>{entry.description}</p>}
                            </div>
                        </li>
                    ))}
                </ol>
            )}
        </section>
    );
}

export function ReportTrackingPageContent({ dashboardContext = false }: { dashboardContext?: boolean }) {
    return (
        <main className="tracking-page">
            <div className="container tracking-page-container">
                <header className="tracking-page-heading">
                    <p className="eyebrow">PEMANTAUAN LAPORAN</p>
                    <h1>Lacak Laporanmu</h1>
                    <p>Pantau perkembangan laporan website yang telah kamu kirimkan menggunakan kode pelacakan.</p>
                </header>

                <div className="tracking-content">
                    <ReportTrackingForm />
                    <p className="tracking-disclaimer">
                        <ShieldAlert size={18} />
                        <span>Status laporan menunjukkan perkembangan peninjauan internal LaporAman dan bukan keputusan resmi mengenai legalitas suatu website.</span>
                    </p>
                    <TrackingPageCtas dashboardContext={dashboardContext} />
                </div>
            </div>
        </main>
    );
}

export function TrackingPageCtas({ dashboardContext = false }: { dashboardContext?: boolean }) {
    return (
        <nav className="tracking-ctas" aria-label="Navigasi terkait pelacakan">
            <Link
                className="button button-primary"
                href={dashboardContext ? "/dashboard/masyarakat/laporkan" : "/laporkan"}
            >
                Laporkan Website <ArrowRight size={16} />
            </Link>
            <Link
                className="tracking-home-link"
                href={dashboardContext ? "/dashboard/masyarakat" : "/"}
            >
                {dashboardContext ? "Kembali ke Dashboard" : "Kembali ke Beranda"}
            </Link>
        </nav>
    );
}
