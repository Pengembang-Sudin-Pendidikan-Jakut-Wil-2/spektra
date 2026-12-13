<template>
  <div class="min-h-screen flex flex-col">
    <header class="bg-primary-600 text-white shadow-lg">
      <div class="container mx-auto px-4">
        <div class="flex justify-between items-center py-4">
          <div>
            <h1 class="text-2xl font-bold">SPEKTRA</h1>
            <span class="text-sm text-primary-100">Sistem Pengelolaan Ekstrakurikuler Terpadu</span>
          </div>
          <nav>
            <!-- Navigation akan ditambahkan nanti -->
          </nav>
        </div>
      </div>
    </header>

    <main class="flex-1 bg-gray-50 py-8">
      <div class="container mx-auto px-4">
        <slot />
      </div>
    </main>

    <footer class="bg-gray-800 text-white py-6">
      <div class="container mx-auto px-4 text-center">
        <p class="text-sm">&copy; {{ currentYear }} SPEKTRA - Dinas Pendidikan</p>
      </div>
    </footer>
  </div>
</template>

<script setup lang="ts">
const currentYear = new Date().getFullYear()
</script>
