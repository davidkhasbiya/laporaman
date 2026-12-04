# LaporAman — Design System

## 1. Design Direction

LaporAman menggunakan pendekatan desain **Simple, Minimalist, and User-Friendly**.

Desain ditujukan untuk masyarakat umum, termasuk pengguna yang tidak memiliki pengetahuan teknis tentang keamanan digital.

### Tujuan Desain
- Membuat aplikasi mudah dipahami sejak pertama kali dibuka.
- Membantu pengguna memeriksa dan melaporkan website tanpa proses yang rumit.
- Menampilkan informasi dengan bahasa sederhana.
- Membangun kepercayaan melalui tampilan yang bersih dan konsisten.

### Karakter Visual
- Minimalis dan tidak ramai.
- Dominan background putih.
- Menggunakan biru sebagai warna identitas.
- Memiliki ruang kosong yang cukup.
- Menggunakan komponen sederhana dan konsisten.
- Mengutamakan fungsi daripada dekorasi.

**Prinsip utama: Pengguna tidak perlu memahami teknologi untuk bisa menggunakan LaporAman.**

---

## 2. Color Palette

Gunakan warna secukupnya. Biru menjadi warna identitas, putih dan abu-abu menjadi warna dasar, sedangkan warna lain digunakan untuk menunjukkan status.

### 2.1 Primary Colors

| Token | Hex | Penggunaan |
|---|---|---|
| Primary | `#2563EB` | Tombol utama dan elemen aktif |
| Primary Hover | `#1D4ED8` | Kondisi hover tombol |
| Primary Light | `#EFF6FF` | Background elemen biru |
| Primary Dark | `#1E40AF` | Heading atau aksen tertentu |

### 2.2 Neutral Colors

| Token | Hex | Penggunaan |
|---|---|---|
| White | `#FFFFFF` | Background utama dan card |
| Background | `#F8FAFC` | Background halaman |
| Gray 100 | `#F1F5F9` | Background sekunder |
| Gray 200 | `#E2E8F0` | Border dan divider |
| Gray 500 | `#64748B` | Teks sekunder |
| Gray 700 | `#334155` | Teks utama |
| Gray 900 | `#0F172A` | Heading utama |

### 2.3 Semantic Colors

| Status | Hex | Background | Penggunaan |
|---|---|---|---|
| Success | `#16A34A` | `#DCFCE7` | Informasi berhasil |
| Warning | `#D97706` | `#FEF3C7` | Perlu perhatian |
| Danger | `#DC2626` | `#FEE2E2` | Risiko tinggi atau kesalahan |
| Info | `#2563EB` | `#DBEAFE` | Informasi umum |

### 2.4 Color Guidelines

- Jangan menggunakan terlalu banyak warna dalam satu halaman.
- Warna biru digunakan untuk tindakan utama.
- Warna hijau, kuning, dan merah hanya digunakan sesuai konteks.
- Jangan menjadikan warna sebagai satu-satunya penanda status.
- Hasil pemeriksaan tidak boleh menyatakan website 100% aman hanya karena tidak ditemukan indikator risiko.

---

## 3. Typography

### 3.1 Font Family

**Inter**

Inter digunakan sebagai font utama seluruh aplikasi karena sederhana, modern, dan mudah dibaca.

Fallback:

`Inter, ui-sans-serif, system-ui, sans-serif`

### 3.2 Font Weight

| Weight | Nilai | Penggunaan |
|---|---:|---|
| Regular | 400 | Paragraf dan deskripsi |
| Medium | 500 | Label dan navigasi |
| Semi Bold | 600 | Subheading dan tombol |
| Bold | 700 | Heading utama |

### 3.3 Typography Scale

| Elemen | Ukuran | Weight |
|---|---:|---:|
| H1 | 32 px | 700 |
| H2 | 24 px | 700 |
| H3 | 20 px | 600 |
| H4 | 18 px | 600 |
| Body Large | 18 px | 400 |
| Body | 16 px | 400 |
| Body Small | 14 px | 400 |
| Caption | 12 px | 400 |

### 3.4 Typography Guidelines

- Gunakan ukuran teks yang nyaman dibaca.
- Hindari terlalu banyak variasi ukuran dan ketebalan font.
- Gunakan warna gelap untuk informasi utama.
- Gunakan warna abu-abu untuk deskripsi dan informasi tambahan.
- Hindari paragraf yang terlalu panjang.
- Gunakan bahasa Indonesia yang sederhana dan tidak terlalu teknis.

Contoh:
- Gunakan "Periksa Website", bukan "URL Scanning".
- Gunakan "Website Mencurigakan", bukan "Malicious Domain".
- Gunakan "Sedang Diperiksa", bukan "Under Investigation".

---

## 4. Icon System

### 4.1 Icon Library

**Lucide React**

Gunakan Lucide sebagai satu-satunya library ikon agar tampilan tetap konsisten.

Package:

`lucide-react`

### 4.2 Icon Guidelines

| Properti | Standar |
|---|---|
| Default Size | 20 × 20 px |
| Small Size | 16 × 16 px |
| Large Size | 24 × 24 px |
| Stroke Width | 2 |
| Style | Outline |
| Default Color | `#64748B` |
| Active Color | `#2563EB` |

### 4.3 Recommended Icons

| Kebutuhan | Icon |
|---|---|
| Beranda | `House` |
| Pemeriksaan Website | `Search` |
| Pelaporan | `Flag` |
| Dashboard | `LayoutDashboard` |
| Keamanan | `ShieldCheck` |
| Website Mencurigakan | `ShieldAlert` |
| Riwayat | `History` |
| Pengguna | `UserRound` |
| Notifikasi | `Bell` |
| Pengaturan | `Settings` |
| Upload Bukti | `Upload` |
| Tautan Website | `Link` |
| Informasi | `Info` |
| Berhasil | `CheckCircle2` |
| Peringatan | `AlertTriangle` |
| Gagal | `XCircle` |

