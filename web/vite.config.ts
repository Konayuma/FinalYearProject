import { defineConfig } from 'vite'

export default defineConfig({
  server: {
    host: '127.0.0.1',
    port: 5187,
    strictPort: true,
    proxy: { '/healthz': 'http://127.0.0.1:8080', '/api': 'http://127.0.0.1:8080' },
  },
})
