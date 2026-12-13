// https://nuxt.com/docs/api/configuration/nuxt-config
export default defineNuxtConfig({
  compatibilityDate: '2025-07-15',
  
  devtools: { enabled: true },

  // Directory structure configuration
  dir: {
    layouts: 'app/layouts',
    pages: 'app/pages',
    plugins: 'app/plugins',
    middleware: 'app/middleware'
  },
  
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

  // Components auto-import
  components: [
    {
      path: '~/app/components',
      pathPrefix: false
    }
  ],

  // Composables, utils, stores auto-import
  imports: {
    dirs: ['app/composables', 'app/utils', 'app/stores']
  },

  // Runtime config
  runtimeConfig: {
    // Private keys (server-side only)
    apiSecret: '',
    
    // Public keys (exposed to client)
    public: {
      apiBase: process.env.NUXT_PUBLIC_API_BASE || 'http://localhost:3000/api'
    }
  },

  // TypeScript configuration
  typescript: {
    typeCheck: false,
    strict: true
  },

  // Modules
  modules: ['@nuxtjs/tailwindcss'],

  // Tailwind CSS configuration
  tailwindcss: {
    cssPath: '~/app/assets/css/tailwind.css',
    configPath: 'tailwind.config.js'
  }
})
