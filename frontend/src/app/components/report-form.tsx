"use client";

import { useState, type FormEvent } from "react";
import Link from "next/link";
import {
    AlertCircle,
    ArrowRight,
    CheckCircle2,
    Clipboard,
    Flag,
    FileText,
    LoaderCircle,
    LockKeyhole,
    UsersRound,
} from "lucide-react";
import { createClient } from "@/lib/supabase/client";
import { validateWebsiteUrl } from "@/lib/url-validation";

const MIN_DESCRIPTION_LENGTH = 20;
const MAX_DESCRIPTION_LENGTH = 2000;

const categories = [
    { value: "online_gambling", label: "Judi Online", description: "Promosi atau layanan yang diduga berkaitan dengan perjudian." },
    { value: "phishing", label: "Phishing", description: "Website yang diduga mencoba mengambil akun atau informasi pribadi." },
    { value: "digital_fraud", label: "Penipuan Digital", description: "Penawaran atau transaksi online yang terasa menyesatkan." },
    { value: "other", label: "Aktivitas Ilegal Lainnya", description: "Hal mencurigakan lain yang belum tercakup kategori di atas." },
] as const;

type ReportCategory = (typeof categories)[number]["value"];
type ReportingIdentity = "anonymous" | "registered";

type CreatedReport = {
    id: string;
    url: string;
    category: ReportCategory;
    status: "pending_review";
    tracking_token: string;
    created_at: string;
};

type ReportFormProps = {
    initialUrl: string;
    allowAccountReporting: boolean;
    dashboardContext: boolean;
};

type CreateReportResponse = {
    success: boolean;
    message?: string;
    data?: unknown;
};

function isCreatedReport(value: unknown): value is CreatedReport {
    if (!value || typeof value !== "object") return false;
    const report = value as Record<string, unknown>;
    return typeof report.id === "string"
        && typeof report.url === "string"
        && categories.some((category) => category.value === report.category)
        && report.status === "pending_review"
        && typeof report.tracking_token === "string"
        && report.tracking_token.length >= 32
        && typeof report.created_at === "string";
}

