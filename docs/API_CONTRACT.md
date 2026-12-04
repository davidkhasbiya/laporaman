# LaporAman — API Contract

## 1. Overview

Dokumen ini menjelaskan standar komunikasi antara frontend LaporAman dan backend menggunakan REST API.

API digunakan untuk mendukung fitur utama aplikasi, yaitu:
- Pemeriksaan website.
- Analisis website menggunakan AI.
- Pelaporan website mencurigakan.
- Pengelolaan laporan.
- Pelacakan laporan.
- Dashboard investigator.

Dokumen ini menjadi acuan implementasi API agar frontend dan backend menggunakan format komunikasi yang konsisten.

## 2. API Technology

| Component | Technology |
|---|---|
| Backend Framework | Golang + Gin |
| API Architecture | REST API |
| Data Format | JSON |
| Database | Supabase PostgreSQL |
| Authentication | Supabase Auth |
| API Version | v1 |
| Base URL (Local) | `http://localhost:8080/api/v1` |

## 3. API Standards

### 3.1 HTTP Methods

| Method | Purpose |
|---|---|
| GET | Mengambil data |
| POST | Membuat data atau menjalankan proses |
| PATCH | Memperbarui sebagian data |
| DELETE | Menghapus data jika memang diperlukan |

### 3.2 Response Format

Semua response menggunakan format JSON.

Response berhasil:

```json
{
  "success": true,
  "message": "Request berhasil diproses",
  "data": {}
}
```

Response gagal:

```json
{
  "success": false,
  "message": "Terjadi kesalahan",
  "error": {
    "code": "VALIDATION_ERROR",
    "details": "URL tidak valid"
  }
}
```

### 3.3 HTTP Status Codes

| Status Code | Description |
|---|---|
| 200 | Request berhasil |
| 201 | Data berhasil dibuat |
| 400 | Request tidak valid |
| 401 | Belum terautentikasi |
| 403 | Tidak memiliki izin |
| 404 | Data tidak ditemukan |
| 409 | Terjadi konflik data |
| 422 | Data tidak dapat diproses |
| 429 | Terlalu banyak request |
| 500 | Kesalahan server |

## 4. Authentication and Authorization

Autentikasi pengguna dikelola menggunakan Supabase Auth.

Frontend mengirimkan access token melalui HTTP Authorization Header.

Format:

```http
Authorization: Bearer <SUPABASE_ACCESS_TOKEN>
```

Ketentuan:
- Endpoint publik tidak membutuhkan autentikasi.
- Endpoint pengguna membutuhkan access token yang valid.
- Endpoint investigator hanya dapat diakses oleh role investigator atau admin.
- Backend harus memvalidasi JWT dan role pengguna.
- Role tidak boleh dipercaya hanya berdasarkan data yang dikirimkan frontend.

### Role Access

| Role | Permission |
|---|---|
| Guest | Memeriksa website dan mengirim laporan anonim |
| Masyarakat | Memeriksa website, mengirim laporan, melihat laporan miliknya |
| Investigator | Melihat dan memeriksa laporan |
| Admin | Mengelola akses dan seluruh data sesuai kewenangan |

Role aplikasi masyarakat dan investigator disimpan pada `public.profiles`. Backend
harus memvalidasi JWT Supabase lalu mengambil role tepercaya dari database; jangan
mengandalkan role yang dikirim dari browser atau `user_metadata`.

## 5. API Endpoints

Base URL:

```text
/api/v1
```

### 5.1 Check Website

**Endpoint:**

```http
POST /check
```

Description:

Memeriksa domain menggunakan ringkasan laporan internal LaporAman yang cocok
secara persis. Provider eksternal ikut ditampilkan sebagai tidak tersedia sampai
integrasi nyata dan kredensial backend tersedia. Endpoint ini tidak mengunjungi
URL yang dikirim pengguna.

Authentication: Optional.

Request Body:

```json
{
  "url": "https://example.com"
}
```

Success Response:

