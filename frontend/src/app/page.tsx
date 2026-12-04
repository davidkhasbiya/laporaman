import Link from "next/link";
import {
  AlertTriangle,
  ArrowRight,
  Bot,
  CircleCheck,
  FileWarning,
  Flag,
  Globe2,
  Link2,
  Search,
  ShieldCheck,
  ShieldQuestion,
} from "lucide-react";
import { SiteHeader, WebsiteChecker } from "./components/landing-interactions";

const features = [
  {
    title: "Periksa Website",
    description: "Masukkan alamat website yang terasa tidak meyakinkan untuk memulai pemeriksaan.",
    icon: Search,
  },
  {
    title: "Analisis Berbasis AI",
    description: "Pahami indikator yang ditemukan lewat penjelasan yang dirancang agar mudah dimengerti.",
    icon: Bot,
  },
  {
    title: "Laporkan Website",
    description: "Sampaikan informasi yang relevan agar laporan dapat ditinjau lebih lanjut.",
    icon: Flag,
  },
];

const steps = [
  "Masukkan alamat website yang ingin diperiksa.",
  "Pelajari hasil dan indikator yang tersedia.",
  "Kirim laporan jika menemukan hal yang mencurigakan.",
];

const categories = [
  { title: "Judi online", icon: FileWarning },
  { title: "Phishing", icon: ShieldQuestion },
  { title: "Penipuan digital", icon: AlertTriangle },
  { title: "Aktivitas ilegal lainnya", icon: Globe2 },
];

