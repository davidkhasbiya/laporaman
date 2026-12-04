# LAPORAMAN — IMPLEMENTATION ROADMAP

**Project:** LaporAman  
**Competition:** IMPHNEN 2026  
**Team:** Solo  
**Backend:** Go + Gin  
**Frontend:** Next.js + TypeScript  
**Database:** Supabase PostgreSQL

---

## 1. Tujuan

Dokumen ini menjadi panduan urutan implementasi LaporAman agar proses pengembangan berjalan sistematis, mengurangi pekerjaan berulang, dan memastikan seluruh fitur utama dapat diintegrasikan.

Implementasi dibagi menjadi beberapa fase berdasarkan dependensi teknis.

## 2. Urutan Implementasi

### Phase 1 — Database & Backend Foundation

**Prioritas:** P0

Pekerjaan:
- [ ] Terapkan database schema Supabase.
- [ ] Buat tabel dan relasi.
- [ ] Konfigurasikan Row Level Security.
- [ ] Buat koneksi backend ke Supabase.
- [ ] Siapkan struktur backend.
- [ ] Siapkan middleware dan error handling.
- [ ] Pastikan health endpoint berjalan.

Output:
- Database siap digunakan.
- Backend dapat terhubung ke database.
- Fondasi API siap dikembangkan.

### Phase 2 — Authentication & Authorization

**Prioritas:** P1

Pekerjaan:
- [ ] Integrasikan Supabase Auth.
- [ ] Implementasikan registrasi dan login.
- [ ] Implementasikan logout.
- [ ] Validasi JWT di backend.
- [ ] Implementasikan role masyarakat, investigator, dan admin.
- [ ] Proteksi endpoint berdasarkan role.

Output:
- Pengguna dapat melakukan autentikasi.
- Hak akses setiap role berjalan sesuai ketentuan.

### Phase 3 — Website Checking & AI Analysis

**Prioritas:** P0

Pekerjaan:
- [ ] Implementasikan validasi URL.
- [ ] Implementasikan normalisasi URL.
- [ ] Implementasikan RDAP dan DNS lookup.
- [ ] Integrasikan sumber reputasi domain yang tersedia.
- [ ] Implementasikan pemeriksaan keamanan URL.
- [ ] Integrasikan Gemini API.
- [ ] Buat hasil analisis terstruktur.
- [ ] Implementasikan fallback jika AI gagal.

Output:
- Pengguna dapat memeriksa website.
- Sistem menampilkan indikator yang ditemukan.
- AI menjelaskan hasil pemeriksaan berdasarkan data yang tersedia.

### Phase 4 — Community Reporting

**Prioritas:** P0

Pekerjaan:
- [ ] Buat endpoint pengiriman laporan.
- [ ] Implementasikan kategori laporan.
- [ ] Implementasikan deskripsi laporan.
- [ ] Implementasikan laporan pengguna terdaftar.
- [ ] Implementasikan laporan anonim.
- [ ] Buat tracking token untuk laporan anonim.
- [ ] Simpan laporan ke database.
- [ ] Simpan hasil analisis terkait laporan.
- [ ] Implementasikan deteksi duplikat internal.

Output:
- Masyarakat dapat mengirim laporan.
- Laporan tersimpan dengan benar.
- Sistem dapat mengenali laporan duplikat internal.

### Phase 5 — Evidence Management

**Prioritas:** P1

Pekerjaan:
- [ ] Integrasikan Supabase Storage.
- [ ] Implementasikan upload bukti.
- [ ] Validasi ukuran dan tipe file.
- [ ] Simpan metadata bukti.
- [ ] Implementasikan akses file privat.

Output:
- Pengguna dapat melampirkan bukti.
- Investigator dapat mengakses bukti sesuai kewenangan.

### Phase 6 — Investigator Dashboard

**Prioritas:** P0

Pekerjaan:
- [ ] Buat endpoint daftar laporan.
- [ ] Buat endpoint detail laporan.
- [ ] Implementasikan dashboard investigator.
- [ ] Tampilkan daftar laporan masuk.
- [ ] Tampilkan detail laporan.
- [ ] Tampilkan hasil analisis.
- [ ] Tampilkan bukti laporan.
- [ ] Implementasikan filter dan pencarian.
- [ ] Implementasikan perubahan status laporan.

Output:
- Investigator dapat melihat dan meninjau laporan.
- Investigator dapat memperbarui status internal.

### Phase 7 — Report Tracking

**Prioritas:** P1

Pekerjaan:
- [ ] Buat endpoint tracking.
- [ ] Implementasikan pencarian berdasarkan token.
- [ ] Tampilkan status laporan.
- [ ] Batasi informasi yang ditampilkan.
- [ ] Implementasikan error handling token.

Output:
- Pelapor dapat memantau perkembangan laporan.

### Phase 8 — Website Discovery

**Prioritas:** P2

Pekerjaan:
- [ ] Tentukan sumber kandidat website.
- [ ] Ambil kandidat dari sumber publik yang diperbolehkan.
- [ ] Simpan kandidat ke database.
- [ ] Implementasikan deteksi duplikat.
- [ ] Tampilkan kandidat kepada investigator.
- [ ] Implementasikan proses peninjauan kandidat.

Output:
- Investigator dapat melihat kandidat website yang perlu diperiksa.

### Phase 9 — Frontend Integration

**Prioritas:** P0

