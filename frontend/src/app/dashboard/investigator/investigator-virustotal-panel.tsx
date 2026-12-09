"use client";

import { useState, type FormEvent } from "react";
import { AlertCircle, LoaderCircle, RotateCcw, Search, ShieldAlert } from "lucide-react";
import {
  checkInvestigatorVirusTotal,
  type VirusTotalCheckResult,
} from "../../../lib/api/investigator-dashboard";
import { createClient } from "../../../lib/supabase/client";

function formatAnalysisDate(value: string | null) {
  if (!value) return "Tidak tersedia";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "Tidak tersedia";
  return new Intl.DateTimeFormat("id-ID", {
    dateStyle: "medium",
    timeStyle: "short",
  }).format(date);
}

export default function InvestigatorVirusTotalPanel({
  initialDomain,
}: {
  initialDomain: string;
}) {
  const [domainInput, setDomainInput] = useState(initialDomain);
  const [result, setResult] = useState<VirusTotalCheckResult | null>(null);
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState("");
  const [retryable, setRetryable] = useState(false);

  async function runCheck(targetDomain: string) {
    const trimmed = targetDomain.trim();
    if (!trimmed) {
      setError("Masukkan nama domain yang ingin diperiksa.");
      setRetryable(false);
      return;
    }

    setIsLoading(true);
    setError("");
    setRetryable(false);
    setResult(null);

    try {
      const { data: sessionData, error: sessionError } = await createClient().auth.getSession();
      const accessToken = sessionData.session?.access_token;
      if (sessionError || !accessToken) {
        setError("Sesi akun tidak tersedia. Silakan masuk kembali.");
        setRetryable(false);
        return;
      }

      const outcome = await checkInvestigatorVirusTotal(accessToken, trimmed);
      if (!outcome.ok) {
        setError(outcome.message);
        setRetryable(outcome.retryable);
        return;
      }

      setResult(outcome.data);
    } catch {
      setError("Pemeriksaan VirusTotal gagal diproses. Silakan coba lagi.");
      setRetryable(true);
    } finally {
      setIsLoading(false);
    }
  }

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    void runCheck(domainInput);
  }

  return (
    <section className="investigator-dashboard-section" aria-labelledby="virustotal-heading">
      <div className="investigator-section-heading">
        <div>
          <h2 id="virustotal-heading">Analisis Reputasi VirusTotal</h2>
          <p>Periksa indikator reputasi domain dari VirusTotal API sebagai referensi investigasi.</p>
        </div>
      </div>

      <form
        onSubmit={handleSubmit}
        className="flex flex-col gap-3 sm:flex-row sm:items-end"
      >
        <div className="flex-1">
          <label
            htmlFor="virustotal-domain-input"
            className="mb-1 block text-sm font-medium"
          >
            Domain target
          </label>
          <input
            id="virustotal-domain-input"
            type="text"
            value={domainInput}
            onChange={(e) => setDomainInput(e.target.value)}
            placeholder="contoh: example.com"
            disabled={isLoading}
            className="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 focus:border-slate-500 focus:outline-none disabled:opacity-60"
          />
        </div>
        <button
          type="submit"
          disabled={isLoading}
          className="inline-flex items-center justify-center gap-2 rounded-lg bg-slate-900 px-4 py-2 text-sm font-medium text-white transition hover:bg-slate-800 disabled:cursor-not-allowed disabled:opacity-60"
        >
          {isLoading ? (
            <>
              <LoaderCircle size={16} className="animate-spin" />
              Memeriksa...
            </>
          ) : (
            <>
              <Search size={16} />
              Periksa dengan VirusTotal
            </>
          )}
        </button>
      </form>

      {error ? (
        <div
          className="mt-4 flex flex-col gap-3 rounded-lg border border-red-200 bg-red-50 p-4 text-sm text-red-800 sm:flex-row sm:items-center sm:justify-between"
          role="alert"
        >
          <div className="flex items-start gap-2">
            <AlertCircle size={18} className="mt-0.5 shrink-0" />
            <span>{error}</span>
          </div>
          {retryable && (
            <button
              type="button"
              onClick={() => void runCheck(domainInput)}
              disabled={isLoading}
              className="inline-flex shrink-0 items-center gap-1.5 rounded-md border border-red-300 bg-white px-3 py-1.5 text-xs font-medium text-red-800 hover:bg-red-100 disabled:opacity-60"
            >
              <RotateCcw size={14} />
              Coba lagi
            </button>
          )}
        </div>
      ) : null}

      {result ? (
        <div className="mt-4 space-y-4 rounded-xl border border-slate-200 bg-slate-50 p-4">
          <div className="flex flex-wrap items-center justify-between gap-2 border-b border-slate-200 pb-3">
            <div>
              <span className="text-xs font-medium uppercase tracking-wide text-slate-500">
                Domain
              </span>
              <p className="text-base font-semibold text-slate-900">{result.domain}</p>
            </div>
            <div className="flex flex-wrap gap-4 text-sm">
              <div>
                <span className="text-xs text-slate-500">Reputation Score</span>
                <p className="font-semibold text-slate-900">
                  {result.reputation !== null ? result.reputation : "Tidak tersedia"}
                </p>
              </div>
              <div>
                <span className="text-xs text-slate-500">Waktu Analisis Terakhir</span>
                <p className="font-medium text-slate-900">
                  {formatAnalysisDate(result.lastAnalysisDate)}
                </p>
              </div>
            </div>
          </div>

          <div className="grid grid-cols-2 gap-3 sm:grid-cols-5">
            <div className="rounded-lg border border-red-200 bg-white p-3">
              <span className="text-xs font-medium text-red-700">Malicious</span>
              <p className="mt-1 text-lg font-bold text-red-800">
                {result.stats ? result.stats.malicious : "Tidak tersedia"}
              </p>
            </div>
            <div className="rounded-lg border border-amber-200 bg-white p-3">
              <span className="text-xs font-medium text-amber-700">Suspicious</span>
              <p className="mt-1 text-lg font-bold text-amber-800">
                {result.stats ? result.stats.suspicious : "Tidak tersedia"}
              </p>
            </div>
            <div className="rounded-lg border border-emerald-200 bg-white p-3">
              <span className="text-xs font-medium text-emerald-700">Harmless</span>
              <p className="mt-1 text-lg font-bold text-emerald-800">
                {result.stats ? result.stats.harmless : "Tidak tersedia"}
              </p>
            </div>
            <div className="rounded-lg border border-slate-200 bg-white p-3">
              <span className="text-xs font-medium text-slate-600">Undetected</span>
              <p className="mt-1 text-lg font-bold text-slate-800">
                {result.stats ? result.stats.undetected : "Tidak tersedia"}
              </p>
            </div>
            <div className="rounded-lg border border-slate-200 bg-white p-3">
              <span className="text-xs font-medium text-slate-600">Timeout</span>
              <p className="mt-1 text-lg font-bold text-slate-800">
                {result.stats ? result.stats.timeout : "Tidak tersedia"}
              </p>
            </div>
          </div>

          <p className="flex items-start gap-2 text-xs text-slate-600">
            <ShieldAlert size={15} className="mt-0.5 shrink-0 text-slate-500" />
            <span>
              Hasil VirusTotal merupakan indikator reputasi eksternal dan bukan vonis final.
              Gunakan bersama bukti laporan internal sebelum menentukan status akhir.
            </span>
          </p>
        </div>
      ) : null}
    </section>
  );
}