function reportsEndpoint(): string {
    const base = (process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080/api/v1")
        .trim()
        .replace(/\/+$/, "");
    const versionedBase = base.endsWith("/api/v1") ? base : `${base}/api/v1`;
    const parsed = new URL(versionedBase);
    if (parsed.protocol !== "http:" && parsed.protocol !== "https:") {
        throw new Error("Konfigurasi layanan laporan belum valid.");
    }
    return `${versionedBase}/reports`;
}

function maskReportId(id: string): string {
    if (id.length < 10) return "********";
    return `${id.slice(0, 4)}****${id.slice(-4)}`;
}

export function ReportForm({ initialUrl, allowAccountReporting, dashboardContext }: ReportFormProps) {
    const [websiteUrl, setWebsiteUrl] = useState(initialUrl);
    const [urlTouched, setUrlTouched] = useState(false);
    const [category, setCategory] = useState<ReportCategory | "">("");
    const [description, setDescription] = useState("");
    const [identity, setIdentity] = useState<ReportingIdentity>(
        allowAccountReporting ? "registered" : "anonymous",
    );
    const [consent, setConsent] = useState(false);
    const [isSubmitting, setIsSubmitting] = useState(false);
    const [submissionError, setSubmissionError] = useState("");
    const [createdReport, setCreatedReport] = useState<CreatedReport | null>(null);
    const [copyMessage, setCopyMessage] = useState("");

    const urlValidation = validateWebsiteUrl(websiteUrl);
    const trimmedDescription = description.trim();
    const descriptionValid = trimmedDescription.length >= MIN_DESCRIPTION_LENGTH
        && trimmedDescription.length <= MAX_DESCRIPTION_LENGTH;
    const canSubmit = urlValidation.valid
        && Boolean(category)
        && descriptionValid
        && consent
        && (identity === "anonymous" || allowAccountReporting)
        && !isSubmitting;
    const showUrlError = urlTouched && !urlValidation.valid;

    function clearSubmissionState() {
        setCreatedReport(null);
        setSubmissionError("");
        setCopyMessage("");
    }

    async function handleSubmit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        setUrlTouched(true);
        setSubmissionError("");

        if (!urlValidation.valid || !category || !descriptionValid || !consent) return;

        setIsSubmitting(true);
        try {
            let accessToken: string | undefined;
            if (identity === "registered") {
                if (!allowAccountReporting) return;
                const { data, error } = await createClient().auth.getSession();
                if (error || !data.session?.access_token) {
                    setSubmissionError("Sesi akun tidak tersedia. Silakan masuk kembali atau pilih laporan anonim.");
                    return;
                }
                accessToken = data.session.access_token;
            }

            const response = await fetch(reportsEndpoint(), {
                method: "POST",
                headers: {
                    "Content-Type": "application/json",
                    ...(accessToken ? { Authorization: `Bearer ${accessToken}` } : {}),
                },
                body: JSON.stringify({
                    url: urlValidation.url,
                    category,
                    description: trimmedDescription,
                }),
            });
            const payload = await response.json() as CreateReportResponse;

            if (!response.ok || !payload.success || !isCreatedReport(payload.data)) {
                setSubmissionError(
                    response.ok
                        ? "Laporan belum dapat dikirim. Silakan coba kembali."
                        : payload.message || "Laporan belum dapat dikirim. Silakan coba kembali.",
                );
                return;
            }

            setCreatedReport(payload.data);
        } catch {
            setSubmissionError("Layanan laporan tidak dapat dihubungi. Periksa koneksi lalu coba kembali.");
        } finally {
            setIsSubmitting(false);
        }
    }

    async function copyTrackingToken() {
        if (!createdReport) return;
        try {
            await navigator.clipboard.writeText(createdReport.tracking_token);
            setCopyMessage("Kode pelacakan berhasil disalin.");
        } catch {
            setCopyMessage("Kode belum dapat disalin. Silakan pilih dan salin kodenya secara manual.");
        }
    }

    if (createdReport) {
        return (
            <section className="report-success-panel" aria-live="polite">
                <span className="report-success-icon"><CheckCircle2 size={26} /></span>
                <p className="eyebrow">LAPORAN TERKIRIM</p>
                <h2>Laporan berhasil dikirim</h2>
                <p className="report-success-copy">
                    Laporanmu tercatat dengan status <strong>Menunggu Pemeriksaan</strong>.
                    Investigator akan meninjaunya; keberhasilan pengiriman bukan berarti isi laporan telah terbukti benar.
                </p>
                <dl className="report-success-details">
                    <div><dt>Nomor laporan</dt><dd>{maskReportId(createdReport.id)}</dd></div>
                    <div><dt>Status awal</dt><dd>Menunggu Pemeriksaan</dd></div>
                </dl>
                <label className="report-label" htmlFor="report-tracking-token">Simpan kode pelacakan ini</label>
                <div className="report-token-field">
                    <input
                        autoComplete="off"
                        id="report-tracking-token"
                        readOnly
                        value={createdReport.tracking_token}
                    />
                    <button className="button button-light" onClick={copyTrackingToken} type="button">
                        <Clipboard size={16} /> Salin
                    </button>
                </div>
                <p className="report-token-help">
                    Kode hanya ditampilkan setelah laporan berhasil dikirim. Simpan dengan aman lalu masukkan secara manual di halaman pelacakan. Kode tidak disertakan pada alamat halaman.
                </p>
                {copyMessage && <p className="report-copy-feedback" role="status">{copyMessage}</p>}
                <Link
                    className="button button-primary report-success-track"
                    href={dashboardContext ? "/dashboard/masyarakat/lacak" : "/lacak"}
                >
                    Buka Lacak Laporan <ArrowRight size={16} />
                </Link>
            </section>
        );
    }

    return (
        <form className="report-form" onSubmit={handleSubmit} noValidate>
            <section className="report-form-section" aria-labelledby="report-url-heading">
                <div className="report-section-heading">
                    <span className="report-step">01</span>
                    <div>
                        <h2 id="report-url-heading">Alamat Website</h2>
                        <p>Masukkan alamat lengkap website yang ingin kamu laporkan.</p>
                    </div>
                </div>
                <label className="report-label" htmlFor="report-website-url">Alamat Website <span aria-hidden="true">*</span></label>
                <input
                    autoComplete="url"
                    className={`report-input${showUrlError ? " has-error" : ""}`}
                    id="report-website-url"
                    inputMode="url"
                    maxLength={300}
                    onBlur={() => setUrlTouched(true)}
                    onChange={(event) => {
                        setWebsiteUrl(event.target.value);
                        clearSubmissionState();
                    }}
                    placeholder="https://contoh.com"
                    type="text"
                    value={websiteUrl}
                    aria-describedby={showUrlError ? "report-url-error" : "report-url-help"}
                    aria-invalid={showUrlError}
                    required
                />
                {showUrlError ? (
                    <p className="report-field-error" id="report-url-error" role="alert"><AlertCircle size={15} /> {urlValidation.message}</p>
                ) : (
                    <p className="report-field-help" id="report-url-help">Gunakan HTTP atau HTTPS. Maksimal 300 karakter; localhost, IP, kredensial, atau port tidak diterima.</p>
                )}
            </section>

            <section className="report-form-section" aria-labelledby="report-category-heading">
                <div className="report-section-heading">
                    <span className="report-step">02</span>
                    <div>
                        <h2 id="report-category-heading">Kategori Laporan</h2>
                        <p>Pilih kategori yang paling mendekati temuanmu.</p>
                    </div>
                </div>
                <fieldset className="report-category-fieldset">
                    <legend className="sr-only">Pilih kategori laporan</legend>
                    <div className="report-category-grid">
                        {categories.map((item) => (
                            <label className={`report-category-option${category === item.value ? " is-selected" : ""}`} key={item.value}>
                                <input
                                    checked={category === item.value}
                                    name="category"
                                    onChange={() => {
                                        setCategory(item.value);
                                        clearSubmissionState();
                                    }}
                                    required
                                    type="radio"
                                    value={item.value}
                                />
                                <span className="report-radio-mark" aria-hidden="true" />
                                <span className="report-category-copy">
                                    <strong>{item.label}</strong>
                                    <small>{item.description}</small>
                                </span>
                            </label>
                        ))}
                    </div>
                </fieldset>
                {!category && <p className="report-field-help">Pilih satu kategori untuk melanjutkan.</p>}
            </section>

            <section className="report-form-section" aria-labelledby="report-description-heading">
                <div className="report-section-heading">
                    <span className="report-step">03</span>
                    <div>
                        <h2 id="report-description-heading">Ceritakan Temuanmu</h2>
                        <p>Jelaskan hal yang kamu lihat dengan kalimat sederhana dan faktual.</p>
                    </div>
                </div>
                <label className="report-label" htmlFor="report-description">Ceritakan Temuanmu <span aria-hidden="true">*</span></label>
                <textarea
                    className="report-input report-textarea"
                    id="report-description"
                    maxLength={MAX_DESCRIPTION_LENGTH}
                    onChange={(event) => {
                        setDescription(event.target.value);
                        clearSubmissionState();
                    }}
                    placeholder="Jelaskan alasan website ini mencurigakan, bagaimana kamu menemukannya, atau pengalaman yang kamu alami..."
                    rows={6}
                    value={description}
                    aria-describedby="report-description-help report-description-count"
                    required
                />
                <div className="report-textarea-meta">
                    <p className="report-field-help" id="report-description-help">Tulis minimal 20 karakter dan hindari menyertakan informasi pribadi orang lain.</p>
                    <span id="report-description-count" aria-live="polite">{description.length}/{MAX_DESCRIPTION_LENGTH}</span>
                </div>
            </section>

            <section className="report-form-section" aria-labelledby="report-evidence-heading">
                <div className="report-section-heading">
                    <span className="report-step">04</span>
                    <div>
                        <h2 id="report-evidence-heading">Bukti Pendukung <span className="report-optional">Opsional</span></h2>
                        <p>Pengiriman lampiran belum tersedia pada formulir ini.</p>
                    </div>
                </div>
                <p className="report-field-help report-evidence-unavailable">
                    <FileText size={16} /> File tidak akan dikirim atau disimpan. Hindari memasukkan informasi pribadi maupun rahasia ke dalam deskripsi.
                </p>
            </section>

            <section className="report-form-section" aria-labelledby="report-identity-heading">
                <div className="report-section-heading">
                    <span className="report-step">05</span>
                    <div>
                        <h2 id="report-identity-heading">Identitas Pelapor</h2>
                        <p>Pilih cara kamu ingin menyampaikan laporan.</p>
                    </div>
                </div>
                <fieldset className="report-identity-fieldset">
                    <legend className="sr-only">Pilih identitas pelapor</legend>
                    <label className={`report-identity-option${identity === "anonymous" ? " is-selected" : ""}`}>
                        <input
                            checked={identity === "anonymous"}
                            name="identity"
                            onChange={() => {
                                setIdentity("anonymous");
                                clearSubmissionState();
                            }}
                            type="radio"
                            value="anonymous"
                        />
                        <span className="report-radio-mark" aria-hidden="true" />
                        <span className="report-identity-icon"><LockKeyhole size={18} /></span>
                        <span><strong>Laporkan secara anonim</strong><small>Nama dan akun tidak dicantumkan pada laporan ini.</small></span>
                    </label>
                    {allowAccountReporting && (
                        <label className={`report-identity-option${identity === "registered" ? " is-selected" : ""}`}>
                            <input
                                checked={identity === "registered"}
                                name="identity"
                                onChange={() => {
                                    setIdentity("registered");
                                    clearSubmissionState();
                                }}
                                type="radio"
                                value="registered"
                            />
                            <span className="report-radio-mark" aria-hidden="true" />
                            <span className="report-identity-icon"><UsersRound size={18} /></span>
                            <span><strong>Laporkan menggunakan akun</strong><small>Laporan dikaitkan dengan akun Masyarakat yang sedang masuk.</small></span>
                        </label>
                    )}
                </fieldset>
            </section>

            <section className="report-privacy-section" aria-labelledby="report-privacy-heading">
                <div className="report-privacy-heading">
                    <LockKeyhole size={18} />
                    <h2 id="report-privacy-heading">Jaga keamanan informasi</h2>
                </div>
                <p>Pastikan laporan berisi informasi yang benar dan bukti yang diperoleh secara sah. Jangan mengirimkan password, data pribadi, atau informasi sensitif milik orang lain.</p>
                <label className="report-consent-option">
                    <input checked={consent} onChange={(event) => { setConsent(event.target.checked); clearSubmissionState(); }} required type="checkbox" />
                    <span className="report-checkbox-mark" aria-hidden="true"><CheckCircle2 size={15} /></span>
                    <span>Informasi yang saya sampaikan benar berdasarkan pengetahuan saya. <strong>*</strong></span>
                </label>
                {!consent && <p className="report-field-help report-consent-help">Persetujuan diperlukan untuk mengirim laporan.</p>}
            </section>

            {submissionError && (
                <p className="report-submit-error" role="alert">
                    <AlertCircle size={17} /> {submissionError}
                </p>
            )}

            <div className="report-submit-area">
                <button className="button button-primary report-submit-button" disabled={!canSubmit} type="submit">
                    {isSubmitting ? <LoaderCircle className="loading-icon" size={17} /> : <Flag size={17} />}
                    {isSubmitting ? "Mengirim laporan..." : "Kirim Laporan"}
                </button>
                {!canSubmit && !isSubmitting && (
                    <p className="report-submit-hint">Lengkapi URL, kategori, deskripsi, dan persetujuan untuk mengirim laporan.</p>
                )}
            </div>
        </form>
    );
}