```json
{
  "success": true,
  "message": "Pemeriksaan selesai.",
  "data": {
    "domain": "example.com",
    "status": "no_indicator",
    "reasons": [
      "Tidak ditemukan indikator pada sumber yang berhasil diperiksa.",
      "Hasil ini bukan jaminan bahwa website aman."
    ],
    "checked_at": "2026-12-02T10:00:00Z",
    "sources": [
      {
        "name": "Data internal LaporAman",
        "kind": "internal",
        "status": "checked",
        "summary": "Tidak ditemukan laporan internal untuk domain ini.",
        "checked_at": "2026-12-02T10:00:00Z",
        "internal_reports": {
          "total_reports": 0,
          "verified_reports": 0,
          "unverified_reports": 0,
          "verified_categories": [],
          "unverified_categories": []
        }
      },
      {
        "name": "Google Safe Browsing",
        "kind": "external",
        "status": "unavailable",
        "summary": "API key belum dikonfigurasi; tidak ada request yang dikirim."
      }
    ]
  }
}
```

Status:
- `risky`: sumber yang berhasil diperiksa menemukan laporan internal yang telah diverifikasi atau indikator provider yang nyata.
- `needs_review`: hanya ada laporan belum diverifikasi atau tidak ada sumber pemeriksaan yang berhasil.
- `no_indicator`: sedikitnya satu sumber berhasil diperiksa dan tidak menemukan indikator; hasil ini bukan jaminan website aman.

Catatan:
- Response `sources` mempertahankan status setiap sumber, termasuk ketika hasil antar-sumber berbeda.
- Ringkasan sumber internal hanya memuat jumlah laporan dan kategori, tidak memuat identitas, deskripsi, bukti, atau catatan pelapor.
- Validasi URL di frontend dan backend membatasi panjang hingga 300 karakter, protokol HTTP/HTTPS, satu domain publik, dan menolak IP, localhost, port, serta kredensial.
- Domain dinormalisasi ke lowercase ASCII/IDNA dan dicocokkan secara exact, bukan substring.
- Sumber yang belum dikonfigurasi tidak boleh dilaporkan sebagai sudah diperiksa.

### 5.2 Create Report

**Endpoint:**

```http
POST /api/v1/reports
```

Description:

Membuat laporan website mencurigakan dari masyarakat.

Authentication: Optional. Use a valid Supabase access token in the `Authorization`
header for an account report. Without a token, the report is anonymous.

Request Body:

```json
{
  "url": "https://example.com",
  "category": "phishing",
  "description": "Website ini meminta informasi login melalui tautan yang mencurigakan."
}
```

Category:
- `online_gambling`
- `phishing`
- `digital_fraud`
- `other`

Success Response:

```json
{
  "success": true,
  "message": "Laporan berhasil dikirim",
  "data": {
    "id": "uuid",
    "url": "https://example.com",
    "category": "phishing",
    "status": "pending_review",
    "tracking_token": "generated-256-bit-base64url-token",
    "created_at": "2026-12-05T10:00:00Z"
  }
}
```

Catatan:
- `user_id` diambil dari access token jika pengguna login.
- Backend memverifikasi access token melalui Supabase Auth dan mengambil role dari `public.profiles`. Hanya role `masyarakat` yang dapat mengirim laporan menggunakan akun.
- Tanpa access token, backend menyimpan `user_id` sebagai `NULL`.
- `status` selalu ditetapkan backend menjadi `pending_review`.
- Jika anonim, backend menghasilkan token pelacakan acak.
- Token asli hanya diberikan ketika laporan berhasil dibuat dan tidak disimpan dalam bentuk teks biasa.
- `tracking_token_hash` disimpan dalam bentuk SHA-256 dan tidak pernah dikembalikan.
- Token pelacakan tidak boleh dimasukkan ke log aplikasi.
- Validasi URL dan batas panjang input wajib diterapkan.

### 5.3 Track Report

**Endpoint:**

```http
POST /api/v1/reports/track
```

Request body:

```json
{
  "tracking_token": "generated-256-bit-base64url-token"
}
```

Endpoint menghitung SHA-256 token lalu mencari laporan berdasarkan
`tracking_token_hash`. Token dikirim melalui body, bukan path URL, agar tidak
terekam pada access log. Response hanya berisi ID, URL, kategori, status, dan
waktu laporan; tidak mengembalikan identitas pelapor, hash, maupun token.

