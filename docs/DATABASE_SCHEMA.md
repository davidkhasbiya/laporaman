# LaporAman — Database Schema

## 1. Overview

Dokumen ini menjelaskan rancangan struktur database LaporAman menggunakan PostgreSQL melalui Supabase.

Database dirancang untuk mendukung kebutuhan utama aplikasi, yaitu:
- Pengelolaan profil dan role pengguna.
- Penyimpanan laporan website mencurigakan.
- Penyimpanan hasil pemeriksaan dan analisis AI.
- Penyimpanan metadata bukti laporan.
- Penyimpanan kandidat website mencurigakan dari sumber informasi.

Struktur database dibuat sederhana agar mudah dikembangkan dan sesuai dengan kebutuhan MVP hackathon.

## 2. Database Technology

| Komponen | Teknologi |
|---|---|
| Database | PostgreSQL |
| Database Platform | Supabase |
| Authentication | Supabase Auth |
| File Storage | Supabase Storage |
| Backend Access | Golang + Gin |
| Data Format | JSONB untuk data terstruktur |

## 3. Database Tables

LaporAman menggunakan tabel profil, laporan, hasil analisis, bukti, kandidat,
dan riwayat peninjauan internal.

### 3.1 profiles

Menyimpan informasi profil pengguna yang telah terdaftar melalui Supabase Auth.

| Column | Data Type | Constraint | Description |
|---|---|---|---|
| id | UUID | Primary Key, Foreign Key, ON DELETE CASCADE | Referensi ke auth.users.id |
| full_name | TEXT | Nullable | Nama pengguna |
| email | TEXT | Nullable | Email dari Supabase Auth |
| role | TEXT | Not Null, Default: masyarakat, CHECK | Hak akses masyarakat atau investigator |
| avatar_url | TEXT | Nullable | URL avatar dari penyedia autentikasi |
| created_at | TIMESTAMPTZ | Not Null, Default: now() | Waktu pembuatan profil |
| updated_at | TIMESTAMPTZ | Not Null, Default: now() | Waktu pembaruan profil |

Role yang tersedia:
- `masyarakat`
- `investigator`

Profil dibuat otomatis oleh trigger setelah user Supabase Auth dibuat. Role hanya
diambil dari `app_metadata` yang ditetapkan proses admin tepercaya; metadata yang
dikirim pengguna tidak pernah digunakan untuk menentukan role. Semua user baru
memiliki role `masyarakat` secara default.

RLS mengizinkan pengguna terautentikasi membaca profilnya sendiri dan hanya
memperbarui `full_name` serta `avatar_url`. Pengguna tidak memiliki izin INSERT,
DELETE, atau UPDATE untuk `id`, `email`, `role`, dan timestamp. Role Investigator
hanya diberikan melalui proses administrator.

### 3.2 reports

Menyimpan laporan website mencurigakan yang dikirimkan oleh masyarakat.

| Column | Data Type | Constraint | Description |
|---|---|---|---|
| id | UUID | Primary Key | ID laporan |
| user_id | UUID | Foreign Key, Nullable | Pengguna yang membuat laporan |
| url | TEXT | Not Null | Alamat website yang dilaporkan |
| normalized_url | TEXT | Not Null | URL yang telah dinormalisasi untuk pencocokan duplikat |
| category | TEXT | Not Null | Kategori laporan |
| description | TEXT | Nullable | Penjelasan laporan |
| status | TEXT | Not Null, Default: pending_review | Status pemeriksaan internal |
| tracking_token_hash | TEXT | Unique, Nullable | Hash token pelacakan laporan anonim |
| created_at | TIMESTAMPTZ | Default: now() | Waktu laporan dibuat |
| updated_at | TIMESTAMPTZ | Default: now() | Waktu laporan diperbarui |

Kategori laporan:
- `online_gambling`
- `phishing`
- `digital_fraud`
- `other`

Status laporan internal:
- `pending_review`
- `under_review`
- `internally_verified`
- `need_more_information`
- `duplicate`
- `completed`