### 4.4 Icon Usage Rules

- Gunakan ikon yang mudah dikenali.
- Hindari ikon dekoratif yang tidak memiliki fungsi.
- Gunakan ukuran dan ketebalan ikon secara konsisten.
- Tombol yang hanya menggunakan ikon harus memiliki label aksesibilitas.
- Gunakan ikon bersama teks untuk menu penting.

---

## 5. Spacing and Layout

### 5.1 Spacing Scale

Gunakan sistem spacing berbasis kelipatan 4 px.

| Token | Nilai |
|---|---:|
| 1 | 4 px |
| 2 | 8 px |
| 3 | 12 px |
| 4 | 16 px |
| 5 | 20 px |
| 6 | 24 px |
| 8 | 32 px |
| 10 | 40 px |
| 12 | 48 px |
| 16 | 64 px |

### 5.2 Layout Guidelines

- Berikan jarak yang cukup antarbagian.
- Hindari menumpuk terlalu banyak informasi.
- Gunakan lebar konten yang nyaman dibaca.
- Gunakan layout responsif untuk desktop, tablet, dan mobile.
- Letakkan tindakan utama di posisi yang mudah ditemukan.

---

## 6. Component Guidelines

### 6.1 Button

| Jenis | Tampilan | Penggunaan |
|---|---|---|
| Primary | Biru dengan teks putih | Tindakan utama |
| Secondary | Putih dengan border abu-abu | Tindakan tambahan |
| Danger | Merah dengan teks putih | Tindakan berisiko |
| Disabled | Abu-abu | Tombol tidak aktif |

Standar:
- Tinggi sekitar 40–44 px.
- Border radius 8 px.
- Gunakan teks yang menjelaskan tindakan.
- Hindari terlalu banyak tombol utama dalam satu halaman.

### 6.2 Card

Standar:
- Background putih.
- Border `#E2E8F0`.
- Border radius 12 px.
- Padding 20–24 px.
- Shadow tipis atau tanpa shadow.

Card digunakan untuk mengelompokkan informasi yang saling berkaitan.

### 6.3 Input

Standar:
- Background putih.
- Border `#E2E8F0`.
- Border radius 8 px.
- Tinggi sekitar 44 px.
- Focus menggunakan warna Primary.
- Placeholder menggunakan contoh yang mudah dipahami.
- Pesan error harus menjelaskan cara memperbaikinya.

### 6.4 Badge

Badge digunakan untuk menampilkan status laporan dan hasil pemeriksaan.

- Hijau: informasi berhasil.
- Kuning: perlu perhatian.
- Merah: risiko tinggi.
- Biru: informasi.
- Abu-abu: status netral.

Setiap badge harus memiliki teks yang jelas.

---

## 7. Language and Microcopy

Bahasa antarmuka harus sederhana, ramah, dan mudah dipahami.

| Hindari | Gunakan |
|---|---|
| Scan URL | Periksa Website |
| Submit Report | Kirim Laporan |
| Investigation | Pemeriksaan |
| Under Review | Sedang Diperiksa |
| Threat Level | Tingkat Risiko |
| Upload Evidence | Unggah Bukti |
| Track Report | Lacak Laporan |
| Malicious Website | Website Mencurigakan |

### Aturan Penulisan

- Gunakan bahasa Indonesia sebagai bahasa utama.
- Hindari singkatan teknis yang tidak dijelaskan.
- Buat pesan kesalahan yang membantu pengguna.
- Gunakan kalimat singkat dan langsung.
- Hindari istilah yang menakut-nakuti pengguna.

---

## 8. Accessibility and Responsiveness

### Accessibility
- Pastikan kontras teks dan background memadai.
- Jangan menggunakan warna sebagai satu-satunya penanda status.
- Gunakan label yang jelas pada input.
- Sediakan focus state untuk navigasi keyboard.
- Gunakan alt text untuk gambar informatif.
- Pastikan ukuran teks nyaman dibaca.

### Responsiveness
- Utamakan pengalaman mobile yang nyaman.
- Navigasi harus mudah digunakan pada layar kecil.
- Formulir tidak boleh terlalu padat.
- Tombol utama harus mudah dijangkau.
- Informasi penting harus tetap terlihat tanpa layout horizontal yang berlebihan.

---

## 9. Implementation Notes

### Frontend Tools
- Next.js + TypeScript.
- Tailwind CSS.
- shadcn/ui.
- Lucide React.
- Inter Font.

### Global Principles

1. Sederhana lebih baik daripada ramai.
2. Fungsi lebih penting daripada dekorasi.
3. Informasi harus mudah dimengerti masyarakat umum.
4. Setiap halaman harus memiliki tujuan yang jelas.
5. Konsistensi visual harus dijaga di seluruh aplikasi.
6. Hasil analisis AI merupakan indikasi risiko berdasarkan data yang tersedia, bukan keputusan hukum atau jaminan keamanan.

---

## 10. Design System Summary

| Elemen | Standar |
|---|---|
| Design Direction | Simple, Minimalist, User-Friendly |
| Primary Color | Blue `#2563EB` |
| Background | White `#FFFFFF` |
| Secondary Background | `#F8FAFC` |
| Text | Slate Gray |
| Font | Inter |
| Icon Library | Lucide React |
| Border Radius | 8–12 px |
| Spacing | 4 px scale |
| UI Components | shadcn/ui |
| Language | Bahasa Indonesia |

Dokumen ini menjadi acuan visual utama untuk seluruh implementasi frontend LaporAman.