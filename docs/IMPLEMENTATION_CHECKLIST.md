# LAPORAMAN — MASTER IMPLEMENTATION CHECKLIST

**Project:** LaporAman  
**Tagline:** Internet Lebih Aman Dimulai dari Kita.  
**Competition:** IMPHNEN 2026  
**Team:** Solo  
**Implementation Guide:** Master Checklist v1.0

---

## 1. Aturan Pengerjaan

- [ ] Ikuti PRD, DESIGN, TECHNICAL_PLAN, DATABASE_SCHEMA, dan API_CONTRACT.
- [ ] Gunakan Next.js + TypeScript untuk frontend.
- [ ] Gunakan Go + Gin untuk backend.
- [ ] Gunakan Supabase PostgreSQL, Auth, dan Storage.
- [ ] Gunakan Gemini API untuk analisis AI sesuai ketentuan kompetisi.
- [ ] Codex menjadi AI coding utama.
- [ ] GitHub Copilot menjadi AI cadangan.
- [ ] Selesaikan dan uji satu pekerjaan sebelum berpindah ke pekerjaan lain.
- [ ] Jangan memasukkan API key atau secret ke repository.
- [ ] Jangan mengklaim website ilegal hanya berdasarkan prediksi AI.
- [ ] Bedakan status internal LaporAman dengan status penilaian panitia.

**Catatan aturan kompetisi:** Implementasi sebelum 5 Desember hanya dilakukan apabila diizinkan panitia. Jika belum ada kepastian, batasi persiapan pada dokumentasi, desain, perencanaan, dan lingkungan kerja.

---

## 2. Project Foundation

### Frontend
- [ ] Periksa struktur Next.js.
- [ ] Pastikan TypeScript berjalan.
- [ ] Pastikan Tailwind CSS berjalan.
- [ ] Siapkan konfigurasi Supabase client.
- [ ] Siapkan struktur komponen reusable.
- [ ] Siapkan layout responsif.
- [ ] Siapkan loading, error, dan empty states.

### Backend
- [x] Go module tersedia.
- [x] Gin terpasang.
- [x] Health endpoint berjalan.
- [ ] Pisahkan handler, service, repository, dan middleware.
- [ ] Siapkan konfigurasi environment.
- [ ] Siapkan koneksi Supabase/PostgreSQL.
- [ ] Siapkan middleware error handling.
- [ ] Siapkan CORS.
- [ ] Siapkan request validation.
- [ ] Siapkan logging.

**Kriteria selesai:** Frontend dan backend dapat dijalankan secara lokal tanpa error.

---

## 3. Database dan Supabase

### Database
- [ ] Buat tabel `profiles`.
- [ ] Buat tabel `reports`.
- [ ] Buat tabel `analysis_results`.
- [ ] Buat tabel `evidence`.
- [ ] Buat tabel `discovered_candidates` jika discovery digunakan.
- [ ] Buat foreign key dan relasi.
- [ ] Buat indexes.
- [ ] Terapkan constraints.
- [ ] Buat mekanisme profile setelah registrasi.
- [ ] Uji insert, select, update, dan relasi data.

### Security
- [ ] Aktifkan Row Level Security.
- [ ] Buat policy berdasarkan role.
- [ ] Pastikan pengguna hanya dapat mengakses laporan miliknya.
- [ ] Pastikan investigator dapat mengakses laporan sesuai kewenangan.
- [ ] Pastikan admin memiliki hak pengelolaan yang sesuai.
- [ ] Simpan service role key hanya di backend.
- [ ] Simpan anonymous tracking token dalam bentuk hash.

**Kriteria selesai:** Database berfungsi dan akses data tidak membocorkan laporan pengguna lain.

---

## 4. Authentication dan Authorization

- [ ] Registrasi pengguna.
- [ ] Login.
- [ ] Logout.
- [ ] Session handling.
- [ ] Integrasi Supabase Auth dengan frontend.
- [ ] Validasi JWT di backend.
- [ ] Middleware authentication.
- [ ] Role masyarakat.
- [ ] Role investigator.
- [ ] Role admin.
- [ ] Proteksi halaman dashboard.
- [ ] Proteksi endpoint berdasarkan role.

**Kriteria selesai:** Pengguna dapat login dan hanya dapat mengakses fitur sesuai kewenangannya.

---