Catatan:
- `user_id` dapat bernilai NULL untuk laporan anonim.
- Token pelacakan anonim disimpan dalam bentuk hash.
- Status merupakan status internal LaporAman, bukan status resmi panitia atau keputusan hukum.
- Pemeriksaan duplikat menggunakan URL yang telah dinormalisasi.

### 3.3 analysis_results

Menyimpan hasil pemeriksaan website dan analisis AI.

| Column | Data Type | Constraint | Description |
|---|---|---|---|
| id | UUID | Primary Key | ID hasil analisis |
| report_id | UUID | Foreign Key, Not Null | Referensi laporan |
| risk_level | TEXT | Not Null, Default: unknown | Tingkat indikasi risiko |
| risk_score | INTEGER | Nullable, 0–100 | Skor indikasi risiko |
| summary | TEXT | Nullable | Ringkasan hasil analisis |
| indicators | JSONB | Default: [] | Indikator yang ditemukan |
| sources | JSONB | Default: [] | Sumber informasi pemeriksaan |
| ai_model | TEXT | Nullable | Model AI yang digunakan |
| created_at | TIMESTAMPTZ | Default: now() | Waktu analisis dilakukan |

Risk level:
- `low`
- `medium`
- `high`
- `unknown`

Catatan:
- Satu laporan dapat memiliki beberapa hasil analisis.
- Skor risiko bukan probabilitas pasti bahwa website ilegal.
- Indikator dan sumber harus berdasarkan informasi yang benar-benar diperoleh.
- Hasil AI harus menjelaskan keterbatasan pemeriksaan.

### 3.4 evidence

Menyimpan metadata bukti yang dilampirkan pada laporan.

| Column | Data Type | Constraint | Description |
|---|---|---|---|
| id | UUID | Primary Key | ID bukti |
| report_id | UUID | Foreign Key, Not Null | Referensi laporan |
| file_name | TEXT | Not Null | Nama file |
| file_path | TEXT | Not Null | Lokasi file di Supabase Storage |
| file_type | TEXT | Not Null | Jenis file |
| file_size | BIGINT | Not Null | Ukuran file dalam byte |
| uploaded_at | TIMESTAMPTZ | Default: now() | Waktu upload |

Catatan:
- File tidak disimpan langsung di PostgreSQL.
- File disimpan menggunakan Supabase Storage.
- Database hanya menyimpan metadata dan lokasi file.
- Jenis dan ukuran file harus divalidasi sebelum disimpan.

### 3.5 discovered_candidates

Menyimpan kandidat website mencurigakan yang diperoleh dari sumber informasi.

| Column | Data Type | Constraint | Description |
|---|---|---|---|
| id | UUID | Primary Key | ID kandidat |
| url | TEXT | Not Null | Alamat website |
| normalized_url | TEXT | Not Null | URL yang telah dinormalisasi |
| source_name | TEXT | Not Null | Sumber informasi |
| category | TEXT | Nullable | Kategori dugaan |
| description | TEXT | Nullable | Informasi pendukung |
| discovered_at | TIMESTAMPTZ | Default: now() | Waktu ditemukan |
| review_status | TEXT | Not Null, Default: pending_review | Status peninjauan internal |

Review status:
- `pending_review`
- `reviewed`
- `dismissed`

Catatan:
- Kandidat bukan bukti bahwa website melakukan aktivitas ilegal.
- Sumber informasi harus dicatat.
- Fitur ini bersifat pendukung dan dapat ditunda pada implementasi MVP.

### 3.6 report_review_history

Menyimpan catatan perubahan status yang dibuat Investigator. Tabel ini dibuat
oleh migration
[`20261203134000_create_report_review_history.sql`](./migrations/20261203134000_create_report_review_history.sql).

