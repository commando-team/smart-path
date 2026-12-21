import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

// В dev-режиме /api/* проксируется на Go-сервис (по умолчанию localhost:8080),
// в проде то же самое делает nginx — поэтому CORS на бэкенде не нужен.
const apiTarget = process.env.API_TARGET ?? 'http://localhost:8080'

export default defineConfig({
  plugins: [react()],
  server: {
    proxy: {
      '/api': {
        target: apiTarget,
        changeOrigin: true,
        rewrite: (path) => path.replace(/^\/api/, ''),
      },
    },
  },
})
