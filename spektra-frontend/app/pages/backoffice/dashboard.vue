<template>
  <div class="space-y-6">
    <!-- Header -->
    <div class="flex justify-between items-center">
      <h1 class="text-3xl font-bold text-gray-800">Dashboard</h1>
      <button @click="handleLogout" class="btn btn-secondary">
        <span class="flex items-center gap-2">
          <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" viewBox="0 0 20 20" fill="currentColor">
            <path fill-rule="evenodd" d="M3 3a1 1 0 00-1 1v12a1 1 0 102 0V4a1 1 0 00-1-1zm10.293 9.293a1 1 0 001.414 1.414l3-3a1 1 0 000-1.414l-3-3a1 1 0 10-1.414 1.414L14.586 9H7a1 1 0 100 2h7.586l-1.293 1.293z" clip-rule="evenodd" />
          </svg>
          Logout
        </span>
      </button>
    </div>

    <!-- Statistics Cards -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
      <div class="card hover:shadow-xl transition-all duration-300 cursor-pointer group">
        <div class="flex items-center gap-4">
          <div class="text-5xl group-hover:scale-110 transition-transform">📚</div>
          <div>
            <h3 class="text-sm font-medium text-gray-600">Ekstrakurikuler</h3>
            <p class="text-3xl font-bold text-primary-600">0</p>
          </div>
        </div>
      </div>

      <div class="card hover:shadow-xl transition-all duration-300 cursor-pointer group">
        <div class="flex items-center gap-4">
          <div class="text-5xl group-hover:scale-110 transition-transform">👥</div>
          <div>
            <h3 class="text-sm font-medium text-gray-600">Siswa</h3>
            <p class="text-3xl font-bold text-primary-600">0</p>
          </div>
        </div>
      </div>

      <div class="card hover:shadow-xl transition-all duration-300 cursor-pointer group">
        <div class="flex items-center gap-4">
          <div class="text-5xl group-hover:scale-110 transition-transform">👨‍🏫</div>
          <div>
            <h3 class="text-sm font-medium text-gray-600">Pembina</h3>
            <p class="text-3xl font-bold text-primary-600">0</p>
          </div>
        </div>
      </div>

      <div class="card hover:shadow-xl transition-all duration-300 cursor-pointer group">
        <div class="flex items-center gap-4">
          <div class="text-5xl group-hover:scale-110 transition-transform">📅</div>
          <div>
            <h3 class="text-sm font-medium text-gray-600">Kegiatan</h3>
            <p class="text-3xl font-bold text-primary-600">0</p>
          </div>
        </div>
      </div>
    </div>

    <!-- Welcome Card -->
    <div class="card">
      <h2 class="text-2xl font-bold text-gray-800 mb-4">Selamat Datang di SPEKTRA</h2>
      <p class="text-gray-600 mb-2">
        Ini adalah halaman dashboard yang dilindungi dengan middleware auth.
      </p>
      <p class="text-gray-600">
        Module-module berikutnya akan ditambahkan di sini.
      </p>
    </div>

    <!-- Quick Actions -->
    <div class="card">
      <h3 class="text-xl font-bold text-gray-800 mb-6">Quick Actions</h3>
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
        <NuxtLink 
          to="/backoffice/ekstrakurikuler" 
          class="flex items-center gap-3 p-4 bg-gradient-to-r from-blue-50 to-blue-100 rounded-lg hover:from-blue-100 hover:to-blue-200 transition-all duration-300 group"
        >
          <span class="text-3xl group-hover:scale-110 transition-transform">📚</span>
          <span class="font-medium text-gray-700 group-hover:text-blue-700">Kelola Ekstrakurikuler</span>
        </NuxtLink>

        <NuxtLink 
          to="/backoffice/siswa" 
          class="flex items-center gap-3 p-4 bg-gradient-to-r from-green-50 to-green-100 rounded-lg hover:from-green-100 hover:to-green-200 transition-all duration-300 group"
        >
          <span class="text-3xl group-hover:scale-110 transition-transform">👥</span>
          <span class="font-medium text-gray-700 group-hover:text-green-700">Kelola Siswa</span>
        </NuxtLink>

        <NuxtLink 
          to="/backoffice/pembina" 
          class="flex items-center gap-3 p-4 bg-gradient-to-r from-purple-50 to-purple-100 rounded-lg hover:from-purple-100 hover:to-purple-200 transition-all duration-300 group"
        >
          <span class="text-3xl group-hover:scale-110 transition-transform">👨‍🏫</span>
          <span class="font-medium text-gray-700 group-hover:text-purple-700">Kelola Pembina</span>
        </NuxtLink>

        <NuxtLink 
          to="/backoffice/jadwal" 
          class="flex items-center gap-3 p-4 bg-gradient-to-r from-orange-50 to-orange-100 rounded-lg hover:from-orange-100 hover:to-orange-200 transition-all duration-300 group"
        >
          <span class="text-3xl group-hover:scale-110 transition-transform">📅</span>
          <span class="font-medium text-gray-700 group-hover:text-orange-700">Kelola Jadwal</span>
        </NuxtLink>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
// Proteksi dengan auth middleware
definePageMeta({
  middleware: 'auth'
})

useHead({
  title: 'Dashboard'
})

const router = useRouter()

const handleLogout = () => {
  // Clear auth token
  const authToken = useCookie('auth_token')
  authToken.value = null
  
  // Redirect ke login
  router.push('/login')
}
</script>
