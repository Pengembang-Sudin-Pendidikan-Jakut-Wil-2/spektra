<template>
  <div class="home-page">
    <div class="hero">
      <h1 class="hero-title">Selamat Datang di SPEKTRA</h1>
      <p class="hero-subtitle">
        Sistem Pengelolaan Ekstrakurikuler Terpadu
      </p>
      <p class="hero-description">
        Platform modern untuk mengelola kegiatan ekstrakurikuler dengan mudah dan efisien
      </p>
    </div>

    <div class="features">
      <div class="card feature-card">
        <div class="feature-icon">📚</div>
        <h3>Manajemen Data</h3>
        <p>Kelola data ekstrakurikuler, siswa, dan pembina secara terpusat</p>
      </div>

      <div class="card feature-card">
        <div class="feature-icon">📅</div>
        <h3>Jadwal Kegiatan</h3>
        <p>Atur dan pantau jadwal kegiatan ekstrakurikuler dengan mudah</p>
      </div>

      <div class="card feature-card">
        <div class="feature-icon">📊</div>
        <h3>Laporan & Statistik</h3>
        <p>Dapatkan insight dari data dengan laporan yang komprehensif</p>
      </div>

      <div class="card feature-card">
        <div class="feature-icon">👥</div>
        <h3>Kolaborasi</h3>
        <p>Koordinasi antara pembina, siswa, dan pihak sekolah</p>
      </div>
    </div>

    <div class="card info-card">
      <h2>🚀 Project Status</h2>
      <p><strong>Status:</strong> Inisialisasi Selesai</p>
      <p><strong>Framework:</strong> Nuxt.js {{ nuxtVersion }}</p>
      <p><strong>Vue:</strong> {{ vueVersion }}</p>
      <p class="mt-3">
        Project siap untuk pengembangan module-module berikutnya.
      </p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { version as nuxtVersion } from 'nuxt/package.json'
import { version as vueVersion } from 'vue/package.json'

useHead({
  title: 'Beranda'
})
</script>

<style scoped>
.home-page {
  max-width: 1200px;
  margin: 0 auto;
}

.hero {
  text-align: center;
  padding: 3rem 1rem;
}

.hero-title {
  font-size: 2.5rem;
  font-weight: bold;
  color: var(--primary-color);
  margin-bottom: 1rem;
}

.hero-subtitle {
  font-size: 1.25rem;
  color: var(--dark-color);
  margin-bottom: 0.5rem;
}

.hero-description {
  font-size: 1rem;
  color: var(--text-color);
  max-width: 600px;
  margin: 0 auto;
}

.features {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 1.5rem;
  margin: 2rem 0;
}

.feature-card {
  text-align: center;
  padding: 2rem;
  transition: var(--transition);
}

.feature-card:hover {
  transform: translateY(-5px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
}

.feature-icon {
  font-size: 3rem;
  margin-bottom: 1rem;
}

.feature-card h3 {
  color: var(--primary-color);
  margin-bottom: 0.75rem;
  font-size: 1.25rem;
}

.feature-card p {
  color: var(--text-color);
  line-height: 1.6;
}

.info-card {
  margin-top: 3rem;
  padding: 2rem;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  border: none;
}

.info-card h2 {
  margin-top: 0;
  margin-bottom: 1.5rem;
}

.info-card p {
  margin: 0.5rem 0;
  font-size: 1rem;
}

.info-card strong {
  font-weight: 600;
}

@media (max-width: 768px) {
  .hero-title {
    font-size: 2rem;
  }

  .hero-subtitle {
    font-size: 1.1rem;
  }

  .features {
    grid-template-columns: 1fr;
  }
}
</style>