## 5. Website Checking

### URL Validation
- [ ] Validasi format URL.
- [ ] Hanya izinkan HTTP/HTTPS.
- [ ] Tolak localhost dan IP untuk entri kompetisi.
- [ ] Tolak credential dalam URL.
- [ ] Tolak port jika mengikuti format entri kompetisi.
- [ ] Terapkan batas panjang 300 karakter untuk entri kompetisi.
- [ ] Buat normalisasi URL sesuai aturan kompetisi.
- [ ] Pertahankan path dan case sensitivity.
- [ ] Hapus query, fragment, scheme, www, dan trailing slash sesuai ketentuan normalisasi.

### Domain Intelligence
- [ ] RDAP lookup.
- [ ] DNS lookup.
- [ ] Periksa informasi domain yang tersedia.
- [ ] Integrasi sumber reputasi domain jika tersedia.
- [ ] Integrasi urlscan.io jika sesuai kuota dan kebijakan privasi.
- [ ] Integrasi phishing intelligence jika tersedia.
- [ ] Tangani API timeout.
- [ ] Tangani API gagal atau tidak tersedia.

### Security
- [ ] Cegah SSRF.
- [ ] Blokir alamat IP privat dan internal.
- [ ] Batasi redirect.
- [ ] Batasi waktu dan ukuran respons.
- [ ] Jangan menjalankan file atau script dari website target.
- [ ] Jangan mengirim data pribadi pengguna ke layanan pihak ketiga tanpa kebutuhan dan persetujuan yang sesuai.

**Kriteria selesai:** Sistem dapat memeriksa URL dengan aman dan menampilkan indikator yang benar-benar berhasil diperoleh.

---

## 6. AI Analysis

- [ ] Integrasikan Gemini API di backend.
- [ ] Simpan API key di environment backend.
- [ ] Buat prompt analisis terstruktur.
- [ ] Kirim indikator hasil pemeriksaan kepada AI.
- [ ] Hasilkan risk level: Low, Medium, High, atau Unknown.
- [ ] Hasilkan risk score.
- [ ] Hasilkan ringkasan yang mudah dipahami masyarakat.
- [ ] Hasilkan daftar indikator risiko.
- [ ] Sertakan sumber informasi yang benar-benar digunakan.
- [ ] Tangani respons AI yang tidak valid.
- [ ] Tangani API limit.
- [ ] Tangani kegagalan AI.
- [ ] Berikan fallback ketika AI tidak tersedia.

**Kriteria selesai:** AI menjelaskan hasil pemeriksaan berdasarkan data yang tersedia, bukan mengarang bukti atau menentukan legalitas website.

---

## 7. Community Reporting

### Submission
- [ ] Form pelaporan website.
- [ ] Input URL.
- [ ] Pilih kategori.
- [ ] Input deskripsi.
- [ ] Upload bukti jika tersedia.
- [ ] Validasi input.
- [ ] Dukungan pengguna terdaftar.
- [ ] Dukungan laporan anonim.
- [ ] Buat tracking token acak untuk laporan anonim.
- [ ] Simpan laporan ke database.
- [ ] Simpan hasil analisis yang terkait dengan laporan.
- [ ] Tampilkan konfirmasi laporan berhasil.

### Categories
- [ ] Judi online.
- [ ] Phishing.
- [ ] Penipuan digital.
- [ ] Aktivitas ilegal lainnya.

### Duplicate Detection
- [ ] Normalisasi URL.
- [ ] Periksa laporan dengan URL yang sama.
- [ ] Deteksi laporan duplikat internal.
- [ ] Tampilkan informasi duplikat kepada investigator.

**Kriteria selesai:** Masyarakat dapat mengirim laporan dan data tersimpan dengan benar.

---

## 8. Evidence Management

- [ ] Gunakan bucket private `report-evidence`.
- [ ] Validasi MIME type.
- [ ] Batasi ukuran file maksimal 5 MB.
- [ ] Batasi format JPEG, PNG, WebP, dan PDF.
- [ ] Simpan metadata file.
- [ ] Simpan file pada lokasi yang sesuai.
- [ ] Buat akses file terbatas.
- [ ] Gunakan signed URL bila diperlukan.
- [ ] Uji upload dan download.
- [ ] Cegah akses bukti oleh pengguna yang tidak berwenang.

