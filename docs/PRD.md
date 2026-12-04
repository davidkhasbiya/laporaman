# Product Requirements Document (PRD)
## LaporAman

**Tagline:** Internet Lebih Aman Dimulai dari Kita.

### 1. Product Overview

LaporAman adalah platform berbasis AI yang membantu masyarakat memeriksa dan melaporkan website yang dicurigai terlibat dalam aktivitas ilegal, seperti judi online, phishing, dan penipuan digital.

Platform menggabungkan pemeriksaan website, analisis AI, pelaporan masyarakat, dan proses verifikasi oleh investigator.

### 2. Problem Statement

Masyarakat sering menemukan website mencurigakan, tetapi:
- Kesulitan mengetahui indikator bahayanya.
- Tidak memahami cara melaporkan website tersebut.
- Tidak mengetahui perkembangan laporan yang telah dikirim.
- Informasi laporan tersebar dan sulit diverifikasi.

### 3. Product Goals

1. Mempermudah masyarakat memeriksa website mencurigakan.
2. Menjelaskan hasil pemeriksaan dengan bahasa sederhana.
3. Menyediakan mekanisme pelaporan yang terstruktur.
4. Membantu investigator memeriksa dan mengelola laporan.

### 4. Target Users

**Masyarakat umum**
- Memeriksa URL.
- Melihat hasil analisis.
- Mengirim laporan dan bukti.
- Melacak laporan.

**Investigator**
- Melihat laporan masuk.
- Memeriksa bukti dan hasil analisis.
- Memeriksa kemungkinan duplikasi.
- Memperbarui status laporan.

**Admin**
- Mengelola akun dan hak akses.
- Mengelola kategori dan kebutuhan sistem.

Untuk MVP, peran admin dan investigator dapat digabung.

### 5. Core Features (MVP)

| Fitur | Deskripsi |
|---|---|
| Website Checker | Memvalidasi dan memeriksa URL |
| AI Analysis | Menjelaskan indikator risiko berdasarkan data pemeriksaan |
| Community Reporting | Mengirim laporan dan bukti |
| Investigator Dashboard | Mengelola dan memverifikasi laporan |
| Report Tracking | Melacak perkembangan laporan |

### 6. Website Categories

- Judi online.
- Phishing.
- Penipuan digital.
- Aktivitas ilegal lainnya yang memiliki indikator dan bukti relevan.

### 7. Main User Flow

**Masyarakat:**

1. Membuka LaporAman.
2. Memasukkan URL.
3. Sistem memeriksa URL.
4. AI menjelaskan hasil pemeriksaan.
5. Pengguna mengirim laporan jika diperlukan.
6. Sistem memberikan kode pelacakan.
7. Pengguna memantau status laporan.

**Investigator:**

1. Login.
2. Membuka dashboard.
3. Memilih laporan masuk.
4. Memeriksa URL, bukti, dan hasil analisis.
5. Memeriksa kemungkinan duplikasi.
6. Memperbarui status laporan.

### 8. Internal Report Status

- Menunggu Pemeriksaan.
- Sedang Diperiksa.
- Terverifikasi Internal.
- Perlu Informasi Tambahan.
- Duplikat.
- Selesai.

Status internal LaporAman bukan status resmi penilaian panitia hackathon.

### 9. MVP Scope

**Prioritas utama:**
- Website Checker.
- AI Analysis.
- Community Reporting.
- Investigator Dashboard.
- Report Tracking.

**Di luar prioritas MVP:**
- Crawler berskala besar.
- Notifikasi kompleks.
- Integrasi otomatis ke lembaga pemerintah.
- Pemblokiran website.
- Aplikasi mobile native.

### 10. Success Criteria

- Pengguna dapat memasukkan URL dan memperoleh hasil pemeriksaan.
- Hasil analisis dapat ditampilkan dengan penjelasan yang mudah dipahami.
- Pengguna dapat mengirim laporan.
- Investigator dapat melihat dan memperbarui laporan.
- Pengguna dapat melacak laporan menggunakan kode pelacakan.

### 11. Product Limitations

- Hasil AI merupakan bantuan analisis, bukan keputusan hukum.
- Website yang mencurigakan belum tentu terbukti ilegal.
- Akurasi pemeriksaan bergantung pada sumber data yang tersedia.
- LaporAman tidak menjamin website akan diblokir.
- Validasi resmi laporan kompetisi tetap menjadi kewenangan panitia.