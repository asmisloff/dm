import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

export default defineConfig({
  plugins: [react()],
  server: {
    // During development the API is served by `go run ./cmd/dm`.
    proxy: {
      '/api': 'http://localhost:8080',
    },
  },
})