### 5.4 Get My Reports

**Endpoint:**

```http
GET /api/v1/reports/me
```

Description:

Mengambil daftar laporan yang dibuat menggunakan akun Masyarakat terautentikasi.
Laporan anonim tidak termasuk.

Authentication: Required. Backend memvalidasi access token melalui Supabase Auth
dan membaca role dari `public.profiles`. Hanya role `masyarakat` yang diizinkan.

Query Parameters:

| Parameter | Type | Description |
|---|---|---|
| page | Integer | Nomor halaman, default 1 |
| limit | Integer | Jumlah data per halaman, default 10, maksimum 100 |
| status | String | Filter status yang terdaftar |
| search | String | Pencarian nama domain pada `normalized_url` |

Success Response:

```json
{
  "success": true,
  "message": "Data laporan berhasil diambil",
  "data": {
    "items": [
      {
        "id": "uuid",
        "url": "https://example.com",
        "category": "phishing",
        "status": "pending_review",
        "created_at": "2026-12-05T10:00:00Z"
      }
    ],
    "pagination": {
      "page": 1,
      "limit": 10,
      "total": 1
    }
  }
}
```

Catatan:
- Backend mengambil `user_id` dari identitas Supabase yang sudah diverifikasi; ID dari frontend tidak diterima.
- Query database selalu dibatasi pada `user_id` terverifikasi sehingga laporan anonim dan laporan pengguna lain tidak dikembalikan.
- Endpoint ini mendukung pagination dan pencarian/filter status.
- `pagination.total` hanya menghitung laporan milik user yang terautentikasi dan cocok dengan filter.
- Urutan default adalah laporan terbaru terlebih dahulu (`created_at` menurun).

### 5.5 Get Report Detail

**Endpoint:**

```http
GET /api/v1/reports/:id
```

Description:

Mengambil detail laporan milik akun Masyarakat terautentikasi berdasarkan ID.

Authentication: Required. Backend memvalidasi access token dan role dari sumber
tepercaya. Query mensyaratkan kecocokan `id` dan `user_id`; laporan yang tidak
ditemukan atau bukan milik pengguna menghasilkan respons aman yang sama.

Success Response:

```json
{
  "success": true,
  "message": "Detail laporan berhasil diambil",
  "data": {
    "id": "uuid",
    "url": "https://example.com",
    "category": "phishing",
    "description": "Website meminta informasi login.",
    "status": "under_review",
    "created_at": "2026-12-05T10:00:00Z",
    "updated_at": "2026-12-05T11:00:00Z"
  }
}
```

Response detail tidak menyertakan `tracking_token_hash`, token asli, identitas
pelapor lain, maupun catatan internal investigator. Riwayat perubahan status
belum disediakan oleh skema saat ini; client tidak boleh membuat timeline
perkembangan yang tidak bersumber dari data.

Catatan:
- User hanya dapat melihat detail laporan miliknya.
- Endpoint ini khusus untuk role `masyarakat`; API investigator harus memakai otorisasi dan kontrak terpisah.

### 5.6 Update Report Review

**Endpoint:**

```http
PATCH /api/v1/investigator/reports/:id/review
```

Description:

Memperbarui status pemeriksaan laporan oleh investigator.

Authentication: Required.

Required Role:
- `investigator`

Request Body:

```json
{
  "status": "under_review",
  "notes": "Laporan sedang diperiksa lebih lanjut."
}
```

Status yang diperbolehkan:
- `under_review`
- `internally_verified`
- `need_more_information`
- `duplicate`
- `completed`

Success Response:

```json
{
  "success": true,
  "message": "Status laporan berhasil diperbarui",
  "data": {
    "id": "review-event-uuid",
    "report_id": "report-uuid",
    "previous_status": "pending_review",
    "status": "under_review",
    "notes": "Laporan sedang diperiksa lebih lanjut.",
    "created_at": "2026-12-05T11:00:00Z",
    "updated_at": "2026-12-05T11:00:00Z"
  }
}
```

