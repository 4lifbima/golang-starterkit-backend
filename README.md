# Golang Starter Kit Backend

REST API sederhana berbasis Go (Golang) yang menyediakan informasi dan dokumentasi panduan dasar mengenai pengembangan backend menggunakan konten statis (tanpa database, tanpa CRUD, dan tanpa framework eksternal).

Acuan spesifikasi proyek:
- `PRD.md` — kebutuhan fungsional dan spesifikasi endpoint.
- `RULE.md` — aturan pengembangan dan struktur proyek.

## Teknologi

Proyek ini hanya menggunakan **Go Standard Library**:
- Go 1.25+
- `net/http` (`http.ServeMux` untuk routing dan HTTP server)
- `encoding/json` (`json.NewEncoder` untuk serialisasi JSON)
- `log` (logging request, status server, dan error)
- `os` (membaca konfigurasi environment variable `PORT`)
- `net/http/httptest` (pengujian endpoint)

## Struktur Proyek

```text
golang-starterkit-backend/
├── cmd/
│   └── api/
│       └── main.go
├── docs/
│   └── output-postman/
│       ├── about-endpoint.png
│       ├── docs-endpoint.png
│       ├── guides-endpoint.png
│       ├── http-methods-endpoint.png
│       ├── root-endpoint.png
│       └── status-codes-endpoint.png
├── internal/
│   ├── data/
│   │   └── content.go
│   ├── handlers/
│   │   └── handlers.go
│   ├── models/
│   │   └── response.go
│   └── routes/
│       ├── routes.go
│       └── routes_test.go
├── .env.example
├── .gitignore
├── go.mod
├── PRD.md
├── RULE.md
└── README.md
```

## Prasyarat & Instalasi

1. Pastikan Go versi **1.25 atau lebih baru** sudah terpasang:
   ```bash
   go version
   ```
2. Masuk ke direktori proyek:
   ```bash
   cd golang-starterkit-backend
   ```
3. Tidak ada dependency eksternal yang perlu diunduh karena seluruh kode menggunakan Go Standard Library.

## Konfigurasi

Server membaca environment variable `PORT` dengan nilai default `8080`. Contoh konfigurasi tersedia pada file `.env.example`:

```env
PORT=8080
```

> Catatan: Aplikasi membaca `PORT` langsung dari environment sistem (tidak memuat file `.env` secara otomatis karena tidak menggunakan library eksternal).

Contoh mengatur `PORT` sebelum menjalankan server:

- **PowerShell (Windows):**
  ```powershell
  $env:PORT=9000
  go run ./cmd/api
  ```
- **Command Prompt (Windows):**
  ```cmd
  set PORT=9000
  go run ./cmd/api
  ```
- **Bash/Zsh (Linux/macOS):**
  ```bash
  PORT=9000 go run ./cmd/api
  ```

## Cara Menjalankan, Build, dan Pengujian

- **Menjalankan server development:**
  ```bash
  go run ./cmd/api
  ```
  Server berjalan pada `http://localhost:8080` (atau sesuai `PORT`) dan mendukung *graceful shutdown* melalui `Ctrl+C` (`SIGINT`) maupun `SIGTERM`.

- **Build binary:**
  - Windows (PowerShell/CMD):
    ```powershell
    go build -o bin/golang-starterkit-backend.exe ./cmd/api
    ```
  - Linux/macOS:
    ```bash
    go build -o bin/golang-starterkit-backend ./cmd/api
    ```

- **Menjalankan pengujian:**
  ```bash
  go test -v ./...
  ```

- **Pemeriksaan kode & format:**
  ```bash
  gofmt -l .
  go vet ./...
  ```

## Standar Respons

Seluruh endpoint mengembalikan header `Content-Type: application/json; charset=utf-8` dengan struktur JSON berikut:

- **Sukses:**
  ```json
  {
    "success": true,
    "message": "Pesan berhasil",
    "data": {}
  }
  ```
- **Error:**
  ```json
  {
    "success": false,
    "message": "Pesan error",
    "data": null
  }
  ```

## Daftar Endpoint

**Base URL:** `http://localhost:8080` (prefix versi API: `/api/v1`)

### 1. `GET /`

Menampilkan informasi dasar aplikasi.

**Request:**
```bash
curl -i http://localhost:8080/
```

**Response (`200 OK`):**
```json
{
  "success": true,
  "message": "Selamat datang di Golang Starter Kit Backend",
  "data": {
    "name": "golang-starterkit-backend",
    "description": "REST API dokumentasi dan panduan backend menggunakan Golang",
    "version": "1.0.0",
    "language": "Go"
  }
}
```

### 2. `GET /api/v1/docs`

Menampilkan dokumentasi umum proyek dan cara menggunakan API.

**Request:**
```bash
curl -i http://localhost:8080/api/v1/docs
```

**Response (`200 OK`):**
```json
{
  "success": true,
  "message": "Dokumentasi API berhasil diambil",
  "data": {
    "title": "Dokumentasi Golang Backend",
    "content": "API merupakan antarmuka yang memungkinkan komunikasi antar aplikasi.",
    "topics": [
      "REST API",
      "HTTP Methods",
      "HTTP Status Codes",
      "JSON Response"
    ]
  }
}
```

### 3. `GET /api/v1/guides`

Menampilkan kumpulan panduan dasar backend development.

**Request:**
```bash
curl -i http://localhost:8080/api/v1/guides
```

