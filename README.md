# Kasir Toko (Full-Stack POS & Inventory Management)

Aplikasi kasir dan manajemen barang berbasis web yang dibangun secara *full-stack* dengan **Go**, **PostgreSQL**, dan **TypeScript (Vite)**. Proyek ini juga dilengkapi *containerization* menggunakan **Docker** serta **Nginx** sebagai *reverse proxy* dengan HTTPS di server **Debian Linux**.

---

## Fitur Utama

- **Manajemen Barang (Full CRUD):**
  - Menampilkan daftar barang (`GET /barang`).
  - Menambahkan barang baru (`POST /barang`).
  - Mengubah data barang (`PUT /barang?id={id}`).
  - Menghapus barang (`DELETE /barang?id={id}`).
- **Transaksi Aman (`FOR UPDATE`):** Menggunakan *database transaction* PostgreSQL dengan row-level locking (`FOR UPDATE`) untuk mencegah konflik data saat terjadi akses bersamaan.
- **Persistensi Data dengan Docker:** PostgreSQL dijalankan di dalam container Docker dengan *volume* agar data tetap tersimpan meskipun container di-restart.
- **Reverse Proxy & HTTPS:** Lalu lintas aplikasi diteruskan melalui Nginx menggunakan HTTPS pada port `8443`.

---

## Arsitektur & Teknologi

| Lapisan | Teknologi |
| :--- | :--- |
| **Backend** | Go (`config`, `models`, `handlers`) |
| **Frontend** | TypeScript, Vite |
| **Database** | PostgreSQL (Docker) |
| **Web Server / Proxy** | Nginx (Reverse Proxy + HTTPS) |
| **Server / Lingkungan** | Debian Linux (SSH) |

---

## Struktur Proyek

```text
kasir-toko/
├── config/             # Konfigurasi koneksi database
├── models/             # Definisi struct / model data
├── handlers/           # Logika HTTP handler (CRUD & transaksi)
├── frontend/           # Aplikasi antarmuka TypeScript + Vite
├── docker-compose.yml  # Konfigurasi PostgreSQL di Docker
├── .env.example        # Contoh variabel environment (tanpa password asli)
├── schema.sql          # Struktur tabel PostgreSQL
└── main.go             # Entry point server Go

Prasyarat

Pastikan di komputer atau server sudah terpasang:
- Go
- Node.js & npm
- Docker & Docker Compose
- Git

Cara Menjalankan (Full Setup)
1. Clone Repository
git clone [https://github.com/myhome-work/kasir-toko.git](https://github.com/myhome-work/kasir-toko.git)
cd kasir-toko

2. Siapkan Environment Variable (.env)
Buat file .env di folder utama proyek (atau salin dari .env.example jika tersedia):
cp .env.example .env

Isi dengan konfigurasi database kamu sendiri:
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=ganti_dengan_password_kamu
DB_NAME=kasir_toko

Catatan: Jangan pernah meng-commit file .env ke GitHub.

3. Jalankan PostgreSQL dengan Docker
docker compose up -d
Pastikan container sudah berjalan dengan:
docker ps

4. Siapkan Tabel Database (psql)
Jika aplikasi belum membuat tabel otomatis, jalankan file schema.sql ke dalam container PostgreSQL:
docker exec -i <nama_container_postgres> psql -U postgres -d kasir_toko < schema.sql
(Ganti <nama_container_postgres> sesuai nama container yang muncul di docker ps.)

5. Jalankan Backend (Go)
go mod tidy
go run main.go

6. Jalankan Frontend (TypeScript / Vite)
Buka terminal baru, lalu masuk ke folder frontend:
cd frontend
npm install
npm run dev
Buka URL lokal yang ditampilkan oleh Vite di browser.

Menjalankan di Server Produksi (Opsional)
Untuk deployment di server Linux seperti Debian:
1.Build frontend untuk produksi:
cd frontend
npm run build

2.Jalankan binary backend Go (misalnya sebagai service systemd).
3.Konfigurasi Nginx sebagai reverse proxy untuk menyajikan hasil build frontend (frontend/dist) dan meneruskan request API ke backend Go melalui HTTPS di port 8443.

Endpoint API
Method |	Endpoint |	Deskripsi
GET |	/barang |	Mengambil daftar seluruh barang
POST |	/barang |	Menambahkan barang baru
PUT |	/barang?id={id} |	Memperbarui data barang berdasarkan ID
DELETE	/barang?id={id} |	Menghapus barang berdasarkan ID

Tangkapan Layar

Tambahkan screenshot aplikasi di folder docs/ lalu arahkan path-nya di bawah ini.

Lisensi

Proyek ini dibuat untuk keperluan pembelajaran dan portofolio.