Catatan:
- Backend dan fungsi database memvalidasi transisi status dan menyimpan catatan audit secara atomik.
- Status `pending_review` ditetapkan ketika laporan dibuat.
- Status internal tidak boleh disamakan dengan keputusan resmi panitia.
- Catatan peninjauan bersifat internal dan hanya dikembalikan pada endpoint Investigator.
- Catatan wajib 10–2000 karakter.
- Transisi yang diperbolehkan: `pending_review` → `under_review`; `under_review` → `internally_verified`, `need_more_information`, atau `duplicate`; `need_more_information` → `under_review`; `internally_verified` → `completed`. `duplicate` dan `completed` bersifat terminal.
- Jika status berubah setelah detail dimuat, endpoint mengembalikan `409`; Investigator perlu memuat ulang detail.
- `completed` berarti penanganan internal selesai, bukan berarti website aman.

### 5.7 Investigator Dashboard

**Endpoint:**

```http
GET /api/v1/investigator/dashboard
```

Description:

Mengambil ringkasan, laporan terbaru, dan kandidat investigasi untuk dashboard.

Authentication: Required.

Required Role:
- `investigator`

Success Response:

```json
{
  "success": true,
  "message": "Statistik dashboard berhasil diambil",
  "data": {
    "stats": {
      "total_reports": 100,
      "pending_review": 20,
      "under_review": 15,
      "completed_review": 40,
      "need_more_information": 15
    },
    "recent_reports": [],
    "candidates": []
  }
}
```

Catatan:
- Backend memverifikasi access token Supabase dan mengambil role dari `public.profiles`; role dari browser dan `user_metadata` tidak digunakan.
- Data lintas pengguna diambil hanya di backend menggunakan service role setelah role Investigator terverifikasi. Service role tidak boleh diekspos ke frontend dan RLS tabel tidak dilonggarkan.
- `completed_review` adalah jumlah status `internally_verified`, `duplicate`, dan `completed`. Status `completed` menandakan penanganan internal selesai, bukan bahwa website aman.
- Kandidat berstatus `pending_review`, `under_review`, atau `need_more_information`; kandidat diurutkan berdasarkan prioritas status lalu umur laporan.
- Response daftar hanya menyertakan ID, URL, kategori, status, dan waktu pembuatan. Tidak termasuk user ID atau token tracking.

### 5.8 Investigator Report List

**Endpoint:**

```http
GET /api/v1/investigator/reports
```

Mengambil daftar laporan dengan filter dan pagination yang diproses di backend.
Endpoint hanya tersedia untuk token Supabase valid dengan role `investigator`
yang diverifikasi dari `public.profiles`.

Query parameters:

| Parameter | Keterangan |
|---|---|
| `q` | Pencarian sebagian pada URL laporan |
| `status` | Salah satu status laporan yang tersedia |
| `category` | `online_gambling`, `phishing`, `digital_fraud`, atau `other` |
| `page` | Halaman mulai dari 1; default 1 |
| `limit` | Jumlah item per halaman; default 20, maksimum 100 |

Response `data` berisi `items` serta `pagination` (`page`, `limit`, `total`,
`total_pages`). Item hanya memuat ID, URL, kategori, status, dan waktu laporan.
Kolom identitas pelapor, hash/token tracking, serta catatan internal tidak
diambil maupun dikembalikan. Filter dan pagination diterapkan di Supabase oleh
backend; RLS tidak dilonggarkan.

### 5.9 Investigator Report Detail

**Endpoint:**

```http
GET /api/v1/investigator/reports/:id
```

Mengambil detail laporan untuk proses peninjauan investigator.

Authentication: Required. Required Role: `investigator`.

Response memuat ID, URL, kategori, deskripsi laporan, status, waktu dibuat,
waktu diperbarui, transisi yang saat ini diperbolehkan, dan riwayat catatan
peninjauan internal. Riwayat tidak menyertakan identitas Investigator.
`tracking_token_hash`, token asli, dan identitas pelapor tidak dikembalikan.
Backend memverifikasi token dan role sebelum membaca laporan maupun riwayat.
Riwayat diurutkan dari catatan terbaru dan mencakup status sebelumnya, status
baru, catatan, serta waktu perubahan. Bukti belum disertakan karena alur
pelaporan saat ini belum menyediakan upload atau penyimpanan bukti.
Response juga memuat `review_history_available`. Jika tabel riwayat belum ada
(migration belum diterapkan), detail laporan tetap tersedia dengan riwayat
kosong dan nilai `false`; pembaruan status dinonaktifkan sampai migration
diterapkan. Riwayat kosong dengan nilai `true` berarti tabel tersedia tetapi
belum ada catatan.

