# SPEKTRA Backend

**Sistem Pengelolaan Ekstrakurikuler Terpadu** - Backend API

## 📖 Tentang Aplikasi

SPEKTRA (Sistem Pengelolaan Ekstrakurikuler Terpadu) adalah aplikasi backend untuk mengelola kegiatan ekstrakurikuler di sekolah. Aplikasi ini memudahkan:

- 🎯 **Manajemen Ekstrakurikuler** - Kelola data ekstrakurikuler (olahraga, seni, akademik, dll)
- 👥 **Manajemen Pengguna** - Admin, guru pembina, dan siswa
- 📝 **Pendaftaran** - Siswa dapat mendaftar ekstrakurikuler
- 📊 **Pelaporan** - Data dan statistik kegiatan ekstrakurikuler

## 🚀 Tech Stack

- **Bahasa**: Go 1.21+
- **Framework**: Gin Web Framework
- **Database**: PostgreSQL 14+
- **ORM**: GORM
- **Authentication**: JWT (JSON Web Token)
- **Validation**: Go Playground Validator
- **Password Hashing**: Bcrypt

## 📁 Struktur Project

```
spektra-backend/
├── cmd/                              # Command-line tools
│   ├── migrate/                     # Database migration commands
│   │   └── main.go                  # Migrate up/fresh/reset/status
│   ├── seed/                        # Database seeder
│   │   └── main.go                  # Seed data sample
│   └── generator.go                 # Code generator (optional)
│
├── pkg/                             # Package utilities (reusable)
│   ├── database.go                  # Koneksi database PostgreSQL
│   ├── response.go                  # Helper response JSON standar
│   ├── jwt.go                       # JWT token generation & validation
│   ├── password.go                  # Password hashing (bcrypt)
│   ├── validator.go                 # Request validation
│   └── pagination.go                # Helper pagination
│
├── src/                             # Source code utama
│   ├── config/                      # Configuration
│   │   └── config.go               # Load environment variables
│   │
│   ├── middleware/                  # HTTP Middlewares
│   │   ├── auth.go                 # JWT authentication
│   │   ├── cors.go                 # CORS handling
│   │   ├── logger.go               # Request logging
│   │   └── recovery.go             # Panic recovery
│   │
│   ├── database/
│   │   ├── migrations/             # SQL migration files
│   │   │   └── TIMESTAMP_*.sql    # Migration files
│   │   └── seeders/                # Data seeders (optional)
│   │
│   ├── modules/                    # Business modules
│   │   ├── models/                 # Database models (entities)
│   │   │   ├── base.go            # Base model (ID, timestamps)
│   │   │   ├── user.go            # Model User
│   │   │   ├── ekstrakurikuler.go # Model Ekstrakurikuler
│   │   │   └── pendaftaran.go     # Model Pendaftaran
│   │   │
│   │   ├── repositories/           # Data access layer
│   │   │   # (akan diisi saat development)
│   │   │
│   │   ├── services/               # Business logic layer
│   │   │   # (akan diisi saat development)
│   │   │
│   │   └── controllers/            # HTTP handlers
│   │       # (akan diisi saat development)
│   │
│   ├── dtos/                       # Data Transfer Objects
│   │   ├── auth_dto.go            # DTO untuk authentication
│   │   ├── ekstrakurikuler_dto.go # DTO untuk ekstrakurikuler
│   │   └── pendaftaran_dto.go     # DTO untuk pendaftaran
│   │
│   └── routes/                     # API route definitions
│       └── routes.go               # Setup semua routes
│
├── main.go                         # Entry point aplikasi
├── Makefile                        # Build shortcuts (optional)
├── go.mod                          # Go module dependencies
├── go.sum                          # Dependency checksums
├── .env                            # Environment variables (local)
├── .env.example                    # Template environment variables
├── .gitignore                      # Git ignore rules
├── README.md                       # Dokumentasi (file ini)
└── MIGRATION_GUIDE.md             # Panduan database migration
```

