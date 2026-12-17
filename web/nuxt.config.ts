// https://nuxt.com/docs/api/configuration/nuxt-config
export default defineNuxtConfig({
  modules: [
    '@nuxt/eslint',
    '@nuxt/ui',
    '@vueuse/nuxt',
    'nuxt-echarts'
  ],

  ssr: false,

  echarts: {
    renderer: 'canvas',
    charts: ['BarChart', 'PieChart', 'LineChart'],
    components: ['GridComponent', 'TooltipComponent', 'LegendComponent']
  },

  compatibilityDate: '2026-10-06',

  devtools: {
    enabled: true
  },

  css: ['~/assets/css/main.css'],

  icon: {
    clientBundle: {
      scan: true
    }
  },

  nitro: {
    devProxy: {
      '/api': {
        target: 'http://localhost:8080/api',
        changeOrigin: true,
      }
    }
  }
})
