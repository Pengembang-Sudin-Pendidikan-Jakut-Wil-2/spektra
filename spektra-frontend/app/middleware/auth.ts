/**
 * SPEKTRA - Auth Middleware
 * Middleware untuk proteksi route yang membutuhkan autentikasi
 */

export default defineNuxtRouteMiddleware((to, from) => {
  // TODO: Implement actual auth check
  // Sementara ini hanya contoh
  
  const authToken = useCookie('auth_token')
  
  // Jika tidak ada token, redirect ke login
  if (!authToken.value) {
    return navigateTo('/login')
  }
  
  // Bisa tambahkan pengecekan expired token, role, dll
})
