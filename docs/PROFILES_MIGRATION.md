# Menyiapkan profil dan role Supabase

Migration SQL: [`migrations/20261202101500_create_profiles.sql`](./migrations/20261202101500_create_profiles.sql)

Migration ini membuat `public.profiles`, membuat profil otomatis untuk user baru
Supabase Auth, mengisi profil untuk user yang sudah ada, dan mengaktifkan RLS.
Role default adalah `masyarakat`. Role `investigator` hanya diambil dari
`app_metadata` tepercaya (`investigator` atau `admin`) atau diberikan
administrator melalui SQL Editor.

## Menjalankan migration

1. Buka proyek LaporAman di Supabase Dashboard.
2. Buka **SQL Editor** dan buat query baru.
3. Salin seluruh isi file migration di atas ke editor.
4. Pastikan proyek Supabase yang dipilih benar, lalu jalankan query secara manual.
5. Pastikan query selesai tanpa error. Migration ini tidak dijalankan otomatis
   oleh aplikasi.

Jangan menambahkan API key, service role key, atau password ke migration maupun
source code.

## Membuat akun Investigator

1. Buat atau undang akun melalui Supabase Auth Dashboard atau proses admin
   tepercaya. Registrasi publik Investigator tidak tersedia.
2. Akun baru otomatis memperoleh profil `masyarakat`, kecuali proses Auth Admin
   tepercaya membuat user dengan `app_metadata.role` bernilai `investigator`.
3. Jika akun sudah dibuat tanpa role tepercaya, administrator dapat mengubah
   profilnya melalui SQL Editor dengan mencocokkan email akun:

   ```sql
   UPDATE public.profiles AS profile
   SET role = 'investigator'
   FROM auth.users AS auth_user
   WHERE profile.id = auth_user.id
     AND lower(auth_user.email) = lower('investigator@example.com')
   RETURNING profile.id, profile.email, profile.role;
   ```

   Pastikan hasil mengembalikan tepat satu akun yang dimaksud. SQL Editor
   menggunakan akses administratif; jangan menyediakan query perubahan role ini
   melalui frontend.

## Pemeriksaan

### Masyarakat

1. Login menggunakan Google OAuth.
2. Di SQL Editor, periksa profil akun yang baru dibuat:

   ```sql
   SELECT id, full_name, email, role, avatar_url, created_at, updated_at
   FROM public.profiles
   WHERE lower(email) = lower('email-akun-uji@example.com');
   ```

3. Pastikan terdapat satu baris, `id` sama dengan ID user di Auth, dan role
   bernilai `masyarakat`. Nama dan avatar diisi jika disediakan Google.

### Investigator dan pembatasan akses

1. Buat akun Investigator melalui langkah administrator di atas, lalu login
   melalui form Investigator.
2. Pastikan role baris profil adalah `investigator` dan dashboard mengenali
   role tersebut.
3. Login menggunakan akun masyarakat dan pastikan akun itu tidak dapat membuka
   dashboard Investigator.
4. Dari sesi pengguna terautentikasi, pastikan pembacaan profil sendiri berhasil
   dan pembacaan profil pengguna lain tidak mengembalikan data.
5. Coba mengubah `role` melalui Supabase client sebagai pengguna biasa. Operasi
   harus ditolak oleh hak kolom/RLS. Pembaruan `full_name` atau `avatar_url`
   hanya boleh memengaruhi profil milik sesi tersebut.

Backend API tetap harus memvalidasi JWT lalu memeriksa `profiles.role` sendiri;
RLS dan pemeriksaan role pada frontend bukan pengganti otorisasi backend.