ID yang bukan UUID menghasilkan `400 INVALID_REPORT_ID`; laporan yang tidak
ditemukan menghasilkan `404 REPORT_NOT_FOUND`. Kesalahan database menghasilkan
`500 INTERNAL_ERROR` tanpa detail internal pada response.

### 5.10 Investigator Website Candidates

**Endpoints:**

```http
GET /api/v1/investigator/candidates
GET /api/v1/investigator/candidates/:domain
```

Kedua endpoint hanya tersedia untuk token Supabase valid dengan role
`investigator` yang diverifikasi backend dari `public.profiles`. Daftar
mengelompokkan laporan berdasarkan hostname hasil normalisasi yang sama persis;
hostname `www` dan non-`www` tetap merupakan domain berbeda. Pencarian `q`
hanya mencari bagian dari hostname, bukan menggabungkan domain dengan pencocokan
substring. Filter status dan kategori diterapkan di database sebelum agregasi,
sehingga ringkasan jumlah pada hasil daftar mencerminkan laporan yang cocok
dengan filter tersebut.

Query parameters untuk daftar:

| Parameter | Keterangan |
|---|---|
| `q` | Pencarian sebagian pada hostname, hanya karakter alfanumerik, titik, dan tanda hubung |
| `status` | Salah satu status laporan yang tersedia |
| `category` | `online_gambling`, `phishing`, `digital_fraud`, atau `other` |
| `page` | Halaman mulai dari 1; default 1 |
| `limit` | Jumlah domain per halaman; default 20, maksimum 100 |

Setiap item memuat hostname, jumlah laporan, jumlah status `internally_verified`,
jumlah status lainnya, hitungan kategori dan status, serta waktu laporan
terbaru. Status selain `internally_verified` tidak menyatakan bahwa domain
berbahaya. Urutan daftar menggunakan waktu terbaru lalu hostname sebagai
pengurutan stabil.

Detail kandidat memuat ringkasan lengkap domain, maksimal 100 laporan terkait
terbaru, penanda jika daftar laporan dipotong, dan riwayat catatan review untuk
laporan yang disertakan jika tabel `report_review_history` tersedia. Respons
tidak menyertakan deskripsi laporan, identitas pelapor, hash/token tracking,
atau identitas investigator. Bila tabel review belum tersedia, detail tetap
berhasil dengan `review_history: []` dan `review_history_available: false`.
Domain yang tidak valid menghasilkan `400 INVALID_DOMAIN`; kandidat yang tidak
ditemukan menghasilkan `404 CANDIDATE_NOT_FOUND`. Kesalahan internal tidak
mengembalikan detail Supabase.

Agregasi dan pagination dijalankan di PostgreSQL melalui RPC
`list_investigator_candidates` dan `get_investigator_candidate`. RPC hanya
dapat dipanggil backend dengan `service_role`; policy RLS yang sudah ada tidak
diubah.

## 6. Report Status Flow

Status laporan mengikuti alur pemeriksaan internal.

```text
pending_review
      |
      v
under_review
      |
      +-------------------------------+
      |               |               |
      v               v               v
internally_      need_more_        duplicate
verified         information       (terminal)
      |               |
      v               +-----> under_review
completed                    (setelah tinjau ulang)
(terminal)
```

Catatan:
- Alur tersebut merupakan gambaran umum, bukan satu-satunya transisi yang diperbolehkan.
- Investigator dapat memperbarui status sesuai hasil pemeriksaan.
- Status `duplicate` digunakan jika laporan merupakan duplikat berdasarkan hasil pemeriksaan.
- Status `completed` berarti proses penanganan internal telah selesai, bukan berarti website telah diblokir.

