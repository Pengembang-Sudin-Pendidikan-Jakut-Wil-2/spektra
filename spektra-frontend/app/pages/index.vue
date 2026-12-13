<template>
  <div class="max-w-7xl mx-auto">
    <!-- Hero Section -->
    <div class="text-center py-12">
      <h1 class="text-5xl font-bold text-primary-600 mb-4">
        Selamat Datang di SPEKTRA
      </h1>
      <p class="text-xl text-gray-700 mb-2">
        Sistem Pengelolaan Ekstrakurikuler Terpadu
      </p>
      <p class="text-gray-600 max-w-2xl mx-auto">
        Platform modern untuk mengelola kegiatan ekstrakurikuler dengan mudah dan efisien
      </p>
    </div>

    <!-- Features -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 my-12">
      <div class="card hover:shadow-xl transition-shadow duration-300">
        <div class="text-5xl mb-4">📚</div>
        <h3 class="text-xl font-semibold text-gray-800 mb-2">Manajemen Data</h3>
        <p class="text-gray-600">Kelola data ekstrakurikuler, siswa, dan pembina secara terpusat</p>
      </div>

      <div class="card hover:shadow-xl transition-shadow duration-300">
        <div class="text-5xl mb-4">📅</div>
        <h3 class="text-xl font-semibold text-gray-800 mb-2">Jadwal Kegiatan</h3>
        <p class="text-gray-600">Atur dan pantau jadwal kegiatan ekstrakurikuler dengan mudah</p>
      </div>

      <div class="card hover:shadow-xl transition-shadow duration-300">
        <div class="text-5xl mb-4">📊</div>
        <h3 class="text-xl font-semibold text-gray-800 mb-2">Laporan & Statistik</h3>
        <p class="text-gray-600">Dapatkan insight dari data dengan laporan yang komprehensif</p>
      </div>

      <div class="card hover:shadow-xl transition-shadow duration-300">
        <div class="text-5xl mb-4">👥</div>
        <h3 class="text-xl font-semibold text-gray-800 mb-2">Kolaborasi</h3>
        <p class="text-gray-600">Koordinasi antara pembina, siswa, dan pihak sekolah</p>
      </div>
    </div>

    <!-- Project Status -->
    <div class="card bg-gradient-to-r from-primary-600 to-purple-600 text-white mt-12">
      <h2 class="text-3xl font-bold mb-6">🚀 Project Status</h2>
      <div class="space-y-2">
        <p><strong>Status:</strong> Inisialisasi Selesai - Tailwind CSS Configured</p>
        <p><strong>Framework:</strong> Nuxt.js {{ nuxtVersion }}</p>
        <p><strong>Vue:</strong> {{ vueVersion }}</p>
        <p><strong>Styling:</strong> Tailwind CSS</p>
      </div>
      <p class="mt-6 text-primary-100">
        Project siap untuk pengembangan module-module berikutnya dengan Tailwind CSS.
      </p>
      <div class="mt-6">
        <NuxtLink to="/login" class="inline-block bg-white text-primary-600 px-6 py-3 rounded-lg font-semibold hover:bg-gray-100 transition-colors">
          Login ke Dashboard →
        </NuxtLink>
      </div>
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
