# Technical Plan
## LaporAman

**Product:** LaporAman  
**Tagline:** Internet Lebih Aman Dimulai dari Kita.  
**Development Type:** Solo Hackathon Project

---

## 1. Technology Stack

| Layer | Technology |
|---|---|
| Frontend | Next.js + TypeScript |
| Styling | Tailwind CSS |
| UI Components | shadcn/ui |
| Backend | Golang + Gin |
| Database | Supabase PostgreSQL |
| Authentication | Supabase Auth |
| File Storage | Supabase Storage |
| AI Analysis | Gemini API |
| Domain Information | RDAP / DNS |
| Website Intelligence | urlscan.io dan sumber intelijen relevan |
| Frontend Deployment | Vercel |
| Backend Deployment | Render |

**Development Principle:** Prioritize free-tier services and avoid unnecessary infrastructure costs.

## 2. System Architecture

LaporAman menggunakan arsitektur client-server dengan REST API.

### Architecture Overview

```text
                  USER
                    |
                    v
          NEXT.JS FRONTEND
                VERCEL
                    |
                    | HTTPS / REST API
                    v
           GO + GIN BACKEND
                 RENDER
                    |
          +---------+---------+
          |         |         |
          v         v         v
       SUPABASE   GEMINI    EXTERNAL
       DATABASE    API     INTELLIGENCE
       AUTH
       STORAGE
```

### Component Responsibilities

**Frontend**
- Menampilkan halaman aplikasi.
- Mengelola interaksi pengguna.
- Mengirim request ke backend.
- Menampilkan hasil analisis dan laporan.

**Backend**
- Menyediakan REST API.
- Memvalidasi request.
- Memverifikasi autentikasi dan role pengguna.
- Memproses pemeriksaan URL.
- Mengintegrasikan layanan AI.
- Mengelola laporan dan bukti.
- Menghubungkan frontend dengan Supabase.

**Supabase**
- Menyimpan data pengguna dan laporan.
- Menangani autentikasi.
- Menyimpan file bukti.

**External Services**
- Menyediakan informasi domain dan DNS.
- Memberikan informasi intelijen website.
- Membantu analisis menggunakan AI.

## 3. Repository Structure

```text
laporaman/
├── frontend/
│   ├── app/
│   ├── components/
│   ├── lib/
│   ├── public/
│   └── package.json
│
├── backend/
│   ├── cmd/
│   │   └── api/
│   │       └── main.go
│   ├── internal/
│   │   ├── config/
│   │   ├── handlers/
│   │   ├── middleware/
│   │   ├── models/
│   │   ├── repositories/
│   │   ├── routes/
│   │   └── services/
│   ├── go.mod
│   └── go.sum
│
├── docs/
│   ├── PRD.md
│   ├── DESIGN.md
│   ├── TECHNICAL_PLAN.md
│   └── AI_USAGE.md
│
├── .gitignore
└── README.md
```

## 4. Backend Architecture

Backend menggunakan Golang dengan framework Gin.

Pembagian tanggung jawab:

| Layer | Responsibility |
|---|---|
| Handlers | Menerima HTTP request dan mengirim response |
| Services | Menjalankan business logic |
| Repositories | Mengakses database |
| Models | Mendefinisikan struktur data |
| Middleware | Autentikasi, otorisasi, dan validasi |
| Routes | Mengatur endpoint API |
| Config | Mengelola konfigurasi aplikasi |

Backend dibuat sebagai satu aplikasi monolith sederhana, bukan microservices.

## 5. Database Design

Database menggunakan Supabase PostgreSQL.

### Main Tables

**profiles**
- id
- full_name
- role
- created_at

**reports**
- id
- reporter_id
- url
- category
- description
- tracking_token
- status
- created_at
- updated_at

**analysis_results**
- id
- report_id
- risk_level
- risk_score
- summary
- indicators
- created_at

**evidence**
- id
- report_id
- file_path
- file_type
- created_at

### Database Notes

- Gunakan UUID untuk primary key.
- Relasikan laporan dengan hasil analisis.
- Gunakan foreign key untuk menjaga integritas data.
- Terapkan Row Level Security (RLS) pada tabel yang relevan.
- Atur akses investigator berdasarkan role.
- Laporan anonim tidak boleh bergantung pada akun pengguna.
- Kode pelacakan harus sulit ditebak dan tidak mengekspos data pribadi.

Struktur database final akan disesuaikan saat implementasi.

## 6. API Planning

Base URL:

```text
/api/v1
```

| Method | Endpoint | Function |
|---|---|---|
| GET | `/health` | Health check |
| POST | `/analyze` | Memeriksa URL |
| POST | `/reports` | Membuat laporan |
| GET | `/reports` | Mengambil daftar laporan |
| GET | `/reports/:id` | Detail laporan |
| GET | `/reports/track/:token` | Melacak laporan |
| PATCH | `/reports/:id/review` | Memperbarui status |
| GET | `/dashboard/stats` | Statistik dashboard |