| Column | Data Type | Constraint | Description |
|---|---|---|---|
| id | UUID | Primary Key, Default: gen_random_uuid() | ID catatan |
| report_id | UUID | Foreign Key, Not Null, ON DELETE CASCADE | Laporan yang ditinjau |
| investigator_id | UUID | Foreign Key, Not Null, ON DELETE RESTRICT | Investigator terverifikasi yang membuat catatan |
| previous_status | TEXT | Not Null, CHECK | Status sebelum perubahan |
| new_status | TEXT | Not Null, CHECK | Status hasil peninjauan |
| notes | TEXT | Not Null, 10–2.000 karakter | Catatan internal |
| created_at | TIMESTAMPTZ | Not Null, Default: now() | Waktu perubahan |

Akses tabel dicabut dari `PUBLIC`, `anon`, dan `authenticated`. Hanya backend
yang menggunakan `service_role` dapat membacanya atau mencatat perubahan.
Perubahan status laporan dan penambahan riwayat dilakukan atomik melalui fungsi
`update_report_review`; fungsi memvalidasi status asal dan transisi yang diizinkan.
Respons API Investigator tidak menyertakan `investigator_id`.

Migration ini belum diterapkan otomatis. Sebelum deploy backend yang mengakses
riwayat atau mengubah status, jalankan migration secara manual pada proyek
Supabase yang benar.

### 3.7 Kandidat Website Investigator

Kandidat Investigator pada halaman dashboard bukan tabel pengguna atau tabel
kandidat terpisah. Data dihitung dari hostname pada `public.reports` memakai
ekspresi ekstraksi domain yang sama dengan `check_domain_reports`: skema URL
diabaikan, hostname diubah menjadi huruf kecil, dan titik penutup dihapus.
Pengelompokan memakai kesamaan hostname secara persis. Status
`internally_verified` menjadi satu-satunya status yang dihitung sebagai
terverifikasi internal; status lain tidak membuktikan website aman atau
berbahaya.

Migration
[`20261204120000_investigator_website_candidates.sql`](./migrations/20261204120000_investigator_website_candidates.sql)
menambahkan fungsi read-only `investigator_candidate_summary`,
`list_investigator_candidates`, dan `get_investigator_candidate`. Fungsi daftar
menjalankan pencarian, filter, agregasi, dan pagination di database. Detail
mengambil maksimal 100 laporan terkait terbaru; ringkasan tetap menghitung
seluruh laporan. Hanya role `service_role` yang dapat menjalankan fungsi-fungsi
tersebut. Migration ini tidak mengubah tabel, RLS, atau policy `reports`.

Migration kandidat harus dijalankan manual di Supabase SQL Editor sebelum
endpoint kandidat digunakan. Riwayat peninjauan pada detail hanya tersedia
setelah migration `20261203134000_create_report_review_history.sql` diterapkan;
ketiadaan tabel riwayat tidak menghalangi pembacaan ringkasan kandidat.

## 4. Entity Relationship

Hubungan antar tabel:

| Relationship | Cardinality | Description |
|---|---|---|
| profiles → reports | One to Many | Satu pengguna dapat membuat banyak laporan |
| reports → analysis_results | One to Many | Satu laporan dapat memiliki beberapa hasil analisis |
| reports → evidence | One to Many | Satu laporan dapat memiliki beberapa bukti |
| reports → report_review_history | One to Many | Perubahan status dan catatan internal Investigator |
| profiles → report_review_history | One to Many | Investigator yang mencatat peninjauan |

Tabel `discovered_candidates` berdiri sendiri dan tidak memiliki relasi langsung dengan tabel laporan.

## 5. Database Indexes

Index digunakan untuk membantu mempercepat pencarian data yang sering digunakan.
Primary key `profiles.id` sudah membuat index untuk lookup profil berdasarkan
user ID; index tambahan untuk kolom role tidak diperlukan pada pola akses ini.

| Table | Column | Purpose |
|---|---|---|
| profiles | id (Primary Key) | Lookup profil milik user terautentikasi |
| reports | user_id | Pencarian laporan berdasarkan pengguna |
| reports | status | Filter laporan berdasarkan status |
| reports | normalized_url | Pencocokan URL duplikat |
| analysis_results | report_id | Mengambil hasil analisis laporan |
| evidence | report_id | Mengambil bukti berdasarkan laporan |
| discovered_candidates | normalized_url | Pencocokan kandidat website |
| report_review_history | report_id, created_at, id | Riwayat laporan terbaru dengan urutan stabil |

