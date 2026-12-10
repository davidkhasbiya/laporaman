"use client";

import { useState, type FormEvent } from "react";
import Link from "next/link";
import {
    AlertCircle,
    ArrowRight,
    Globe2,
    LoaderCircle,
    Search,
    ShieldAlert,
} from "lucide-react";
import { validateWebsiteUrl } from "@/lib/url-validation";

type CheckStatus = "risky" | "needs_review" | "no_indicator";
type SourceStatus = "checked" | "unavailable";

type InternalReports = {
    total_reports: number;
    verified_reports: number;
    unverified_reports: number;
    verified_categories: string[];
    unverified_categories: string[];
};

type CheckSource = {
    name: string;
    kind: string;
    status: SourceStatus;
    summary: string;
    checked_at?: string;
    risk_detected?: boolean;
    indicators?: string[];
    internal_reports?: InternalReports;
};

type WebsiteCheckResult = {
    domain: string;
    status: CheckStatus;
    reasons: string[];
    checked_at: string;
    sources: CheckSource[];
};

type CheckApiResponse = {
    success: boolean;
    message: string;
    data?: WebsiteCheckResult;
};

type WebsiteCheckingFormProps = {
    initialUrl: string;
};

type AnalysisResultPanelProps = {
    result: WebsiteCheckResult | null;
    isLoading: boolean;
    submittedUrl: string;
    requestError: string;
};

const checkLabels: Record<CheckStatus, string> = {
    risky: "Ditemukan indikator berisiko",
    needs_review: "Perlu ditinjau lebih lanjut",
    no_indicator: "Belum ditemukan indikator",
};

const categoryLabels: Record<string, string> = {
    online_gambling: "Judi online",
    phishing: "Phishing",
    digital_fraud: "Penipuan digital",
    other: "Lainnya",
};

function isCheckResult(value: unknown): value is WebsiteCheckResult {
    if (!value || typeof value !== "object") return false;
    const result = value as Record<string, unknown>;
    return typeof result.domain === "string"
        && (result.status === "risky" || result.status === "needs_review" || result.status === "no_indicator")
        && Array.isArray(result.reasons)
        && typeof result.checked_at === "string"
        && Array.isArray(result.sources);
}

function formatCheckedAt(value: string): string {
    const date = new Date(value);
    if (Number.isNaN(date.getTime())) return value;
    return new Intl.DateTimeFormat("id-ID", {
        dateStyle: "medium",
        timeStyle: "short",
    }).format(date);
}

export function WebsiteCheckingForm({ initialUrl }: WebsiteCheckingFormProps) {
    const [url, setUrl] = useState(initialUrl);
    const [error, setError] = useState("");
    const [requestError, setRequestError] = useState("");
    const [isLoading, setIsLoading] = useState(false);
    const [submittedUrl, setSubmittedUrl] = useState("");
    const [result, setResult] = useState<WebsiteCheckResult | null>(null);

    async function handleSubmit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        if (isLoading) return;

        const validation = validateWebsiteUrl(url);
        if (!validation.valid) {
            setError(validation.message);
            setSubmittedUrl("");
            setResult(null);
            setRequestError("");
            return;
        }

        setError("");
        setRequestError("");
        setResult(null);
        setIsLoading(true);
        setSubmittedUrl(validation.url);

        try {
            const rawBase = (process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080/api/v1")
                .replace(/\/+$/, "");
            const apiBase = rawBase.endsWith("/api/v1") ? rawBase : `${rawBase}/api/v1`;
            const response = await fetch(`${apiBase}/check`, {
                method: "POST",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify({ url: validation.url }),
            });
            const payload = await response.json() as CheckApiResponse;

            if (!response.ok || !payload.success || !isCheckResult(payload.data)) {
                throw new Error(payload.message || "Pemeriksaan belum dapat dilakukan. Silakan coba kembali.");
            }
            setResult(payload.data);
        } catch (caughtError) {
            setRequestError(
                caughtError instanceof TypeError
                    ? "Tidak dapat terhubung ke layanan pemeriksaan. Pastikan backend tersedia lalu coba kembali."
                    : caughtError instanceof Error
                        ? caughtError.message
                        : "Terjadi kesalahan saat memeriksa website. Silakan coba kembali.",
            );
        } finally {
            setIsLoading(false);
        }
    }

    return (
        <div className="check-primary-column">
            <section className="check-form-panel" aria-labelledby="url-form-title">
                <div className="check-form-title-row">
                    <span className="check-form-icon"><Search size={20} /></span>
                    <div>
                        <h2 id="url-form-title">Alamat website</h2>
                        <p>Gunakan alamat lengkap dengan HTTP atau HTTPS.</p>
                    </div>
                </div>
                <form className="check-url-form" id="check-form" onSubmit={handleSubmit} noValidate>
                    <label htmlFor="check-website-url">URL website</label>
                    <div className={`check-url-field${error ? " has-error" : ""}`}>
                        <Globe2 size={19} aria-hidden="true" />
                        <input
                            autoComplete="url"
                            id="check-website-url"
                            inputMode="url"
                            onChange={(event) => {
                                setUrl(event.target.value);
                                if (error) setError("");
                            }}
                            placeholder="Contoh: https://contoh.com"
                            type="text"
                            value={url}
                            aria-describedby={error ? "check-url-error" : "check-url-hint"}
                            aria-invalid={Boolean(error)}
                        />
                    </div>
                    {error ? (
                        <p className="check-url-error" id="check-url-error" role="alert">
                            <AlertCircle size={16} /> {error}
                        </p>
                    ) : (
                        <p className="check-url-hint" id="check-url-hint">
                            Maksimal 300 karakter. URL dengan IP, localhost, kredensial, atau port tidak diterima.
                        </p>
                    )}
                    <button className="button button-primary check-submit" disabled={isLoading} type="submit">
                        {isLoading ? <LoaderCircle className="loading-icon" size={17} /> : <Search size={17} />}
                        {isLoading ? "Memeriksa website..." : "Periksa Website"}
                    </button>
                </form>
            </section>

            <AnalysisResultPanel
                result={result}
                isLoading={isLoading}
                submittedUrl={submittedUrl}
                requestError={requestError}
            />
        </div>
    );
}