**Kriteria selesai:** Bukti dapat diunggah dan hanya dapat diakses oleh pihak berwenang.

---

## 9. Investigator Dashboard

- [ ] Halaman dashboard investigator.
- [ ] Daftar laporan masuk.
- [ ] Detail laporan.
- [ ] Informasi URL.
- [ ] Informasi kategori.
- [ ] Deskripsi pelapor.
- [ ] Bukti laporan.
- [ ] Hasil analisis AI.
- [ ] Informasi deteksi duplikat.
- [ ] Filter berdasarkan kategori.
- [ ] Filter berdasarkan status.
- [ ] Pencarian laporan.
- [ ] Ubah status laporan.
- [ ] Simpan perubahan status.
- [ ] Batasi akses hanya untuk investigator/admin.

### Internal Status
- [ ] Menunggu Pemeriksaan.
- [ ] Sedang Diperiksa.
- [ ] Terverifikasi Internal.
- [ ] Perlu Informasi Tambahan.
- [ ] Duplikat.
- [ ] Selesai.

**Kriteria selesai:** Investigator dapat meninjau laporan dan mengelola statusnya.

---

## 10. Report Tracking

- [ ] Buat halaman pelacakan laporan.
- [ ] Input tracking token.
- [ ] Validasi token.
- [ ] Cari laporan menggunakan hash token.
- [ ] Tampilkan status laporan.
- [ ] Tampilkan informasi laporan yang aman.
- [ ] Jangan tampilkan data pribadi atau bukti privat.
- [ ] Tangani token tidak valid.
- [ ] Uji pelacakan laporan anonim.

**Kriteria selesai:** Pelapor anonim dapat mengetahui perkembangan laporannya tanpa membuat akun.

---

## 11. Website Discovery

- [ ] Tentukan sumber kandidat domain.
- [ ] Gunakan sumber publik yang diperbolehkan.
- [ ] Ambil kandidat website.
- [ ] Simpan kandidat ke `discovered_candidates`.
- [ ] Normalisasi URL kandidat.
- [ ] Deteksi kandidat duplikat.
- [ ] Tampilkan daftar kandidat kepada investigator.
- [ ] Sediakan proses pemeriksaan kandidat.
- [ ] Tandai kandidat yang sudah ditinjau.
- [ ] Jangan melakukan crawling agresif.
- [ ] Jangan mengakses sistem secara tidak sah.

**Kriteria selesai:** Investigator dapat menemukan kandidat website mencurigakan dari sumber yang tersedia.

---

## 12. Frontend Pages

### Public
- [ ] Beranda.
- [ ] Periksa Website.
- [ ] Hasil Analisis.
- [ ] Laporkan Website.
- [ ] Lacak Laporan.
- [ ] Login.
- [ ] Register.

### Investigator
- [ ] Dashboard.
- [ ] Daftar Laporan.
- [ ] Detail Laporan.
- [ ] Website Discovery.
- [ ] Profile/Account.

### UI Quality
- [ ] Minimalis.
- [ ] Mudah dipahami pengguna awam.
- [ ] Responsif desktop dan mobile.
- [ ] Konsisten dengan DESIGN_SYSTEM.
- [ ] Loading state.
- [ ] Empty state.
- [ ] Error state.
- [ ] Form validation.
- [ ] Accessibility dasar.

**Kriteria selesai:** Seluruh halaman utama dapat digunakan dan tidak hanya berupa tampilan statis.

---

## 13. API Integration

- [ ] `GET /api/health`
- [ ] `POST /api/v1/analyze`
- [ ] `POST /api/v1/reports`
- [ ] `GET /api/v1/reports`
- [ ] `GET /api/v1/reports/:id`
- [ ] `GET /api/v1/reports/track/:token`
- [ ] `PATCH /api/v1/reports/:id/review`
- [ ] `GET /api/v1/dashboard/stats`

Perhatikan authorization:
- [ ] Endpoint publik hanya membuka data yang diperlukan.
- [ ] Pengguna hanya dapat melihat laporan miliknya.
- [ ] Investigator/admin dapat mengakses antrean laporan.
- [ ] Hanya investigator/admin yang dapat mengubah status.
- [ ] Validasi seluruh request dan response.
- [ ] Tangani error dengan format konsisten.

