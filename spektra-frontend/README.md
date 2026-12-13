# SPEKTRA - Sistem Pengelolaan Ekstrakurikuler Terpadu

Frontend application untuk sistem pengelolaan ekstrakurikuler menggunakan Nuxt.js 4.

## 📋 Deskripsi

SPEKTRA adalah sistem manajemen ekstrakurikuler terpadu yang dirancang untuk Dinas Pendidikan. Aplikasi ini memudahkan pengelolaan data ekstrakurikuler, siswa, pembina, dan aktivitas terkait.

## 🚀 Tech Stack

- **Framework**: Nuxt.js 4.7.1
- **Vue**: 3.5.46
- **Vue Router**: 5.5.3
- **Styling**: Tailwind CSS 3.x
- **Node.js**: 22.14.0
- **Package Manager**: npm
- **TypeScript**: Built-in support

## 📁 Struktur Project

```
spektra-frontend/
├── app/                           # Main application folder
│   ├── assets/                    # Static files (CSS, images, fonts)
│   │   ├── css/                   # Global stylesheets
│   │   │   └── main.css          # Main stylesheet
│   │   └── images/                # Static images
│   ├── components/                # Reusable Vue components
│   │   └── common/                # Common UI components (Button, Input, Alert)
│   ├── composables/               # Vue composables (reusable logic)
│   │   └── useApi.ts             # API client composable
│   ├── layouts/                   # Layout templates untuk pages
│   │   └── default.vue           # Default layout
│   ├── middleware/                # Route middleware & guards
│   │   ├── auth.ts               # Authentication middleware
│   │   └── guest.ts              # Guest-only middleware
│   ├── pages/                     # File-based routing (auto-generated routes)
│   │   ├── backoffice/           # Auth-protected routes
│   │   │   └── dashboard.vue    # Dashboard page
│   │   ├── index.vue             # Home page
│   │   └── login.vue             # Login page
│   ├── plugins/                   # Nuxt plugins (initialization scripts)
│   ├── services/                  # API integration & HTTP calls
│   ├── stores/                    # Pinia state management stores
│   ├── types/                     # TypeScript interfaces & types
│   │   └── index.ts              # Global type definitions
│   ├── utils/                     # Utility functions & helpers
│   │   └── index.ts              # Helper functions
│   └── app.vue                    # Root component
│
├── public/                        # Static public assets (robots.txt, favicon, etc)
├── .nuxt/                         # Build output (auto-generated)
├── node_modules/                  # Dependencies (auto-generated)
├── nuxt.config.ts                 # Nuxt configuration
├── package.json                   # Project dependencies & scripts
├── tsconfig.json                  # TypeScript configuration
├── .env.example                   # Environment variables template
├── .env                           # Local environment variables (git-ignored)
├── .gitignore                     # Git ignore rules
├── DEVELOPMENT.md                 # Development documentation
└── README.md                      # Project documentation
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

Akses aplikasi:
- **Home**: http://localhost:3000
- **Login**: http://localhost:3000/login
- **Dashboard**: http://localhost:3000/backoffice/dashboard (requires login)

Demo login sementara menggunakan dummy token (belum terintegrasi dengan backend).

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

**Module yang direncanakan:**
- ✅ Authentication (Login/Logout) - Basic
- ✅ Dashboard - Basic layout
- ⏳ Manajemen Ekstrakurikuler
- ⏳ Manajemen Siswa
- ⏳ Manajemen Pembina
- ⏳ Jadwal & Kegiatan
- ⏳ Laporan & Statistik
- ⏳ Pengaturan Sistem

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
- **Services**: camelCase dengan suffix '.service' (e.g., `auth.service.ts`)
- **Stores**: camelCase dengan suffix '.store' (e.g., `auth.store.ts`)

### File Organization
- Semua source code ada di dalam folder `app/`
- Components diorganisir berdasarkan fungsi (common, layout, feature-specific)
- Pages mengikuti struktur routing (backoffice untuk protected routes)
- Shared types dan utils tersedia secara global via auto-import

### Route Structure
```
/                           → Public home page
/login                      → Login page (guest only)
/backoffice/dashboard       → Dashboard (auth required)
/backoffice/ekstrakurikuler → Ekstrakurikuler management (auth required)
/backoffice/siswa           → Siswa management (auth required)
/backoffice/pembina         → Pembina management (auth required)
```

## 🔐 Authentication

Project menggunakan middleware-based authentication:
- `auth.ts` - Proteksi route yang membutuhkan login
- `guest.ts` - Route yang hanya bisa diakses sebelum login

Token disimpan di cookie dengan nama `auth_token`.

## 🎨 Styling

- CSS Variables untuk theming consistency
- Utility classes untuk spacing dan layout
- Component-scoped styles
- Responsive design (mobile-first approach)

## 🤝 Contributing

1. Buat branch baru untuk fitur/fix
2. Commit dengan pesan yang jelas
3. Push ke branch
4. Buat Pull Request

Lihat [DEVELOPMENT.md](./DEVELOPMENT.md) untuk panduan development lebih detail.

## 📄 License

Internal use only - Dinas Pendidikan

## 👥 Team

Dinas Pendidikan - Development Team

---

Dibuat dengan ❤️ untuk meningkatkan pengelolaan ekstrakurikuler
