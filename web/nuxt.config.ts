// https://nuxt.com/docs/api/configuration/nuxt-config
export default defineNuxtConfig({
  modules: [
    '@nuxt/eslint',
    '@nuxt/ui',
    '@vueuse/nuxt'
  ],

  compatibilityDate: '2026-10-06',

  devtools: {
    enabled: true
  },

  ui: {
    icons: ['heroicons']
  },

  css: ['~/assets/css/main.css'],

  routeRules: {
    '/api/**': {
      cors: true
    }
  },

  nitro: {
    devProxy: {
      '/app': {
        target: 'http://localhost:8080/api',
        changeOrigin: true,
      }
    }
  }
})
