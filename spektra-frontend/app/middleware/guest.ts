/**
 * SPEKTRA - Guest Middleware
 * Middleware untuk route yang hanya bisa diakses ketika belum login
 * Contoh: login page, register page
 */

export default defineNuxtRouteMiddleware((to, from) => {
  const authToken = useCookie('auth_token')
  
  // Jika sudah login, redirect ke dashboard
  if (authToken.value) {
    return navigateTo('/backoffice/dashboard')
  }
})
