<template>
  <div class="min-h-screen flex items-center justify-center bg-gradient-to-br from-primary-600 via-purple-600 to-pink-500 p-4">
    <div class="w-full max-w-md">
      <div class="bg-white rounded-2xl shadow-2xl p-8">
        <!-- Header -->
        <div class="text-center mb-8">
          <h1 class="text-3xl font-bold text-primary-600 mb-2">SPEKTRA</h1>
          <p class="text-gray-600 text-sm">Sistem Pengelolaan Ekstrakurikuler Terpadu</p>
        </div>

        <!-- Form -->
        <form @submit.prevent="handleLogin" class="space-y-6">
          <div>
            <label for="username" class="block text-sm font-medium text-gray-700 mb-2">
              Username
            </label>
            <input
              id="username"
              v-model="form.username"
              type="text"
              class="input"
              placeholder="Masukkan username"
              required
            />
          </div>

          <div>
            <label for="password" class="block text-sm font-medium text-gray-700 mb-2">
              Password
            </label>
            <input
              id="password"
              v-model="form.password"
              type="password"
              class="input"
              placeholder="Masukkan password"
              required
            />
          </div>

          <button 
            type="submit" 
            class="btn btn-primary w-full py-3 text-lg"
            :disabled="loading"
          >
            <span v-if="loading" class="flex items-center justify-center">
              <svg class="animate-spin -ml-1 mr-3 h-5 w-5 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
              </svg>
              Loading...
            </span>
            <span v-else>Login</span>
          </button>
        </form>

        <!-- Footer -->
        <div class="mt-6 text-center">
          <p class="text-sm text-gray-500">
            Demo login (belum terintegrasi dengan backend)
          </p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
// Gunakan middleware guest agar yang sudah login tidak bisa akses halaman ini
definePageMeta({
  layout: false,
  middleware: 'guest'
})

useHead({
  title: 'Login'
})

const router = useRouter()
const loading = ref(false)

const form = reactive({
  username: '',
  password: ''
})

const handleLogin = async () => {
  loading.value = true
  
  try {
    // TODO: Implement actual login API call
    // const { data, error } = await useApi().post('/auth/login', form)
    
    // Simulasi login (sementara)
    await new Promise(resolve => setTimeout(resolve, 1000))
    
    // Set token (sementara menggunakan dummy token)
    const authToken = useCookie('auth_token')
    authToken.value = 'dummy-token-' + Date.now()
    
    // Redirect ke dashboard
    router.push('/backoffice/dashboard')
  } catch (error) {
    console.error('Login error:', error)
    alert('Login gagal! Username atau password salah.')
  } finally {
    loading.value = false
  }
}
</script>
