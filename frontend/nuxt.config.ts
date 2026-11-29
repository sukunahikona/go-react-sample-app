export default defineNuxtConfig({
  compatibilityDate: '2024-11-01',
  devtools: { enabled: true },
  // Proxy API calls to the Go backend so the browser never needs CORS.
  routeRules: {
    '/api/**': { proxy: 'http://localhost:8080/api/**' },
  },
})
