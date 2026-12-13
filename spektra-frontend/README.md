# SPEKTRA - Sistem Pengelolaan Ekstrakurikuler Terpadu

Frontend application untuk sistem pengelolaan ekstrakurikuler menggunakan Nuxt.js 4.

## 📋 Deskripsi

SPEKTRA adalah sistem manajemen ekstrakurikuler terpadu yang dirancang untuk Dinas Pendidikan. Aplikasi ini memudahkan pengelolaan data ekstrakurikuler, siswa, pembina, dan aktivitas terkait.

## 🚀 Tech Stack

- **Framework**: Nuxt.js 4.7.1
- **Vue**: 3.5.46
- **Vue Router**: 5.5.3
- **Node.js**: 22.14.0
- **Package Manager**: npm

## 📁 Struktur Project

```
spektra-frontend/
├── app/                    # Aplikasi utama Nuxt
├── assets/                 # Asset statis (CSS, images, fonts)
│   ├── css/               # File CSS global
│   └── images/            # Gambar dan ikon
├── components/            # Komponen Vue reusable
│   ├── common/           # Komponen umum (Button, Input, dll)
│   └── layout/           # Komponen layout (Header, Footer, dll)
├── composables/          # Vue composables
├── layouts/              # Layout halaman
├── middleware/           # Route middleware
├── pages/                # Halaman aplikasi (auto-routing)
├── plugins/              # Plugin Nuxt
├── public/               # File publik statis
├── services/             # API services
├── store/                # State management
├── types/                # TypeScript type definitions
├── utils/                # Utility functions
├── .env                  # Environment variables (local)
├── .env.example          # Template environment variables
├── .gitignore           # Git ignore rules
├── nuxt.config.ts       # Konfigurasi Nuxt
├── package.json         # Dependencies
└── tsconfig.json        # TypeScript config
```

## 🛠️ Setup & Installation

### Prerequisites

- Node.js >= 22.21.0 (recommended: 22.22.3 atau 24.15.0)
- npm >= 10.0.0

### Install Dependencies

```bash
npm install
```

### Environment Variables

Salin file `.env.example` ke `.env` dan sesuaikan konfigurasi:

```bash
cp .env.example .env
```

Konfigurasi yang perlu disesuaikan:
```env
NUXT_PUBLIC_API_BASE=http://localhost:3000/api
NUXT_API_SECRET=your-secret-key
```

## 🏃 Development

Jalankan development server di `http://localhost:3000`:

```bash
npm run dev
```

## 🏗️ Build & Production

### Build untuk Production

```bash
npm run build
```

### Preview Production Build

```bash
npm run preview
```

### Generate Static Site

```bash
npm run generate
```

## 📦 Module yang Akan Diimplementasikan

Struktur module akan ditentukan setelah inisialisasi project selesai.

**Module yang direncanakan:**
- Dashboard
- Manajemen Ekstrakurikuler
- Manajemen Siswa
- Manajemen Pembina
- Jadwal & Kegiatan
- Laporan & Statistik
- Pengaturan Sistem

## 🔧 Available Scripts

- `npm run dev` - Jalankan development server
- `npm run build` - Build untuk production
- `npm run generate` - Generate static site
- `npm run preview` - Preview production build
- `npm run postinstall` - Prepare Nuxt (auto-run setelah install)

## 📝 Conventions

### Naming Conventions
- **Components**: PascalCase (e.g., `UserCard.vue`)
- **Pages**: kebab-case (e.g., `user-profile.vue`)
- **Composables**: camelCase dengan prefix 'use' (e.g., `useAuth.ts`)
- **Utils**: camelCase (e.g., `formatDate.ts`)

### File Organization
- Setiap component dalam folder sendiri jika memiliki file pendukung
- Test files disimpan adjacent dengan file yang di-test
- Shared types disimpan di folder `types/`

## 🤝 Contributing

1. Buat branch baru untuk fitur/fix
2. Commit dengan pesan yang jelas
3. Push ke branch
4. Buat Pull Request

## 📄 License

Internal use only - Dinas Pendidikan

## 👥 Team

Dinas Pendidikan - Development Team

---

Dibuat dengan ❤️ untuk meningkatkan pengelolaan ekstrakurikuler