**Response (`200 OK`):**
```json
{
  "success": true,
  "message": "Panduan berhasil diambil",
  "data": [
    {
      "id": 1,
      "title": "Pengenalan REST API",
      "content": "REST API merupakan arsitektur komunikasi berbasis HTTP."
    },
    {
      "id": 2,
      "title": "Pengenalan Golang",
      "content": "Golang merupakan bahasa pemrograman yang dikembangkan oleh Google."
    },
    {
      "id": 3,
      "title": "Struktur Backend",
      "content": "Struktur backend membantu mengorganisasi kode agar lebih mudah dikelola."
    }
  ]
}
```

### 4. `GET /api/v1/http-methods`

Menampilkan informasi HTTP methods yang umum digunakan dalam REST API.

**Request:**
```bash
curl -i http://localhost:8080/api/v1/http-methods
```

**Response (`200 OK`):**
```json
{
  "success": true,
  "message": "HTTP methods berhasil diambil",
  "data": [
    {
      "method": "GET",
      "description": "Mengambil atau membaca data."
    },
    {
      "method": "POST",
      "description": "Mengirim atau membuat data baru."
    },
    {
      "method": "PUT",
      "description": "Memperbarui seluruh representasi data."
    },
    {
      "method": "PATCH",
      "description": "Memperbarui sebagian data."
    },
    {
      "method": "DELETE",
      "description": "Menghapus data."
    }
  ]
}
```

### 5. `GET /api/v1/status-codes`

Menampilkan informasi HTTP status codes.

**Request:**
```bash
curl -i http://localhost:8080/api/v1/status-codes
```

**Response (`200 OK`):**
```json
{
  "success": true,
  "message": "HTTP status codes berhasil diambil",
  "data": [
    {
      "code": 200,
      "name": "OK",
      "description": "Permintaan berhasil diproses."
    },
    {
      "code": 201,
      "name": "Created",
      "description": "Resource berhasil dibuat."
    },
    {
      "code": 400,
      "name": "Bad Request",
      "description": "Permintaan tidak valid."
    },
    {
      "code": 401,
      "name": "Unauthorized",
      "description": "Autentikasi diperlukan."
    },
    {
      "code": 403,
      "name": "Forbidden",
      "description": "Akses ditolak."
    },
    {
      "code": 404,
      "name": "Not Found",
      "description": "Resource tidak ditemukan."
    },
    {
      "code": 500,
      "name": "Internal Server Error",
      "description": "Terjadi kesalahan pada server."
    }
  ]
}
```

### 6. `GET /api/v1/about`

Menampilkan informasi mengenai proyek dan teknologi yang digunakan.

**Request:**
```bash
curl -i http://localhost:8080/api/v1/about
```

**Response (`200 OK`):**
```json
{
  "success": true,
  "message": "Informasi proyek berhasil diambil",
  "data": {
    "project": "Golang Starter Kit Backend",
    "language": "Go",
    "architecture": "REST API",
    "database": null,
    "framework": "net/http",
    "storage": "Static Content"
  }
}
```

## Contoh Respons Error

### `404 Not Found` (Endpoint Tidak Ditemukan)

**Request:**
```bash
curl -i http://localhost:8080/api/v1/tidak-ada
```

**Response:**
```json
{
  "success": false,
  "message": "Endpoint tidak ditemukan",
  "data": null
}
```

### `405 Method Not Allowed` (Method Tidak Didukung)

**Request:**
```bash
curl -i -X POST http://localhost:8080/api/v1/docs
```

**Response** (menyertakan header `Allow: GET`):
```json
{
  "success": false,
  "message": "Method tidak didukung",
  "data": null
}
```

### `500 Internal Server Error`

Dikembalikan apabila terjadi kesalahan internal (misalnya *panic* atau gagal encoding JSON) tanpa mengekspos detail internal server kepada client:

```json
{
  "success": false,
  "message": "Terjadi kesalahan pada server",
  "data": null
}
```

## Dokumentasi Testing API (Postman)

Berikut hasil pengujian manual seluruh endpoint pada `http://localhost:8080` menggunakan **Postman** (seluruh gambar tersimpan di `docs/output-postman/`).

| No | Method | Endpoint | Status | Waktu | Ukuran | Keterangan |
| -- | ------ | -------- | ------ | ----- | ------ | ---------- |
| 1 | `GET` | `/` | `200 OK` | 3 ms | 354 B | Berhasil |
| 2 | `GET` | `/api/v1/docs` | `200 OK` | 3 ms | 388 B | Berhasil |
| 3 | `GET` | `/api/v1/guides` | `200 OK` | 2 ms | 533 B | Berhasil |
| 4 | `GET` | `/api/v1/http-methods` | `200 OK` | 1 ms | 509 B | Berhasil |
| 5 | `GET` | `/api/v1/status-codes` | `200 OK` | 1 ms | 719 B | Berhasil |
| 6 | `GET` | `/api/v1/about` | `200 OK` | 2 ms | 345 B | Berhasil |

### 1. Root Endpoint — `GET /`

![Hasil testing Postman GET /](docs/output-postman/root-endpoint.png)

### 2. Docs Endpoint — `GET /api/v1/docs`

![Hasil testing Postman GET /api/v1/docs](docs/output-postman/docs-endpoint.png)

### 3. Guides Endpoint — `GET /api/v1/guides`

![Hasil testing Postman GET /api/v1/guides](docs/output-postman/guides-endpoint.png)

### 4. HTTP Methods Endpoint — `GET /api/v1/http-methods`

![Hasil testing Postman GET /api/v1/http-methods](docs/output-postman/http-methods-endpoint.png)

### 5. Status Codes Endpoint — `GET /api/v1/status-codes`

![Hasil testing Postman GET /api/v1/status-codes](docs/output-postman/status-codes-endpoint.png)

### 6. About Endpoint — `GET /api/v1/about`

![Hasil testing Postman GET /api/v1/about](docs/output-postman/about-endpoint.png)