### 📦 Penjelasan Layer

**1. Models** (`src/modules/models/`)
- Definisi struktur tabel database
- Contoh: User, Ekstrakurikuler, Pendaftaran

**2. Repositories** (`src/modules/repositories/`)
- Layer akses database (CRUD operations)
- Contoh: Create user, Get ekstrakurikuler, Update pendaftaran

**3. Services** (`src/modules/services/`)
- Business logic / aturan bisnis
- Contoh: Validasi pendaftaran, approval, perhitungan

**4. Controllers** (`src/modules/controllers/`)
- Handle HTTP request & response
- Memanggil services dan return JSON response

**5. DTOs** (`src/dtos/`)
- Struktur data untuk request & response
- Validasi input dari client

## 📦 Instalasi & Setup

### Prasyarat

- **Go** versi 1.21 atau lebih baru ([Download](https://go.dev/dl/))
- **PostgreSQL** versi 14+ ([Download](https://www.postgresql.org/download/))
- **Git** (optional, untuk clone repository)

### Langkah Instalasi

#### 1. Clone atau Download Project
```bash
git clone <repository-url>
cd spektra-backend
```

#### 2. Install Dependencies
```bash
go mod download
go mod tidy
```

#### 3. Setup Database PostgreSQL

**Buka Command Prompt/Terminal dan jalankan:**
```bash
# Masuk ke PostgreSQL (sesuaikan path jika berbeda)
cd "C:\Program Files\PostgreSQL\18\bin"
psql -U postgres

# Buat database
CREATE DATABASE spektra_db;

# Keluar
\q
```

#### 4. Konfigurasi Environment Variables

Copy file `.env.example` menjadi `.env`:
```bash
# Windows (PowerShell)
Copy-Item .env.example .env

# Windows (CMD)
copy .env.example .env
```

Edit file `.env` dan sesuaikan dengan konfigurasi Anda:
```env
# Application
APP_NAME=SPEKTRA
APP_ENV=development
APP_PORT=8080
APP_DEBUG=true

# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=password_postgres_anda  # ← GANTI INI
DB_NAME=spektra_db
DB_SSL_MODE=disable
DB_TIMEZONE=Asia/Jakarta

# JWT
JWT_SECRET=ganti-dengan-secret-key-anda  # ← GANTI INI
JWT_EXPIRED=24h
JWT_REFRESH_EXPIRED=168h

# CORS
CORS_ALLOWED_ORIGINS=http://localhost:3000,http://localhost:5173
```

#### 5. Jalankan Migration (Buat Tabel)
```bash
go run cmd/migrate/main.go up
```

Output yang diharapkan:
```
✓ Database connected successfully
Running migrations...
✅ Migration completed successfully!
```

#### 6. Seed Data Sample (Optional)
```bash
go run cmd/seed/main.go
```

Output:
```
✓ Created user: admin@spektra.com
✓ Created user: pembina@spektra.com
✓ Created user: siswa@spektra.com
✓ Created ekstrakurikuler: Pramuka
✓ Created ekstrakurikuler: Basket
...
✅ Database seeding completed!
```

#### 7. Jalankan Aplikasi
```bash
go run main.go
```

Output:
```
✓ Database connected successfully
Server running on http://localhost:8080
```

#### 8. Test API
Buka browser atau Postman, akses:
```
http://localhost:8080/health
```

Response:
```json
{
  "status": "ok",
  "message": "SPEKTRA Backend API is running"
}
```

✅ **Aplikasi sudah berjalan!**

## 🔧 Command yang Tersedia

### Menjalankan Aplikasi
```bash
# Jalankan aplikasi
go run main.go

# Build executable
go build -o bin/spektra-backend main.go

# Jalankan hasil build
./bin/spektra-backend  # Linux/Mac
bin\spektra-backend.exe  # Windows
```

### Database Commands
```bash
# Migration
go run cmd/migrate/main.go create <name>  # Buat file migration baru
go run cmd/migrate/main.go up             # Jalankan migrations
go run cmd/migrate/main.go down           # Rollback migration terakhir
go run cmd/migrate/main.go fresh          # Reset & re-run all migrations
go run cmd/migrate/main.go status         # Cek status migrations

# Seeding
go run cmd/seed/main.go                   # Jalankan semua seeder
```

### Development Commands
```bash
# Install dependencies
go mod download
go mod tidy

# Format code
go fmt ./...

# Run tests (jika sudah ada)
go test ./...

# Clean build
go clean
```

### Makefile (Optional)
Jika Anda punya `make` installed, bisa pakai shortcut:
```bash
make run              # Jalankan aplikasi
make build            # Build aplikasi
make install          # Install dependencies
make migrate-up       # Migration up
make migrate-fresh    # Migration fresh
make migrate-status   # Migration status
make seed             # Seed data
make help             # Lihat semua command
```

## 🗄️ Database Migration

SPEKTRA menggunakan **SQL Migration Files** (seperti Laravel/Rails) untuk mengelola database schema.

### Command Migration

```bash
# Lihat semua command yang tersedia
go run cmd/migrate/main.go

# Buat file migration baru
go run cmd/migrate/main.go create <nama_migration>

# Jalankan semua migration yang belum dijalankan
go run cmd/migrate/main.go up

# Rollback migration terakhir
go run cmd/migrate/main.go down

# Cek status migration
go run cmd/migrate/main.go status

# Drop semua tabel dan re-run migrations (HATI-HATI: data hilang!)
go run cmd/migrate/main.go fresh
```

### Workflow Migration

#### 1. Buat Migration Baru
```bash
go run cmd/migrate/main.go create create_users_table
```

Output:
```
✅ Migration file created successfully!
📄 File: src/database/migrations/20261213153000_create_users_table.sql
```

#### 2. Edit File Migration
Buka file yang dibuat, tambahkan SQL untuk **UP** (create) dan **DOWN** (rollback):

```sql
-- ============================================
-- UP Migration
-- ============================================

CREATE TABLE users_spektra (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    username VARCHAR(50) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- ============================================
-- DOWN Migration (untuk rollback)
-- ============================================

DROP TABLE IF EXISTS users_spektra;
```

#### 3. Jalankan Migration
```bash
go run cmd/migrate/main.go up
```

Output:
```
Running migration: 20261213153000_create_users_table.sql
✓ Migrated: 20261213153000_create_users_table.sql
✅ Successfully executed 1 migration(s)
```

#### 4. Cek Status Migration
```bash
go run cmd/migrate/main.go status
```

Output:
```
Migration Status:
─────────────────────────────────────────────────────────
20261213153000_create_users_table.sql              ✅ EXECUTED
20261213154500_create_ekstrakurikuler_table.sql    ❌ PENDING
─────────────────────────────────────────────────────────
Total: 2 migrations (1 executed, 1 pending)
```

---

## 🌱 Database Seeding

SPEKTRA menggunakan **Go Seeder Files** untuk mengisi data awal (default data).

### Command Seeding

```bash
# Jalankan semua seeder
go run cmd/seed/main.go
```

### Workflow Seeding

#### 1. Lihat Seeder yang Ada
Buka folder `src/database/seeders/` untuk melihat semua seeder yang tersedia.

#### 2. Buat Seeder Baru
Buat file baru di `src/database/seeders/`, contoh: `ekstrakurikuler_seeder.go`

```go
package seeders

import (
	"log"
	"gorm.io/gorm"
)

type EkstrakurikulerSeeder struct{}

func (s *EkstrakurikulerSeeder) Seed(db *gorm.DB) error {
	log.Println("📚 Seeding ekstrakurikuler...")
	
	ekskul := []map[string]interface{}{
		{
			"name":        "Pramuka",
			"description": "Kegiatan kepramukaan",
			"category":    "organisasi",
		},
		{
			"name":        "Basket",
			"description": "Olahraga basket",
			"category":    "olahraga",
		},
	}
	
	for _, e := range ekskul {
		var count int64
		db.Raw("SELECT COUNT(*) FROM ekstrakurikuler_spektra WHERE name = ?", e["name"]).Scan(&count)
		
		if count == 0 {
			err := db.Exec(`
				INSERT INTO ekstrakurikuler_spektra (name, description, category)
				VALUES ($1, $2, $3)
			`, e["name"], e["description"], e["category"]).Error
			
			if err != nil {
				return err
			}
			log.Printf("✓ Created: %s", e["name"])
		}
	}
	
	return nil
}
```

#### 3. Daftarkan Seeder
Edit `src/database/seeders/seeder.go`, tambahkan seeder baru:

```go
func GetSeeders() []Seeder {
	return []Seeder{
		&PermissionSeeder{},
		&RoleSeeder{},
		&RolePermissionSeeder{},
		&UserSeeder{},
		&UserRoleSeeder{},
		&EkstrakurikulerSeeder{}, // ← Tambah ini
	}
}
```

#### 4. Jalankan Seeder
```bash
go run cmd/seed/main.go
```

Output:
```
🌱 Starting database seeding...
✓ Database connected successfully
📋 Seeding permissions...
✓ Created permission: READ_MASTER_DATA
👤 Seeding roles...
✓ Created role: ADMINISTRATOR
...
✅ Database seeding completed!
```

---

## 📦 Data Default yang Ter-seed

Setelah menjalankan `go run cmd/seed/main.go run`, data berikut akan tersedia:

### 1. Role
- **ADMINISTRATOR** - Administrator dengan full access

### 2. Permissions
- **READ_MASTER_DATA** - Read/view master data
- **CREATE_MASTER_DATA** - Create new master data
- **UPDATE_MASTER_DATA** - Update existing master data
- **DELETE_MASTER_DATA** - Delete master data

### 3. User
- **Username:** admin1234
- **Password:** admin1234
- **Name:** SUPERADMIN
- **Role:** ADMINISTRATOR

### Login Default
```
Username: admin1234
Password: admin1234
```

### Command Seeding

```bash
# Buat file seeder baru
go run cmd/seed/main.go create <nama_seeder>

# Jalankan semua seeder
go run cmd/seed/main.go run

# Lihat status seeder
go run cmd/seed/main.go list

# Generate hash password untuk seeder users
go run cmd/hash_password.go <password>
```

### Contoh Workflow Lengkap

**Setup pertama kali:**
```bash
# 1. Jalankan migration
go run cmd/migrate/main.go up

# 2. Jalankan seeder
go run cmd/seed/main.go run

# 3. Cek status
go run cmd/migrate/main.go status
go run cmd/seed/main.go list
```

**Menambah seeder baru:**
```bash
# 1. Buat file seeder baru
# File: src/database/seeders/ekstrakurikuler_seeder.go

# 2. Daftarkan di src/database/seeders/seeder.go

# 3. Jalankan seeder
go run cmd/seed/main.go
```

**Menambah kolom baru:**
```bash
# 1. Buat migration baru
go run cmd/migrate/main.go create add_phone_to_users

# 2. Edit file migration
# UP:   ALTER TABLE users ADD COLUMN phone VARCHAR(20);
# DOWN: ALTER TABLE users DROP COLUMN phone;

# 3. Jalankan migration
go run cmd/migrate/main.go up
```

**Rollback migration terakhir:**
```bash
go run cmd/migrate/main.go down
```

**Reset database (development):**
```bash
# Drop semua tabel dan re-run semua migrations
go run cmd/migrate/main.go fresh
```

### Keuntungan Migration SQL

✅ **Version Control** - Semua perubahan database ter-track di git  
✅ **Rollback** - Bisa rollback jika ada masalah  
✅ **Team Collaboration** - Semua developer pakai schema yang sama  
✅ **Clear History** - Jelas kapan tabel dibuat/diubah  
✅ **Flexible** - Bisa pakai SQL native PostgreSQL

## 🔐 Environment Variables

File `.env` berisi konfigurasi aplikasi. Berikut penjelasannya:

### Application Settings
```env
APP_NAME=SPEKTRA                    # Nama aplikasi
APP_ENV=development                 # Environment: development/production
APP_PORT=8080                       # Port server (default: 8080)
APP_DEBUG=true                      # Debug mode (true/false)
```

### Database Settings
```env
DB_HOST=localhost                   # Database host
DB_PORT=5432                        # Database port
DB_USER=postgres                    # Database username
DB_PASSWORD=your_password           # Database password ← GANTI!
DB_NAME=spektra_db                  # Database name
DB_SSL_MODE=disable                 # SSL mode (disable/require)
DB_TIMEZONE=Asia/Jakarta            # Timezone
```

### JWT Settings
```env
JWT_SECRET=your-secret-key          # Secret key untuk JWT ← GANTI!
JWT_EXPIRED=24h                     # Token expiration (24 jam)
JWT_REFRESH_EXPIRED=168h            # Refresh token (7 hari)
```

### CORS Settings
```env
# Allowed origins (pisahkan dengan koma)
CORS_ALLOWED_ORIGINS=http://localhost:3000,http://localhost:5173
```

### Upload Settings
```env
MAX_UPLOAD_SIZE=10485760            # Max file size (10MB)
UPLOAD_PATH=./uploads               # Upload directory
ALLOWED_FILE_TYPES=jpg,jpeg,png,pdf # Allowed file types
```

⚠️ **Penting:** Jangan commit file `.env` ke git! File ini sudah masuk `.gitignore`.

## 📡 API Endpoints

### Health Check
```http
GET /health
```
Response:
```json
{
  "status": "ok",
  "message": "SPEKTRA Backend API is running"
}
```

### API v1
Base URL: `/api/v1`

#### Public Endpoints (Tidak perlu authentication)
```http
POST /api/v1/auth/register    # Register user baru
POST /api/v1/auth/login       # Login user
POST /api/v1/auth/refresh     # Refresh token
```

#### Protected Endpoints (Perlu authentication)
Header: `Authorization: Bearer <token>`

**Ekstrakurikuler:**
```http
GET    /api/v1/ekstrakurikuler       # List semua ekstrakurikuler
GET    /api/v1/ekstrakurikuler/:id   # Detail ekstrakurikuler
POST   /api/v1/ekstrakurikuler       # Buat baru (admin only)
PUT    /api/v1/ekstrakurikuler/:id   # Update (admin only)
DELETE /api/v1/ekstrakurikuler/:id   # Hapus (admin only)
```

**Pendaftaran:**
```http
GET    /api/v1/pendaftaran           # List pendaftaran
GET    /api/v1/pendaftaran/:id       # Detail pendaftaran
POST   /api/v1/pendaftaran           # Daftar ekstrakurikuler
PUT    /api/v1/pendaftaran/:id       # Update status
POST   /api/v1/pendaftaran/:id/approve  # Approve (admin/teacher)
POST   /api/v1/pendaftaran/:id/reject   # Reject (admin/teacher)
```

**User Management:**
```http
GET    /api/v1/users                 # List users (admin only)
GET    /api/v1/users/:id             # Detail user
PUT    /api/v1/users/:id             # Update user
DELETE /api/v1/users/:id             # Delete user (admin only)
GET    /api/v1/profile               # Profile user login
PUT    /api/v1/profile               # Update profile
```

> 📝 Endpoint di atas masih contoh. Implementasi akan ditambahkan saat development.

### Response Format

**Success Response:**
```json
{
  "success": true,
  "message": "Success message",
  "data": { ... }
}
```

**Error Response:**
```json
{
  "success": false,
  "message": "Error message",
  "error": { ... }
}
```

**Paginated Response:**
```json
{
  "success": true,
  "message": "Data retrieved successfully",
  "data": [ ... ],
  "meta": {
    "page": 1,
    "limit": 10,
    "total_rows": 50,
    "total_pages": 5
  }
}
```

## 🏗️ Arsitektur Aplikasi

SPEKTRA menggunakan **Clean Architecture** dengan pemisahan layer yang jelas:

### Layer Architecture

```
┌─────────────────────────────────────────┐
│          HTTP Request (Client)          │
└──────────────────┬──────────────────────┘
                   │
         ┌─────────▼──────────┐
         │   Controllers      │  ← Handle HTTP Request/Response
         │  (HTTP Handlers)   │
         └─────────┬──────────┘
                   │
         ┌─────────▼──────────┐
         │     Services       │  ← Business Logic
         │  (Use Cases)       │
         └─────────┬──────────┘
                   │
         ┌─────────▼──────────┐
         │   Repositories     │  ← Data Access Layer
         │  (Database CRUD)   │
         └─────────┬──────────┘
                   │
         ┌─────────▼──────────┐
         │      Models        │  ← Database Schema
         │   (Entities)       │
         └─────────┬──────────┘
                   │
         ┌─────────▼──────────┐
         │   PostgreSQL DB    │
         └────────────────────┘
```

### Penjelasan Layer

#### 1. **Controllers** (`src/modules/controllers/`)
- Menerima HTTP request
- Validasi input
- Memanggil services
- Return JSON response

**Contoh:**
```go
func (ctrl *UserController) Login(c *gin.Context) {
    // 1. Parse request
    var req dtos.LoginRequest
    c.BindJSON(&req)
    
    // 2. Call service
    token, err := ctrl.service.Login(req.Email, req.Password)
    
    // 3. Return response
    pkg.SuccessResponse(c, "Login successful", token)
}
```

#### 2. **Services** (`src/modules/services/`)
- Business logic / aturan bisnis
- Validasi data
- Orchestrate multiple repositories
- Return data ke controller

**Contoh:**
```go
func (s *UserService) Login(email, password string) (string, error) {
    // 1. Get user from repository
    user, err := s.repo.FindByEmail(email)
    
    // 2. Check password
    if !pkg.CheckPassword(user.Password, password) {
        return "", errors.New("invalid password")
    }
    
    // 3. Generate JWT token
    token, _ := pkg.GenerateToken(user.ID, user.Email, user.Role)
    
    return token, nil
}
```

#### 3. **Repositories** (`src/modules/repositories/`)
- Akses database (CRUD)
- Query data
- Tidak ada business logic

**Contoh:**
```go
func (r *UserRepository) FindByEmail(email string) (*models.User, error) {
    var user models.User
    err := r.db.Where("email = ?", email).First(&user).Error
    return &user, err
}
```

#### 4. **Models** (`src/modules/models/`)
- Definisi struktur tabel
- Mapping ke database

**Contoh:**
```go
type User struct {
    BaseModel
    Name     string `gorm:"type:varchar(100);not null" json:"name"`
    Email    string `gorm:"type:varchar(100);uniqueIndex" json:"email"`
    Password string `gorm:"type:varchar(255)" json:"-"`
    Role     string `gorm:"type:varchar(20)" json:"role"`
}
```

#### 5. **DTOs** (`src/dtos/`)
- Data Transfer Objects
- Request & Response structure
- Validation rules

**Contoh:**
```go
type LoginRequest struct {
    Email    string `json:"email" validate:"required,email"`
    Password string `json:"password" validate:"required,min=6"`
}
```

### Keuntungan Clean Architecture

✅ **Separation of Concerns** - Setiap layer punya tanggung jawab jelas  
✅ **Testability** - Mudah di-unit test  
✅ **Maintainability** - Mudah maintain dan extend  
✅ **Scalability** - Mudah scale dan tambah fitur baru  
✅ **Independent** - Business logic tidak tergantung framework

## 🔒 Authentication & Authorization

SPEKTRA menggunakan **JWT (JSON Web Token)** untuk authentication.

### Flow Authentication

```
1. User login dengan email & password
2. Server validasi kredensial
3. Jika valid, generate JWT token
4. Client simpan token (localStorage/cookie)
5. Setiap request, kirim token di header:
   Authorization: Bearer <token>
6. Server validasi token
7. Jika valid, proses request
```

### Role-Based Access Control (RBAC)

Aplikasi punya 3 role:

| Role      | Akses                                          |
|-----------|------------------------------------------------|
| `admin`   | Full access (kelola semua data)                |
| `teacher` | Kelola ekstrakurikuler, approve pendaftaran    |
| `student` | Lihat ekstrakurikuler, daftar, lihat status    |

### Contoh Penggunaan

**Login:**
```bash
POST /api/v1/auth/login
Content-Type: application/json

{
  "email": "admin@spektra.com",
  "password": "admin123"
}
```

**Response:**
```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "user": {
      "id": 1,
      "name": "Admin SPEKTRA",
      "email": "admin@spektra.com",
      "role": "admin"
    },
    "access_token": "eyJhbGciOiJIUzI1NiIs...",
    "refresh_token": "eyJhbGciOiJIUzI1NiIs..."
  }
}
```

**Request dengan Token:**
```bash
GET /api/v1/ekstrakurikuler
Authorization: Bearer eyJhbGciOiJIUzI1NiIs...
```

### Token Expiration

- **Access Token**: 24 jam (configurable di `.env`)
- **Refresh Token**: 7 hari (configurable di `.env`)

Gunakan refresh token untuk mendapatkan access token baru tanpa login ulang.

## 🧪 Testing (Coming Soon)

```bash
# Run all tests
go test ./...

# Run tests dengan coverage
go test -cover ./...

# Run tests untuk package tertentu
go test ./src/modules/services/...
```

## 🚀 Deployment (Coming Soon)

Dokumentasi deployment akan ditambahkan untuk:
- Docker & Docker Compose
- VPS/Server deployment
- CI/CD setup

## 📚 Dokumentasi Tambahan

- [MIGRATION_GUIDE.md](MIGRATION_GUIDE.md) - Panduan lengkap database migration
- API Documentation (Swagger) - Coming soon

## 🐛 Troubleshooting

### Error: "dial tcp: lookup localhost: no such host"
❌ **Masalah:** PostgreSQL tidak running  
✅ **Solusi:** Start PostgreSQL service

### Error: "pq: password authentication failed"
❌ **Masalah:** Password database salah  
✅ **Solusi:** Cek file `.env`, pastikan `DB_PASSWORD` benar

### Error: "bind: address already in use"
❌ **Masalah:** Port 8080 sudah dipakai aplikasi lain  
✅ **Solusi:** 
- Ganti port di `.env`: `APP_PORT=8081`
- Atau stop aplikasi yang pakai port 8080

### Error: "relation does not exist"
❌ **Masalah:** Tabel belum dibuat  
✅ **Solusi:** Jalankan migration
```bash
go run cmd/migrate/main.go up
```

### Error: "cannot find package"
❌ **Masalah:** Dependencies belum terinstall  
✅ **Solusi:**
```bash
go mod download
go mod tidy
```

## 🤝 Contributing

Untuk berkontribusi:

1. Fork repository
2. Create feature branch (`git checkout -b feature/amazing-feature`)
3. Commit changes (`git commit -m 'Add amazing feature'`)
4. Push to branch (`git push origin feature/amazing-feature`)
5. Create Pull Request

**Code Style:**
- Format code: `go fmt ./...`
- Follow Go conventions
- Write clear comments

## 📞 Kontak & Support

Untuk pertanyaan atau bantuan:
- Email: admin@spektra.com
- Tim Development Dinas Pendidikan

## 📝 License

Proprietary - Dinas Pendidikan © 2024

---

**Dibuat dengan ❤️ oleh Tim Dinas Pendidikan**
