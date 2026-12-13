// https://nuxt.com/docs/api/configuration/nuxt-config
export default defineNuxtConfig({
  compatibilityDate: '2025-07-15',
  
  devtools: { enabled: true },
  
  // App configuration
  app: {
    head: {
      title: 'SPEKTRA - Sistem Pengelolaan Ekstrakurikuler Terpadu',
      meta: [
        { charset: 'utf-8' },
        { name: 'viewport', content: 'width=device-width, initial-scale=1' },
        { name: 'description', content: 'Sistem Pengelolaan Ekstrakurikuler Terpadu untuk Dinas Pendidikan' }
      ],
      link: [
        { rel: 'icon', type: 'image/x-icon', href: '/favicon.ico' }
      ]
    }
  },

  // CSS configuration
  css: [
    '~/assets/css/main.css'
  ],

  // Auto-import components
  components: [
    {
      path: '~/components',
      pathPrefix: false
    }
  ],

  // Runtime config
  runtimeConfig: {
    // Private keys (server-side only)
    apiSecret: '',
    
    // Public keys (exposed to client)
    public: {
      apiBase: process.env.NUXT_PUBLIC_API_BASE || 'http://localhost:3000/api'
    }
  },

  // Build configuration
  build: {},

  // Modules
  modules: []
})