**Kriteria selesai:** Frontend dan backend terintegrasi melalui API yang sesuai kontrak.

---

## 14. Testing

### Functional Testing
- [ ] URL valid.
- [ ] URL tidak valid.
- [ ] URL mencurigakan.
- [ ] Analisis AI berhasil.
- [ ] Analisis AI gagal.
- [ ] Registrasi berhasil.
- [ ] Login berhasil.
- [ ] Submit laporan berhasil.
- [ ] Submit laporan anonim berhasil.
- [ ] Duplicate detection.
- [ ] Tracking token valid.
- [ ] Tracking token tidak valid.
- [ ] Upload bukti.
- [ ] Investigator melihat laporan.
- [ ] Investigator mengubah status.

### Security Testing
- [ ] Pengguna tidak dapat mengakses laporan pengguna lain.
- [ ] Pengguna biasa tidak dapat mengubah status.
- [ ] Service key tidak terekspos.
- [ ] File privat tidak dapat diakses publik.
- [ ] Validasi input berjalan.
- [ ] SSRF protection berjalan.
- [ ] Rate limiting pada endpoint sensitif.

### UI Testing
- [ ] Desktop.
- [ ] Mobile.
- [ ] Loading.
- [ ] Error.
- [ ] Empty state.
- [ ] Form validation.
- [ ] Navigasi.

**Kriteria selesai:** Alur utama aplikasi berhasil diuji dari awal sampai akhir.

---

## 15. Deployment

### Backend — Render
- [ ] Siapkan konfigurasi deployment Go.
- [ ] Set environment variables.
- [ ] Set port.
- [ ] Deploy backend.
- [ ] Periksa health endpoint.
- [ ] Periksa log.
- [ ] Uji API publik.

### Frontend — Vercel
- [ ] Hubungkan repository.
- [ ] Konfigurasi build.
- [ ] Set environment variables.
- [ ] Deploy frontend.
- [ ] Atur production URL.
- [ ] Atur Supabase Auth redirect URL.
- [ ] Uji frontend production.

### Final Integration
- [ ] Frontend menggunakan URL backend production.
- [ ] CORS mengizinkan domain frontend.
- [ ] Supabase production berjalan.
- [ ] Auth redirect berjalan.
- [ ] Storage berjalan.
- [ ] AI API berjalan.
- [ ] Uji seluruh alur di production.

**Kriteria selesai:** LaporAman dapat diakses dan digunakan melalui URL publik.

---

## 16. Documentation & Submission

- [ ] README lengkap.
- [ ] Cara menjalankan frontend.
- [ ] Cara menjalankan backend.
- [ ] Dokumentasi environment variables.
- [ ] Dokumentasi fitur.
- [ ] Dokumentasi arsitektur.
- [ ] Dokumentasi database.
- [ ] Dokumentasi API.
- [ ] AI usage documentation.
- [ ] Prompt log sesuai ketentuan kompetisi.
- [ ] Screenshot aplikasi.
- [ ] Link deployment.
- [ ] Siapkan skenario demo.
- [ ] Periksa persyaratan submission resmi.
- [ ] Submit sebelum deadline.

---

## 17. Definition of Done

Sebuah fitur dinyatakan selesai apabila:

1. Implementasi sesuai kebutuhan.
2. Tidak menyebabkan error pada fitur yang sudah berjalan.
3. Sudah diuji.
4. Error handling tersedia.
5. Security dasar diperhatikan.
6. Dokumentasi diperbarui bila diperlukan.
7. Perubahan kode sudah diperiksa.

---

## 18. Prioritas Akhir

**P0 — Core MVP**
- Database dan integrasi.
- Pemeriksaan URL.
- Analisis AI.
- Pelaporan masyarakat.
- Dashboard investigator.
- Deployment.

**P1 — Important**
- Authentication dan authorization.
- Report tracking.
- Evidence upload.
- Duplicate detection.

**P2 — Enhancement**
- Website discovery.
- Dashboard statistics.
- Filter lanjutan.
- Penyempurnaan UI.

Prioritas dapat berubah berdasarkan hasil pengujian dan waktu yang tersedia.

---

**Prinsip utama:** LaporAman harus menjadi aplikasi yang benar-benar berfungsi, aman, dan dapat dipertanggungjawabkan. Jangan mengorbankan keandalan hanya demi mengejar jumlah fitur.