Endpoint yang membutuhkan hak akses investigator harus dilindungi middleware autentikasi dan otorisasi.

## 7. Authentication and Authorization

Authentication menggunakan Supabase Auth.

Alur:
1. Pengguna login melalui frontend.
2. Supabase mengeluarkan access token.
3. Frontend mengirim token ke backend.
4. Backend memverifikasi JWT.
5. Backend memeriksa role pengguna.
6. Request diproses jika memiliki izin.

Role:
- Public User
- Investigator
- Admin

Untuk MVP, admin dan investigator dapat menggunakan satu role jika diperlukan.

### Frontend Sign-in

- Masyarakat masuk melalui Google OAuth Supabase; Supabase Auth membuat akun saat
  autentikasi Google pertama kali berhasil.
- Investigator masuk menggunakan email dan kata sandi yang disediakan administrator.
  Tidak ada registrasi publik untuk investigator.
- Callback OAuth menggunakan `/auth/callback`; tambahkan URL callback lokal dan
  production ke daftar redirect URL yang diizinkan di Supabase.
- Tabel `profiles` menjadi sumber role aplikasi: `masyarakat` atau `investigator`.
  Trigger membuat profil dari `auth.users`; semua akun baru menjadi masyarakat
  kecuali proses admin tepercaya menetapkan role investigator melalui `app_metadata`.
- Frontend membaca profil pengguna sendiri melalui RLS dan tidak menyediakan
  perubahan role. Administrator membuat akun Investigator melalui Supabase Auth
  tepercaya lalu memberikan role melalui mekanisme administratif.
- Backend tetap wajib memvalidasi JWT dan memeriksa role tersimpan di database
  sebelum melayani endpoint Investigator; pemeriksaan frontend bukan otorisasi API.

## 8. External Services

### AI Analysis
**Provider:** Gemini API

Penggunaan:
- Menjelaskan indikator risiko.
- Merangkum informasi pemeriksaan.
- Memberikan rekomendasi keamanan.

AI tidak boleh mengarang indikator atau menyatakan sebuah website terbukti ilegal tanpa bukti.

### Domain Information
**Provider:** RDAP / DNS

Penggunaan:
- Memeriksa informasi domain.
- Mengambil informasi DNS yang tersedia.
- Menjadi data pendukung pemeriksaan.

### Website Intelligence
Kandidat layanan:
- urlscan.io
- PhishTank
- OpenPhish

Penggunaan harus mengikuti kuota, kebijakan privasi, dan ketentuan masing-masing layanan.

Tidak semua layanan cocok untuk seluruh kategori. Contohnya, sumber intelijen malware tidak otomatis menjadi sumber validasi phishing atau judi online.

## 9. Deployment Architecture

### Frontend — Vercel

Platform: Vercel

Technology:
- Next.js
- TypeScript

Deployment:
1. Hubungkan repository GitHub ke Vercel.
2. Atur Root Directory ke `frontend`.
3. Atur environment variables.
4. Jalankan deployment.
5. Uji komunikasi dengan backend.

Environment variable contoh:

```env
NEXT_PUBLIC_API_URL=
NEXT_PUBLIC_SUPABASE_URL=
NEXT_PUBLIC_SUPABASE_PUBLISHABLE_KEY=
```

### Backend — Render

Platform: Render

Technology:
- Golang
- Gin

Deployment:
1. Hubungkan repository GitHub ke Render.
2. Buat Web Service.
3. Atur Root Directory ke `backend`.
4. Atur build dan start command.
5. Atur environment variables.
6. Deploy aplikasi.
7. Uji endpoint `/health`.

Contoh build command:

```bash
go build -o app ./cmd/api
```

Contoh start command:

```bash
./app
```

Backend harus mendengarkan port dari environment variable `PORT` dan bind ke `0.0.0.0`.

Contoh:

```go
port := os.Getenv("PORT")
if port == "" {
    port = "8080"
}

router.Run("0.0.0.0:" + port)
```

Environment variables backend:

```env
PORT=
SUPABASE_URL=
SUPABASE_SERVICE_ROLE_KEY=
GEMINI_API_KEY=
FRONTEND_ORIGINS=
GOOGLE_SAFE_BROWSING_API_KEY=
VIRUSTOTAL_API_KEY=
```

`SUPABASE_SERVICE_ROLE_KEY` hanya digunakan oleh backend untuk memanggil fungsi
RPC agregat `check_domain_reports`. Provider Google Safe Browsing dan VirusTotal
belum diimplementasikan; keberadaan key saja tidak mengirim request dan sumber
tetap ditampilkan `unavailable`. `FRONTEND_ORIGINS` berisi origin frontend
terpisah koma untuk CORS, misalnya `https://laporaman.example`.

