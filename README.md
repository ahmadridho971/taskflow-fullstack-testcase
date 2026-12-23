# TaskFlow — Fullstack Task-Todo & Audit Log System

Solusi **Case Test Role: Fullstack** menggunakan stack rekomendasi bernilai tambah maksimal:
- **Bahasa & Framework**: **Go (Golang)** + **GoFiber v2**
- **Kombinasi Database**:
  - **PostgreSQL**: Menyimpan data relasional sesuai ERD (`users`, `positions`, `user_positions`, `tasks`) dengan integritas Foreign Key & constraint.
  - **MongoDB**: Menyimpan **Audit Log** (`audit_logs` collection) yang bersifat *append-only* dengan payload `before_data` & `after_data` yang dinamis.
- **Pola Akses Data**: **DAO (Data Access Object) Pattern** berbasis interface (`internal/dao/`) yang memisahkan layer bisnis (*service*) dari detail query database.
- **Frontend**: **React + TypeScript + Vite + Tailwind CSS** (tampilan web responsif untuk desktop & mobile).

---

## Opsi 1: Menjalankan Full-Stack dengan Docker Compose (Direkomendasikan untuk Reviewer)
```bash
docker compose up --build -d
```
- **Frontend Web UI**: `http://localhost:3000`
- **Backend API**: `http://localhost:8080`

Akun demo otomatis dibuat saat startup pertama:
- **Username**: `admin` | **Password**: `admin123`
- **Username**: `budi` | **Password**: `budi123`

---

## Opsi 2: Menjalankan Secara Manual (Development Mode)

### 1. Jalankan PostgreSQL & MongoDB saja
```bash
docker compose up -d postgres mongodb
```
*(Atau gunakan PostgreSQL & MongoDB lokal dan jalankan `backend/migrations/001_init.sql` pada database `tasktodo_db`.)*

### 2. Jalankan Backend (GoFiber)
```bash
cd backend
cp .env.example .env
go run ./cmd/main.go
```

### 3. Jalankan Frontend (React + Vite)
```bash
cd frontend
npm install
npm run dev
```
Buka `http://localhost:5173`.

---

## Pengujian & Dokumentasi API
- **Unit Test Backend** (memverifikasi Service, Auth, Validasi Task, dan Audit Log menggunakan mock DAO):
  ```bash
  cd backend
  go test -v ./...
  ```
- **Postman Collection**: Import file `postman_collection.json` di root repository untuk menguji seluruh endpoint REST API.

---

## Daftar Endpoint Utama
- `POST /api/auth/login`, `POST /api/auth/logout`, `GET /api/auth/me`
- `GET /api/dashboard`
- `GET|POST /api/users`, `GET|PUT|DELETE /api/users/:uuid`
- `GET|POST /api/positions`, `GET|PUT|DELETE /api/positions/:uuid`
- `GET|POST /api/user-positions`, `GET|PUT|DELETE /api/user-positions/:uuid`
- `GET|POST /api/tasks`, `GET|PUT|DELETE /api/tasks/:uuid`
- `GET /api/audit-logs`