export function AnalysisResultPanel({
    result,
    isLoading,
    submittedUrl,
    requestError,
}: AnalysisResultPanelProps) {
    if (isLoading) {
        return (
            <section className="analysis-panel" aria-live="polite" aria-busy="true">
                <div className="analysis-loading">
                    <LoaderCircle className="loading-icon" size={21} />
                    <span>Memeriksa data laporan yang tersedia...</span>
                </div>
            </section>
        );
    }

    if (!result) {
        return (
            <section className="analysis-panel" aria-labelledby="analysis-panel-title" aria-live="polite">
                <div className={`analysis-empty-icon${requestError ? " analysis-error-icon" : ""}`}>
                    {requestError ? <AlertCircle size={23} /> : <ShieldAlert size={23} />}
                </div>
                <div className="analysis-empty-copy">
                    <p className="eyebrow">HASIL PEMERIKSAAN</p>
                    <h2 id="analysis-panel-title">
                        {requestError ? "Pemeriksaan belum berhasil" : "Siap memeriksa website"}
                    </h2>
                    <p>
                        {requestError
                            ? requestError
                            : submittedUrl
                                ? "Belum ada hasil pemeriksaan untuk alamat ini."
                                : "Masukkan alamat website untuk memeriksa indikator dari sumber yang tersedia."}
                    </p>
                    <Link className="text-link" href="/laporkan">
                        Laporkan website mencurigakan <ArrowRight size={15} />
                    </Link>
                </div>
            </section>
        );
    }

    return (
        <section className="analysis-panel analysis-populated" aria-labelledby="analysis-panel-title" aria-live="polite">
            <p className="eyebrow">HASIL PEMERIKSAAN</p>
            <h2 id="analysis-panel-title">Ringkasan pemeriksaan</h2>
            <code className="analysis-url">{result.domain}</code>
            <p className={`risk-label risk-${result.status}`}>
                <span aria-hidden="true" /> {checkLabels[result.status]}
            </p>
            <p className="analysis-checked-at">Diperiksa {formatCheckedAt(result.checked_at)}</p>
            <ul className="analysis-reasons">
                {result.reasons.map((reason, index) => <li key={`${reason}-${index}`}>{reason}</li>)}
            </ul>

            <div className="analysis-sources">
                <h3>Sumber pemeriksaan</h3>
                {result.sources.map((source) => (
                    <article className="analysis-source" key={`${source.kind}-${source.name}`}>
                        <div className="analysis-source-heading">
                            <strong>{source.name}</strong>
                            <span className={`source-status source-${source.status}`}>
                                {source.status === "checked" ? "Diperiksa" : "Tidak tersedia"}
                            </span>
                        </div>
                        <p>{source.summary}</p>
                        {source.internal_reports && (
                            <>
                                <p className="analysis-source-counts">
                                    {source.internal_reports.verified_reports} terverifikasi
                                    {" · "}
                                    {source.internal_reports.unverified_reports} belum terverifikasi
                                    {" · "}
                                    {source.internal_reports.total_reports} total laporan
                                </p>
                                {(source.internal_reports.verified_categories.length > 0
                                    || source.internal_reports.unverified_categories.length > 0) && (
                                    <div className="analysis-source-categories">
                                        {source.internal_reports.verified_categories.map((category) => (
                                            <span key={`verified-${category}`}>
                                                {categoryLabels[category] || category} · terverifikasi
                                            </span>
                                        ))}
                                        {source.internal_reports.unverified_categories.map((category) => (
                                            <span key={`unverified-${category}`}>
                                                {categoryLabels[category] || category} · belum diverifikasi
                                            </span>
                                        ))}
                                    </div>
                                )}
                            </>
                        )}
                        {source.indicators && source.indicators.length > 0 && (
                            <ul className="analysis-source-indicators">
                                {source.indicators.map((indicator) => <li key={indicator}>{indicator}</li>)}
                            </ul>
                        )}
                    </article>
                ))}
            </div>
            {result.status === "no_indicator" && (
                <p className="analysis-recommendation">
                    Belum ditemukan indikator pada sumber yang berhasil diperiksa. Ini bukan jaminan website aman.
                </p>
            )}
            <Link className="text-link" href="/laporkan">
                Laporkan website <ArrowRight size={15} />
            </Link>
        </section>
    );
}