Jangan pernah memasukkan secret backend ke frontend atau repository GitHub.

### Database — Supabase

Supabase digunakan untuk:
- PostgreSQL.
- Authentication.
- Storage.

Database tidak menggunakan Render PostgreSQL agar data tetap berada di layanan Supabase yang menjadi database utama aplikasi.

## 10. Render Free Tier Assessment

Render Free digunakan sebagai target awal deployment backend LaporAman.

### Benefits

- Dapat menjalankan aplikasi Go.
- Mendukung web service dengan URL publik.
- Mendukung deployment dari GitHub.
- Menyediakan 750 free instance hours per workspace setiap bulan.
- Cukup untuk satu service yang berjalan sepanjang bulan.

### Limitations

- Free instance menggunakan resource terbatas.
- Service tidur setelah 15 menit tanpa traffic masuk.
- Request pertama setelah tidur membutuhkan sekitar satu menit untuk membangunkan service.
- Service dapat mengalami restart.
- Filesystem bersifat ephemeral.
- Tidak menyediakan persistent disk pada paket Free.
- Batas bandwidth dan build pipeline tetap berlaku.

### Usage Strategy

Untuk menjaga biaya tetap Rp0:
- Gunakan satu backend service.
- Jangan menyimpan file laporan di filesystem lokal.
- Gunakan Supabase Storage.
- Hindari background worker yang tidak diperlukan.
- Batasi pemanggilan API eksternal.
- Pantau pemakaian bandwidth dan build.
- Hindari menambahkan metode pembayaran jika ingin menghindari tagihan akibat kelebihan kuota; perhatikan bahwa layanan dapat ditangguhkan ketika batas tertentu tercapai.

### Assessment

Render Free dinilai cukup untuk:
- MVP hackathon.
- Pengujian integrasi frontend dan backend.
- Demonstrasi aplikasi.
- Pengujian dengan jumlah pengguna terbatas.

Render Free bukan target ideal untuk aplikasi produksi yang membutuhkan uptime dan performa konsisten.

## 11. Security Considerations

- Validasi URL dan protokol HTTP/HTTPS.
- Cegah Server-Side Request Forgery (SSRF).
- Batasi request dan pemakaian layanan eksternal.
- Simpan API key hanya di backend.
- Verifikasi JWT di backend.
- Terapkan otorisasi berdasarkan role.
- Atur akses file bukti.
- Hindari mengirim URL berisi token, OTP, atau informasi privat ke layanan pemindai publik.
- Jangan melakukan hacking, takeover, atau serangan terhadap website.
- Jangan memperlakukan hasil AI sebagai keputusan hukum.

## 12. Development Priorities

Urutan pengerjaan MVP:

1. Setup repository dan environment.
2. Setup backend Go + Gin.
3. Setup frontend Next.js.
4. Implementasi health check API.
5. Integrasi Supabase.
6. Implementasi autentikasi.
7. Implementasi Website Checker.
8. Implementasi AI Analysis.
9. Implementasi Community Reporting.
10. Implementasi Investigator Dashboard.
11. Implementasi Report Tracking.
12. Testing integrasi.
13. Deployment Vercel dan Render.

## 13. Testing Strategy

**Backend Testing**
- Health check.
- URL validation.
- Authentication.
- API response.
- Database operations.
- Error handling.

**Frontend Testing**
- Form validation.
- Loading state.
- Error state.
- Analysis result.
- Report submission.
- Tracking.

**Integration Testing**
- Frontend terhubung ke backend.
- Backend terhubung ke Supabase.
- Backend terhubung ke layanan AI.
- Pengguna dapat mengirim dan melacak laporan.

## 14. Development Principles

- Prioritaskan MVP.
- Gunakan arsitektur sederhana.
- Hindari fitur yang tidak penting.
- Gunakan free-tier services.
- Pisahkan frontend dan backend.
- Lakukan testing setiap fitur.
- Dokumentasikan keputusan teknis.
- Review kode yang dihasilkan AI.
- Jangan melakukan commit sebelum tanggal resmi mulai hackathon sesuai rencana dan ketentuan panitia.

## 15. Future Improvements

Fitur yang dapat dipertimbangkan setelah MVP:
- Website discovery dari sumber publik.
- Statistik tren laporan.
- Notifikasi status laporan.
- Integrasi sumber threat intelligence tambahan.
- Peningkatan sistem deteksi duplikasi.
- Peningkatan sistem analisis risiko.

Fitur tambahan hanya dikerjakan jika fitur inti telah selesai dan stabil.