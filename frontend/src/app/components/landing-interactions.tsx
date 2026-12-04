"use client";

import { useState, type FormEvent } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { ArrowRight, Menu, Search, ShieldCheck, X } from "lucide-react";

type SiteNavigationProps = {
    homePage?: boolean;
};

export function SiteHeader({ homePage = false }: SiteNavigationProps) {
    return (
        <header className="site-header" id={homePage ? "beranda" : undefined}>
            <div className="container header-inner">
                <Link className="brand" href={homePage ? "#beranda" : "/"} aria-label="LaporAman, beranda">
                    <span className="brand-mark"><ShieldCheck size={22} strokeWidth={2.2} /></span>
                    <span>Lapor<span className="brand-accent">Aman</span></span>
                </Link>
                <SiteNavigation homePage={homePage} />
                <div className="header-actions">
                    <Link className="login-link" href="/login">Masuk</Link>
                </div>
            </div>
        </header>
    );
}

export function SiteNavigation({ homePage = false }: SiteNavigationProps) {
    const [isOpen, setIsOpen] = useState(false);
    const homeHref = (section: string) => homePage ? `#${section}` : `/#${section}`;

    function closeMenu() {
        setIsOpen(false);
    }

    return (
        <>
            <button
                aria-expanded={isOpen}
                aria-label={isOpen ? "Tutup menu" : "Buka menu"}
                className="nav-toggle"
                onClick={() => setIsOpen((open) => !open)}
                type="button"
            >
                {isOpen ? <X size={21} /> : <Menu size={21} />}
            </button>
            <nav className={`site-nav${isOpen ? " is-open" : ""}`} aria-label="Navigasi utama">
                <Link href={homeHref("beranda")} onClick={closeMenu}>Beranda</Link>
                <Link href={homeHref("tentang")} onClick={closeMenu}>Tentang</Link>
                <Link href={homeHref("cara-kerja")} onClick={closeMenu}>Cara Kerja</Link>
                <Link className="mobile-nav-only mobile-login-link" href="/login" onClick={closeMenu}>Masuk</Link>
            </nav>
        </>
    );
}

export function WebsiteChecker() {
    const router = useRouter();
    const [website, setWebsite] = useState("");
    const [error, setError] = useState("");

    function handleSubmit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();

        const value = website.trim();
        if (!value) {
            setError("Masukkan alamat website yang ingin diperiksa.");
            return;
        }

        if (/\s/.test(value)) {
            setError("Alamat belum valid. Periksa kembali penulisan alamat website.");
            return;
        }

        const hasProtocol = /^[a-z][a-z\d+.-]*:/i.test(value);
        const candidate = hasProtocol ? value : `https://${value}`;

        try {
            const parsed = new URL(candidate);
            if (!(["http:", "https:"].includes(parsed.protocol)) || !parsed.hostname || parsed.username || parsed.password) {
                setError("Gunakan alamat website dengan format http:// atau https://.");
                return;
            }

            setError("");
            router.push(`/periksa?url=${encodeURIComponent(parsed.toString())}`);
        } catch {
            setError("Alamat belum valid. Periksa kembali penulisan alamat website.");
        }
    }

    return (
        <form className="checker-form" id="periksa-form" onSubmit={handleSubmit} noValidate>
            <label className="sr-only" htmlFor="website-url">Alamat website</label>
            <div className={`checker-field${error ? " has-error" : ""}`}>
                <Search className="checker-icon" size={19} aria-hidden="true" />
                <input
                    autoComplete="url"
                    id="website-url"
                    inputMode="url"
                    onChange={(event) => {
                        setWebsite(event.target.value);
                        if (error) setError("");
                    }}
                    placeholder="Contoh: namasitus.com"
                    type="text"
                    value={website}
                    aria-describedby={error ? "website-error" : undefined}
                    aria-invalid={Boolean(error)}
                />
                <button className="button button-primary checker-button" type="submit">
                    Periksa Website <ArrowRight size={16} />
                </button>
            </div>
            {error && <p className="field-error" id="website-error" role="alert">{error}</p>}
        </form>
    );
}