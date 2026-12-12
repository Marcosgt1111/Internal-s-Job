import react from '@vitejs/plugin-react'
import { defineConfig } from 'vitest/config'

export default defineConfig({
  plugins: [react()],
  server: {
    // Em Docker no Windows, os eventos de arquivo não chegam ao contêiner.
    watch: { usePolling: Boolean(process.env.VITE_USE_POLLING) },
    proxy: {
      '/api': {
        target: process.env.VITE_PROXY_TARGET ?? 'http://localhost:8000',
        // Mantém o Host do navegador, que a API compara com o Origin para recusar outros sites.
        changeOrigin: false,
      },
    },
  },
  test: {
    include: ['src/**/*.test.ts'],
    coverage: {
      provider: 'v8',
      include: ['src/**/*.{ts,tsx}'],
      reporter: ['text-summary', 'lcov'],
    },
  },
})
