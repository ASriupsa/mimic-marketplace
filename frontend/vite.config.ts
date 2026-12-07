import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

// https://vite.dev/config/
export default defineConfig({
  plugins: [react()],
  server: {
    // In development, forward /api/* to the Go backend. The browser only ever
    // talks to the Vite server, so no CORS setup is needed locally.
    proxy: {
      '/api': 'http://localhost:8080',
    },
  },
})
