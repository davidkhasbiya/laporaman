# Integrasi VirusTotal API — Investigator LaporAman

Dokumentasi ini menjelaskan konfigurasi, kontrak API, penanganan error, keamanan, dan batasan interpretasi untuk fitur pemeriksaan reputasi domain menggunakan VirusTotal API v3 pada modul Investigator.

---

## 1. Konfigurasi `VIRUSTOTAL_API_KEY`

Tambahkan variabel berikut pada `backend/.env` (jangan pernah commit `.env` ke Git):

```env
VIRUSTOTAL_API_KEY=your_virustotal_api_key_here
```

- Jika `VIRUSTOTAL_API_KEY` kosong atau tidak disetel, backend **tetap dapat berjalan** untuk seluruh fitur LaporAman lainnya.
- Pemanggilan endpoint VirusTotal akan mengembalikan `503 Service Unavailable` (`VIRUSTOTAL_UNAVAILABLE`) tanpa membocorkan detail konfigurasi.

---

## 2. Menjalankan Backend

Dari direktori `backend`:

```bash
go run ./cmd/api
```

---

## 3. Endpoint & Contoh Request

- **Method & Path**: `POST /api/v1/investigator/virustotal/check`
- **Authentication**: `Authorization: Bearer <SUPABASE_ACCESS_TOKEN>`
- **Authorization**: Hanya akun dengan role `investigator` yang diizinkan.

### Request Body

```json
{
  "domain": "example.com"
}
```

### Response Sukses (`200 OK`)

```json
{
  "success": true,
  "message": "Pemeriksaan VirusTotal selesai.",
  "data": {
    "domain": "example.com",
    "found": true,
    "reputation": -5,
    "last_analysis_stats": {
      "malicious": 2,
      "suspicious": 1,
      "harmless": 50,
      "undetected": 10,
      "timeout": 0
    },
    "last_analysis_date": "2023-11-14T22:13:20Z"
  }
}
```

---

## 4. Error Codes

| HTTP Status | Error Code | Keterangan |
| :--- | :--- | :--- |
| `400` | `VALIDATION_ERROR` / `INVALID_DOMAIN` | Format JSON tidak valid atau domain tidak valid (IP/localhost/port ditolak). |
| `401` | `UNAUTHORIZED` | Bearer token tidak ada atau tidak valid. |
| `403` | `FORBIDDEN` | Pengguna terautentikasi tetapi bukan role `investigator`. |
| `404` | `VIRUSTOTAL_NOT_FOUND` | Laporan domain tidak ditemukan pada VirusTotal (bukan berarti berbahaya). |
| `429` | `VIRUSTOTAL_RATE_LIMITED` | Kuota / rate limit API VirusTotal tercapai. |
| `503` | `VIRUSTOTAL_UNAVAILABLE` | API key belum dikonfigurasi, ditolak provider, atau layanan tidak tersedia. |
| `504` | `VIRUSTOTAL_TIMEOUT` | Permintaan ke VirusTotal melebihi batas waktu. |

---

## 5. Pertimbangan Rate Limit

- Client VirusTotal tidak melakukan retry otomatis agar tidak menghabiskan kuota API secara diam-diam.
- Pada frontend, request hanya dikirim saat Investigator menekan tombol **"Periksa dengan VirusTotal"** (tidak otomatis saat halaman dibuka).

---

## 6. Keamanan & Privasi

- `VIRUSTOTAL_API_KEY` hanya dibaca di backend dan tidak pernah dikirim ke frontend atau dicatat dalam log.
- Input domain dinormalisasi dan divalidasi dengan `websitecheck.NormalizeTarget` sebelum memanggil API VirusTotal untuk mencegah SSRF.

---

## 7. Batasan Interpretasi Hasil

- Hasil VirusTotal merupakan **indikator reputasi eksternal** dan **bukan vonis final**.
- Nilai `reputation` negatif atau `harmless` tinggi tidak otomatis menentukan status laporan. Investigator harus menggabungkannya dengan bukti laporan internal.

---

## 8. Prosedur Pengujian Manual

1. Jalankan backend (`cd backend && go run ./cmd/api`) dan frontend (`cd frontend && npm run dev`).
2. Login sebagai akun ber-role **Investigator**.
3. Buka `/dashboard/investigator/kandidat/<domain>`.
4. Klik **"Periksa dengan VirusTotal"** pada panel *Analisis Reputasi VirusTotal* menggunakan domain aman (mis. `example.com`) dan verifikasi statistik serta waktu analisis tampil dengan benar.