Pekerjaan:
- [ ] Implementasikan halaman beranda.
- [ ] Implementasikan halaman pemeriksaan website.
- [ ] Implementasikan halaman hasil analisis.
- [ ] Implementasikan formulir pelaporan.
- [ ] Implementasikan halaman tracking.
- [ ] Implementasikan login masyarakat melalui Google OAuth dan login investigator; registrasi publik tidak tersedia.
- [ ] Implementasikan dashboard investigator.
- [ ] Integrasikan seluruh halaman dengan API.
- [ ] Implementasikan loading, empty, dan error states.
- [ ] Pastikan tampilan responsif.

Output:
- Seluruh alur utama dapat digunakan melalui antarmuka frontend.

### Phase 10 — Testing & Security

**Prioritas:** P0

Pekerjaan:
- [ ] Uji validasi URL.
- [ ] Uji website checking.
- [ ] Uji analisis AI.
- [ ] Uji pengiriman laporan.
- [ ] Uji laporan anonim.
- [ ] Uji deteksi duplikat.
- [ ] Uji upload bukti.
- [ ] Uji dashboard investigator.
- [ ] Uji report tracking.
- [ ] Uji authorization.
- [ ] Uji akses data dan file privat.
- [ ] Perbaiki bug kritis.

Output:
- Fitur utama berjalan dan kesalahan kritis sudah diperbaiki.

### Phase 11 — Deployment

**Prioritas:** P0

Pekerjaan:
- [ ] Deploy backend ke Render.
- [ ] Konfigurasikan environment variables backend.
- [ ] Uji health endpoint production.
- [ ] Deploy frontend ke Vercel.
- [ ] Konfigurasikan environment variables frontend.
- [ ] Atur CORS.
- [ ] Atur Supabase production redirect URL.
- [ ] Uji koneksi frontend dan backend production.
- [ ] Uji seluruh alur utama melalui domain publik.

Output:
- LaporAman dapat digunakan melalui URL publik.

### Phase 12 — Finalization & Submission

**Prioritas:** P0

Pekerjaan:
- [ ] Periksa seluruh fitur utama.
- [ ] Periksa dokumentasi.
- [ ] Periksa prompt log dan AI usage.
- [ ] Siapkan screenshot aplikasi.
- [ ] Siapkan skenario demonstrasi.
- [ ] Periksa persyaratan submission.
- [ ] Submit sebelum deadline.

Output:
- Aplikasi siap didemonstrasikan dan diserahkan.

---

## 3. Alokasi Waktu Hackathon

Total waktu implementasi efektif: **12 jam**.

| Waktu | Aktivitas |
|---|---|
| Jam 1 | Pemeriksaan database dan koneksi |
| Jam 2–3 | Backend API dan integrasi |
| Jam 4 | Website checking dan AI |
| Jam 5–7 | Frontend dan alur pengguna |
| Jam 8 | Investigator dashboard |
| Jam 9 | Tracking dan integrasi fitur |
| Jam 10 | Testing dan perbaikan |
| Jam 11 | Deployment |
| Jam 12 | Finalisasi dan submission |

Alokasi ini merupakan rencana cadangan apabila sebagian besar implementasi belum selesai sebelum hackathon. Jika pekerjaan yang diizinkan sudah diselesaikan sebelumnya, waktu 12 jam dapat dialihkan untuk integrasi, perbaikan, testing, deployment, dan penyempurnaan.

## 4. Dependency Antarfitur

Urutan ketergantungan utama:

1. Database menjadi fondasi penyimpanan data.
2. Backend mengelola akses database dan logika aplikasi.
3. Authentication menyediakan identitas dan hak akses.
4. Website checking menyediakan indikator untuk analisis.
5. AI Analysis menjelaskan hasil pemeriksaan.
6. Community Reporting menyimpan laporan dan hasil analisis.
7. Evidence Management melengkapi laporan dengan bukti.
8. Investigator Dashboard mengelola laporan.
9. Report Tracking memungkinkan pelapor memantau laporan.
10. Website Discovery menyediakan kandidat tambahan.
11. Frontend mengintegrasikan seluruh fungsi.
12. Testing dan Deployment memastikan aplikasi siap digunakan.

Beberapa pekerjaan frontend dapat berjalan paralel dengan backend apabila kontrak API sudah disepakati.

## 5. Strategi Penggunaan AI Coding

**AI utama:** Codex  
**AI cadangan:** GitHub Copilot

Aturan:
- Berikan tugas secara bertahap.
- Sertakan dokumentasi yang relevan pada setiap tugas.
- Jangan meminta AI mengimplementasikan seluruh aplikasi sekaligus.
- Periksa hasil perubahan kode.
- Jalankan test setelah setiap fitur.
- Catat perubahan arsitektur atau keputusan baru.
- Gunakan AI cadangan hanya ketika AI utama mengalami limit atau kendala.

## 6. Definition of Done

Setiap fase dinyatakan selesai jika:
- Implementasi sesuai kebutuhan.
- Integrasi dengan komponen terkait berjalan.
- Pengujian berhasil.
- Error handling tersedia.
- Keamanan dasar diperhatikan.
- Tidak merusak fitur sebelumnya.

## 7. Prinsip Prioritas

1. Utamakan alur utama aplikasi.
2. Jangan mengorbankan keamanan demi kecepatan.
3. Hindari penambahan fitur yang tidak diperlukan.
4. Gunakan layanan gratis selama masih mencukupi.
5. Sisakan waktu untuk testing dan deployment.
6. Jangan mengklaim hasil analisis AI sebagai keputusan hukum.
7. Pastikan semua pekerjaan mematuhi aturan kompetisi.

---

**Target akhir:** LaporAman menjadi platform pemeriksaan dan pelaporan website mencurigakan yang dapat digunakan, diuji, dan didemonstrasikan secara langsung.
