# LaporAman 🛡️

**Internet Lebih Aman Dimulai dari Kita.**

LaporAman adalah platform pemeriksaan dan pelaporan website mencurigakan berbasis AI yang membantu masyarakat mengenali indikasi website berbahaya, seperti judi online, phishing, dan penipuan digital.

Melalui pemeriksaan website, analisis AI, dan pelaporan masyarakat, LaporAman bertujuan meningkatkan kesadaran serta mendorong kolaborasi dalam menciptakan lingkungan internet yang lebih aman.

> LaporAman membantu mengenali indikasi risiko website. Hasil pemeriksaan bukan keputusan hukum dan tidak menjamin suatu website sepenuhnya aman.

---

## 🎯 Latar Belakang

Internet memberikan banyak kemudahan, tetapi juga menjadi tempat berkembangnya berbagai aktivitas ilegal dan penipuan digital.

Masyarakat sering kesulitan membedakan website yang terpercaya dengan website yang berpotensi membahayakan. Selain itu, belum semua orang mengetahui cara melaporkan website mencurigakan dengan informasi yang terstruktur.

LaporAman hadir untuk membantu masyarakat melakukan pemeriksaan awal dan menyampaikan laporan melalui satu platform yang mudah digunakan.

## ✨ Fitur Utama

| Fitur | Deskripsi |
|---|---|
| Pemeriksaan Website | Memeriksa alamat website untuk menemukan indikasi mencurigakan. |
| Analisis AI | Membantu menjelaskan hasil pemeriksaan menggunakan bahasa yang mudah dipahami. |
| Pelaporan Masyarakat | Memungkinkan pengguna melaporkan website yang diduga melakukan aktivitas ilegal. |
| Bukti Laporan | Mendukung penyertaan informasi dan bukti yang relevan. |
| Pelacakan Laporan | Membantu pengguna mengetahui perkembangan laporan. |
| Dashboard Investigator | Membantu petugas meninjau dan mengelola laporan yang masuk. |

## 🎯 Kategori Website

LaporAman berfokus pada beberapa kategori:

- Judi online.
- Phishing atau pencurian informasi.
- Penipuan digital.
- Aktivitas ilegal lainnya yang relevan dan didukung informasi.

## 🛠️ Tech Stack

### Frontend
- Next.js
- TypeScript
- Tailwind CSS
- shadcn/ui
- Lucide React

### Backend
- Golang
- Gin Framework
- PostgreSQL

### Database & Authentication
- Supabase
- Supabase Auth
- Supabase Storage

### AI & Website Intelligence
- Gemini API
- RDAP dan DNS
- Layanan pemeriksaan website eksternal sesuai ketersediaan dan batas penggunaan.

### Deployment
- Vercel — Frontend
- Render — Backend

## 🏗️ Project Structure

```text
laporaman/
│
├── frontend/                 # Aplikasi frontend
│
├── backend/                  # REST API menggunakan Go
│
├── docs/                     # Dokumentasi proyek
│   ├── PRD.md
│   ├── DESIGN.md
│   ├── DESIGN_SYSTEM.md
│   ├── TECHNICAL_PLAN.md
│   └── AI_USAGE.md
│
├── .gitignore
└── README.md
```

## 🚀 Getting Started

Petunjuk berikut akan dilengkapi seiring implementasi aplikasi.

### Prerequisites

Pastikan perangkat sudah memiliki:

- Node.js dan npm.
- Golang.
- Git.
- Akun Supabase.

### Installation

Clone repository:

```bash
git clone <REPOSITORY_URL>
cd laporaman
```

### Frontend

```bash
cd frontend
npm install
npm run dev
```

Frontend akan berjalan pada:

```text
http://localhost:3000
```

### Backend

```bash
cd backend
go mod download
go run ./cmd/api
```

Alamat backend mengikuti konfigurasi port pada environment variable `PORT`.

> Perintah menjalankan backend akan disesuaikan dengan struktur implementasi yang digunakan.

## 🔐 Environment Variables

Simpan konfigurasi rahasia pada file `.env` dan jangan pernah mengunggahnya ke repository publik.

Contoh konfigurasi frontend:

```env
NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1
NEXT_PUBLIC_SUPABASE_URL=
NEXT_PUBLIC_SUPABASE_ANON_KEY=
```

Contoh konfigurasi backend:

```env
PORT=8080
SUPABASE_URL=
SUPABASE_SERVICE_ROLE_KEY=
GEMINI_API_KEY=
FRONTEND_ORIGINS=http://localhost:3000
GOOGLE_SAFE_BROWSING_API_KEY=
VIRUSTOTAL_API_KEY=
```

**Catatan keamanan:**
- Jangan membagikan API key atau service role key.
- `SUPABASE_SERVICE_ROLE_KEY` hanya boleh digunakan di backend.
- `FRONTEND_ORIGINS` adalah daftar origin frontend yang dipisahkan koma, tanpa wildcard.
- Pemeriksaan saat ini belum mengintegrasikan Google Safe Browsing atau VirusTotal; API key opsional tersebut belum digunakan dan tidak membuat provider dianggap tersedia.
- Backend memuat `backend/.env` saat dijalankan dari root repository atau folder `backend`. Environment yang sudah disediakan proses memiliki prioritas atas nilai dalam file.
- Jangan menyimpan kredensial pengguna dalam repository.

Pemeriksaan domain tersedia di `POST http://localhost:8080/api/v1/check`.
Migration database
[`20261202103600_website_check_domain_reports.sql`](docs/migrations/20261202103600_website_check_domain_reports.sql)
belum dijalankan otomatis. Untuk menerapkannya, buka Supabase Dashboard >
**SQL Editor**, buat query baru, salin isi file migration tersebut, tinjau
perubahannya, lalu jalankan secara manual. Jika tabel `reports` sudah pernah
dibuat di project Supabase, pastikan skemanya sesuai sebelum menjalankan
migration. Jangan menaruh `SUPABASE_SERVICE_ROLE_KEY` di frontend.

Riwayat dan pembaruan status peninjauan Investigator memerlukan migration
[`20261203134000_create_report_review_history.sql`](docs/migrations/20261203134000_create_report_review_history.sql).
Jalankan migration tersebut secara manual di **SQL Editor** pada proyek Supabase
yang sama sebelum menggunakan detail dan tindakan review Investigator. Pastikan
migration profil dan laporan sudah diterapkan terlebih dahulu. Migration tidak
dijalankan otomatis oleh aplikasi dan tidak mengubah policy RLS `reports`.

## 📚 Documentation

Dokumentasi pengembangan LaporAman:

| Dokumen | Deskripsi |
|---|---|
| [PRD](docs/PRD.md) | Kebutuhan dan ruang lingkup produk |
| [Design](docs/DESIGN.md) | Konsep dan rancangan antarmuka |
| [Design System](docs/DESIGN_SYSTEM.md) | Warna, typography, ikon, dan pedoman visual |
| [Technical Plan](docs/TECHNICAL_PLAN.md) | Arsitektur dan perencanaan teknis |
| [AI Usage](docs/AI_USAGE.md) | Dokumentasi penggunaan AI selama pengembangan |

## ⚠️ Disclaimer

LaporAman merupakan alat bantu pemeriksaan dan pelaporan awal.

- Hasil analisis AI dapat memiliki keterbatasan dan kemungkinan kesalahan.
- Website yang tidak menunjukkan indikator risiko belum tentu sepenuhnya aman.
- Status pemeriksaan internal LaporAman bukan keputusan resmi pemerintah atau penyelenggara kompetisi.
- Pengguna dianjurkan untuk tidak mengakses website yang mencurigakan atau memberikan informasi pribadi dan kredensial.
- Pemeriksaan dilakukan melalui mekanisme yang sah dan tidak melibatkan peretasan atau tindakan tanpa izin.

## 👨‍💻 Development

LaporAman dikembangkan secara individu untuk mengikuti **Hackathon Berantas Web Ilegal di Indo — IMPHNEN 2026**.

Proyek ini dikembangkan dengan dukungan AI sebagai alat bantu dalam proses perencanaan, pemrograman, dan evaluasi. Seluruh implementasi tetap ditinjau dan diuji selama pengembangan.

---

**LaporAman — Internet Lebih Aman Dimulai dari Kita.**