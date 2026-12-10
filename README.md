# LaporAman

**LaporAman** adalah platform web untuk pelaporan dan pemeriksaan website atau domain yang mencurigakan (seperti phishing, penipuan digital, dan situs berbahaya lainnya), dilengkapi dengan alur investigasi terstruktur serta integrasi analisis reputasi domain eksternal melalui VirusTotal API.

---

## Preview
<img width="1380" height="808" alt="image" src="https://github.com/user-attachments/assets/c709ab84-831a-4af1-b360-447f09186154" />

**Link Website:** https://laporaman-dev.vercel.app/

## Tujuan

- Menyediakan kanal pelaporan website mencurigakan yang mudah diakses oleh masyarakat.
- Membantu masyarakat melacak status tindak lanjut laporan secara transparan.
- Memberikan workspace khusus bagi **Investigator** untuk meninjau laporan, memetakan kandidat domain bermasalah, dan memeriksa indikator reputasi domain melalui VirusTotal.

---

## Fitur Utama

### Fitur Publik & Masyarakat
- **Pemeriksaan Website (`/periksa`)**: Memeriksa domain berdasarkan data laporan internal LaporAman.
- **Pelaporan Website (`/laporkan`)**: Mengirimkan laporan URL/domain mencurigakan beserta kategori dan deskripsi.
- **Pelacakan Laporan (`/lacak`)**: Melacak status laporan menggunakan kode pelacakan.
- **Dashboard Masyarakat (`/dashboard/masyarakat`)**: Melihat daftar laporan pribadi, detail laporan, dan mengelola profil.

### Fitur Investigator
- **Dashboard Investigator (`/dashboard/investigator`)**: Ringkasan statistik laporan, daftar laporan terbaru, dan kandidat domain.
- **Manajemen & Review Laporan (`/dashboard/investigator/laporan`)**: Filter, pagination, detail laporan, serta pembaruan status peninjauan dan catatan review.
- **Kandidat Domain (`/dashboard/investigator/kandidat/[domain]`)**: Agregasi laporan per domain, riwayat peninjauan, dan **Analisis Reputasi VirusTotal** (reputation score, statistik `malicious`, `suspicious`, `harmless`, `undetected`, `timeout`, dan waktu analisis terakhir).

---

## Tech Stack

- **Frontend**: Next.js 16, React 19, TypeScript, Tailwind CSS, Lucide React
- **Backend**: Go, Gin (`github.com/gin-gonic/gin`), `godotenv`
- **Database & Auth**: Supabase (PostgreSQL + Supabase Auth)
- **Integrasi Eksternal**: VirusTotal API v3 (`GET /api/v3/domains/{domain}`)

---

## Struktur Repository

```text
laporaman/
├── backend/                  # Backend API Go/Gin
│   ├── cmd/api/              # Entrypoint & environment loader
│   └── internal/
│       ├── handler/          # HTTP handlers
│       ├── investigator/     # Service & domain logic Investigator
│       ├── reports/          # Service pelaporan & pelacakan
│       ├── repository/       # Repository Supabase (REST/RPC)
│       ├── virustotal/       # HTTP client VirusTotal API v3
│       └── websitecheck/     # Validasi URL/domain & pengecekan internal
├── frontend/                 # Aplikasi web Next.js
│   └── src/
│       ├── app/              # App Router pages & komponen UI
│       └── lib/              # API client, validasi URL, konfigurasi Supabase
└── docs/                     # Dokumentasi teknis & integrasi
    └── VIRUSTOTAL_INTEGRATION.md
```

---

## Arsitektur Singkat

1. **Frontend (Next.js)** menangani UI publik dan dashboard terautentikasi menggunakan Supabase Auth (`anon` key).
2. **Backend (Go/Gin)** memvalidasi Bearer token pengguna ke Supabase Auth, menegakkan otorisasi role (`masyarakat` / `investigator`), mengakses database melalui Supabase Service Role, serta memanggil **VirusTotal API v3** secara server-side.
3. **API Key & Secret** (`VIRUSTOTAL_API_KEY`, `SUPABASE_SERVICE_ROLE_KEY`) hanya disimpan dan digunakan di backend.

---

## Prasyarat

- **Go** (versi 1.22+ direkomendasikan)
- **Node.js** (versi 20+ direkomendasikan) & **npm**
- Project **Supabase** aktif (URL, Anon Key, Service Role Key)
- **VirusTotal API Key** (opsional untuk menjalankan fitur dasar; wajib untuk fitur pemeriksaan VirusTotal)

---

## Cara Menjalankan Secara Lokal

### 1. Backend

```bash
cd backend
go run ./cmd/api
```

Server berjalan secara default di `http://localhost:8080` (health check: `GET /api/health`).

### 2. Frontend

```bash
cd frontend
npm install
npm run dev
```

Aplikasi berjalan di `http://localhost:3000`.

---

## Environment Variables

Jangan pernah menyertakan nilai secret ke dalam repository.

### Backend (`backend/.env`)
- `PORT` — Port HTTP server (opsional, default `8080`)
- `GIN_MODE` — Mode Gin (`release` untuk production)
- `FRONTEND_ORIGINS` — Daftar origin frontend yang diizinkan CORS (dipisah koma)
- `SUPABASE_URL` — URL project Supabase
- `SUPABASE_SERVICE_ROLE_KEY` — Service role key Supabase (**secret**)
- `VIRUSTOTAL_API_KEY` — API key VirusTotal v3 (**secret**)

### Frontend (`frontend/.env.local`)
- `NEXT_PUBLIC_API_URL` — Base URL backend API (contoh lokal: `http://localhost:8080/api/v1`)
- `NEXT_PUBLIC_SUPABASE_URL` — URL project Supabase
- `NEXT_PUBLIC_SUPABASE_ANON_KEY` — Anon/publishable key Supabase

---

## Testing

### Backend
```bash
cd backend
go test ./...
```

### Frontend
```bash
cd frontend
npm run lint
npx tsc --noEmit
npm run build
```

---

## Status Deployment

- **Status saat ini**: **Belum deployed** (berjalan di lingkungan lokal).
- **Target arsitektur deployment**: Frontend di **Vercel**, Backend di **Render**, dan Database/Auth di **Supabase**.

---

## Catatan Keamanan

- File `.env`, `.env.*`, dan `.env.local` diabaikan oleh `.gitignore` dan tidak boleh di-commit ke Git.
- `SUPABASE_SERVICE_ROLE_KEY` dan `VIRUSTOTAL_API_KEY` hanya boleh berada di environment backend dan tidak pernah diekspos ke bundle frontend atau log.
- Hasil VirusTotal berfungsi sebagai indikator reputasi eksternal dan bukan vonis final.