## 7. URL Validation

Semua endpoint yang menerima URL harus menerapkan validasi.

Ketentuan:
- Hanya menerima protokol `http` dan `https`.
- Menolak URL dengan username atau password.
- Menolak alamat localhost dan IP internal.
- Menolak port yang tidak diperbolehkan sesuai aturan aplikasi.
- Membatasi panjang URL.
- Melakukan normalisasi URL untuk pencocokan duplikat.
- Melindungi layanan pemeriksaan dari SSRF dan redirect ke alamat internal.

Validasi juga harus dilakukan ketika mengikuti redirect atau mengambil informasi dari website eksternal.

## 8. Error Handling

Format error response:

```json
{
  "success": false,
  "message": "URL tidak valid",
  "error": {
    "code": "INVALID_URL",
    "details": "Gunakan alamat website dengan protokol HTTP atau HTTPS."
  }
}
```

Daftar error code:

| Error Code | Description |
|---|---|
| INVALID_URL | URL tidak valid |
| VALIDATION_ERROR | Data request tidak memenuhi ketentuan |
| UNAUTHORIZED | Pengguna belum login atau token tidak valid |
| FORBIDDEN | Tidak memiliki izin |
| INVALID_REPORT_ID | ID laporan bukan UUID yang valid |
| REPORT_NOT_FOUND | Laporan tidak ditemukan |
| INVALID_TRACKING_TOKEN | Token pelacakan tidak valid |
| DUPLICATE_REPORT | Laporan terdeteksi duplikat |
| ANALYSIS_FAILED | Pemeriksaan website gagal |
| RATE_LIMITED | Batas request tercapai |
| INTERNAL_ERROR | Kesalahan internal server |

## 9. API Security

Ketentuan keamanan API:
1. Semua endpoint menggunakan HTTPS ketika sudah deployment.
2. Validasi seluruh input dari pengguna.
3. Gunakan JWT Supabase untuk autentikasi.
4. Terapkan role-based authorization di backend.
5. Jangan mengekspos API key atau service role key ke frontend.
6. Terapkan rate limiting pada endpoint publik.
7. Lindungi proses pemeriksaan website dari SSRF.
8. Jangan mencatat access token dan tracking token ke log.
9. Batasi akses file bukti menggunakan signed URL.
10. Gunakan CORS hanya untuk origin frontend yang diizinkan.

## 10. MVP API Priority

| Endpoint | Priority | Feature |
|---|---|---|
| POST /check | Required | Pemeriksaan domain dari sumber internal |
| POST /reports | Required | Pelaporan |
| POST /reports/track | Required | Pelacakan menggunakan token rahasia |
| GET /reports/me | Required | Daftar laporan milik Masyarakat |
| GET /reports/:id | Required | Detail laporan milik Masyarakat |
| PATCH /investigator/reports/:id/review | Required | Pembaruan status dan catatan internal Investigator |
| GET /investigator/dashboard | Required | Ringkasan, laporan terbaru, dan kandidat Investigator |
| GET /investigator/reports | Required | Daftar laporan Investigator dengan filter dan pagination |
| GET /investigator/reports/:id | Required | Detail laporan untuk Investigator |
| GET /investigator/candidates | Required | Agregasi kandidat hostname dengan filter dan pagination |
| GET /investigator/candidates/:domain | Required | Ringkasan domain dan laporan terkait |

## 11. Future Improvements

Endpoint berikut dapat ditambahkan apabila waktu dan kebutuhan memungkinkan:
- Upload dan pengelolaan bukti laporan.
- Riwayat perubahan status laporan.
- Notifikasi perubahan status.
- Pengelolaan kandidat website.
- Filter dan pencarian laporan lanjutan.
- Riwayat pemeriksaan website.

## 12. Conclusion

API Contract LaporAman menjadi pedoman komunikasi antara frontend dan backend.

Dengan kontrak API yang konsisten, pengembangan menggunakan Next.js, Golang + Gin, dan Supabase dapat dilakukan secara terstruktur.

Seluruh endpoint dirancang berdasarkan kebutuhan MVP agar implementasi tetap realistis dalam batas waktu hackathon.