export default function Home() {
  return (
    <>
      <SiteHeader homePage />

      <main>
        <section className="hero-section">
          <div className="container hero-grid">
            <div className="hero-copy">
              <p className="eyebrow"><span className="eyebrow-dot" />RUANG AMAN UNTUK BERSAMA</p>
              <h1>Internet Lebih Aman <span>Dimulai dari Kita.</span></h1>
              <p className="hero-description">
                Bantu kenali website mencurigakan, pahami potensi risikonya, dan laporkan agar masyarakat lebih terlindungi.
              </p>
              <WebsiteChecker />
              <div className="hero-note">
                <ShieldQuestion size={17} aria-hidden="true" />
                <span>Pemeriksaan memberi indikasi awal, bukan keputusan hukum.</span>
              </div>
            </div>

            <div className="hero-visual" aria-label="Ilustrasi pemeriksaan keamanan website" role="img">
              <div className="visual-grid" />
              <div className="browser-window">
                <div className="browser-topbar">
                  <span className="browser-dots"><i /><i /><i /></span>
                  <span className="browser-address"><Link2 size={13} /> laporaman.id</span>
                </div>
                <div className="browser-content">
                  <div className="visual-shield"><ShieldCheck size={48} strokeWidth={1.6} /></div>
                  <p className="visual-kicker">KENALI, PAHAMI, LAPORKAN</p>
                  <p className="visual-title">Lebih waspada<br />di ruang digital</p>
                  <div className="visual-rule"><span /></div>
                  <div className="visual-footer"><span><CircleCheck size={15} /> Langkah awal dimulai dari kita</span><ArrowRight size={16} /></div>
                </div>
              </div>
              <div className="visual-stamp"><ShieldCheck size={19} /><span>Ruang digital<br /><strong>lebih terjaga</strong></span></div>
              <div className="visual-orbit orbit-one" />
              <div className="visual-orbit orbit-two" />
            </div>
          </div>
        </section>

        <section className="intro-section section-pad" id="tentang">
          <div className="container intro-grid">
            <div>
              <p className="eyebrow">TENTANG LAPORAMAN</p>
              <h2>Internet yang lebih aman tumbuh dari kepedulian bersama.</h2>
            </div>
            <div className="intro-copy">
              <p>Website yang terlihat meyakinkan belum tentu selalu dapat dipercaya. Di sisi lain, sesuatu yang terasa asing juga belum tentu bermasalah.</p>
              <p>LaporAman membantu masyarakat mengenali informasi awal dan menyampaikan laporan, supaya setiap temuan bisa ditinjau dengan lebih cermat.</p>
              <span className="intro-signature"><ShieldCheck size={18} /> Waspada tanpa prasangka</span>
            </div>
          </div>
        </section>

        <section className="features-section section-pad" id="fitur">
          <div className="container">
            <div className="section-heading">
              <p className="eyebrow">YANG BISA KAMU LAKUKAN</p>
              <h2>Langkah sederhana, dampak bersama.</h2>
              <p>Kenali informasi, pahami konteks, lalu ambil langkah yang sesuai.</p>
            </div>
            <div className="feature-grid">
              {features.map(({ title, description, icon: Icon }, index) => (
                <article className="feature-item" key={title}>
                  <div className="feature-topline"><span>0{index + 1}</span><Icon size={22} strokeWidth={1.8} /></div>
                  <h3>{title}</h3>
                  <p>{description}</p>
                  {index === 0 && <Link className="text-link" href="#periksa-form">Mulai periksa <ArrowRight size={15} /></Link>}
                </article>
              ))}
            </div>
          </div>
        </section>

        <section className="steps-section section-pad" id="cara-kerja">
          <div className="container steps-grid">
            <div className="steps-heading">
              <p className="eyebrow">CARA KERJA</p>
              <h2>Tiga langkah yang mudah diikuti.</h2>
              <p>Mulai dari rasa ingin tahu, lanjutkan dengan informasi yang tersedia.</p>
              <Link className="text-link" href="#periksa-form">Coba periksa website <ArrowRight size={15} /></Link>
            </div>
            <ol className="steps-list">
              {steps.map((step, index) => (
                <li key={step}>
                  <span className="step-number">0{index + 1}</span>
                  <span className="step-copy">{step}</span>
                  {index < steps.length - 1 && <span className="step-connector" aria-hidden="true" />}
                </li>
              ))}
            </ol>
          </div>
        </section>

        <section className="category-section section-pad" id="kategori">
          <div className="container category-layout">
            <div className="category-heading">
              <p className="eyebrow">KENALI KATEGORINYA</p>
              <h2>Beragam bentuk, satu langkah awal: periksa dengan cermat.</h2>
            </div>
            <div className="category-content">
              <ul className="category-list">
                {categories.map(({ title, icon: Icon }) => (
                  <li key={title}><Icon size={19} /><span>{title}</span><ArrowRight size={15} className="category-arrow" /></li>
                ))}
              </ul>
              <p className="category-note">Kategori ini bukan penetapan bahwa sebuah website melanggar hukum. Setiap temuan perlu dilihat berdasarkan informasi dan konteksnya.</p>
            </div>
          </div>
        </section>

        <section className="cta-section" id="periksa">
          <div className="container cta-inner">
            <div className="cta-icon"><ShieldCheck size={25} /></div>
            <div className="cta-copy">
              <h2>Jadilah Bagian dari Internet yang Lebih Aman.</h2>
              <p>Mulai dari satu laporan, kita bisa membantu meningkatkan kewaspadaan bersama.</p>
            </div>
            <Link className="button button-light" href="#periksa-form">Periksa Website Sekarang <ArrowRight size={16} /></Link>
          </div>
        </section>
      </main>

      <footer className="site-footer">
        <div className="container footer-main">
          <div className="footer-about">
            <Link className="brand footer-brand" href="#beranda">
              <span className="brand-mark"><ShieldCheck size={21} strokeWidth={2.2} /></span>
              <span>Lapor<span className="brand-accent">Aman</span></span>
            </Link>
            <p>Internet Lebih Aman Dimulai dari Kita.</p>
          </div>
          <nav className="footer-nav" aria-label="Navigasi footer">
            <Link href="#beranda">Beranda</Link>
            <Link href="#tentang">Tentang</Link>
            <Link href="#cara-kerja">Cara Kerja</Link>
            <Link href="/login">Masuk</Link>
          </nav>
          <p className="footer-disclaimer"><ShieldQuestion size={17} /> Hasil pemeriksaan merupakan indikasi awal dan bukan keputusan hukum.</p>
        </div>
        <div className="container footer-bottom"><span>© LaporAman</span><span>Dibangun untuk ruang digital yang lebih peduli.</span></div>
      </footer>
    </>
  );
}