## 6. Database Security

Keamanan database merupakan bagian penting karena aplikasi menyimpan laporan dan bukti dari masyarakat.

Ketentuan keamanan:
1. Mengaktifkan Row Level Security (RLS) pada tabel yang diakses melalui Supabase.
2. Pengguna hanya dapat membaca profil miliknya dan memperbarui nama/avatar sendiri.
3. Role dan email profil tidak dapat diubah melalui sesi pengguna.
4. Pengguna hanya dapat mengakses laporan miliknya sesuai kebijakan akses.
5. Investigator hanya dapat mengakses data sesuai kewenangannya.
6. Admin memiliki hak akses administratif.
7. Service Role Key hanya digunakan pada backend.
8. File bukti menggunakan penyimpanan privat dan akses terkontrol.
9. Token pelacakan anonim tidak disimpan dalam bentuk teks biasa.

Pemeriksaan domain publik menggunakan fungsi database `check_domain_reports`
yang hanya mengembalikan jumlah laporan dan kategori untuk domain yang cocok
secara persis. Fungsi ini hanya dapat dipanggil oleh backend `service_role`;
fungsi tidak mengembalikan data pelapor, deskripsi, bukti, atau catatan
investigator. Migration checker menyiapkan tabel `reports` sesuai skema di atas
jika migration tabel belum pernah diterapkan.

Migration riwayat peninjauan tidak mengubah policy RLS `reports`. Endpoint
Investigator memverifikasi access token Supabase dan role dari `public.profiles`
sebelum backend menggunakan `service_role`. Pembaruan status dan riwayat dicatat
oleh `update_report_review`, dengan transisi status divalidasi di backend dan
database. Status `completed` menandai proses internal selesai, bukan kesimpulan
bahwa website aman.

## 7. MVP Implementation Priority

Implementasi database dilakukan berdasarkan prioritas fitur.

| Table | Priority | Reason |
|---|---|---|
| profiles | Required | Identitas dan role pengguna |
| reports | Required | Fitur utama pelaporan |
| analysis_results | Required | Menyimpan hasil pemeriksaan |
| evidence | Conditional | Dibutuhkan jika upload bukti masuk MVP |
| discovered_candidates | Optional | Fitur penemuan kandidat tambahan |

Fokus utama implementasi adalah tabel `profiles`, `reports`, dan `analysis_results`. Tabel `evidence` ditambahkan apabila fitur upload bukti berhasil masuk ruang lingkup MVP.

## 8. Data Management Rules

Beberapa aturan pengelolaan data:

- Setiap laporan memiliki ID unik.
- URL harus divalidasi sebelum disimpan.
- Normalisasi URL dilakukan secara konsisten.
- Setiap hasil analisis terhubung dengan laporan.
- Bukti harus terhubung dengan laporan yang sesuai.
- Perubahan status laporan harus melalui proses otorisasi.
- Informasi sensitif tidak boleh ditampilkan kepada pengguna yang tidak berwenang.
- Data kandidat harus mencantumkan sumber informasi.

## 9. Future Improvements

Pengembangan database berikutnya dapat mencakup:
- Pengelolaan sumber data kandidat.
- Sistem notifikasi laporan.
- Statistik dan analitik laporan.
- Pengelolaan hasil pemeriksaan berkala.

Fitur tambahan tersebut tidak menjadi prioritas selama implementasi MVP.

## 10. Conclusion

Database LaporAman dirancang menggunakan PostgreSQL melalui Supabase dengan struktur yang sederhana dan terorganisasi.

Struktur ini mendukung kebutuhan utama aplikasi, mulai dari pengelolaan pengguna, pemeriksaan website, analisis AI, pelaporan masyarakat, hingga pengelolaan bukti.

Rancangan akan disesuaikan kembali berdasarkan kebutuhan implementasi dan batas waktu hackathon.