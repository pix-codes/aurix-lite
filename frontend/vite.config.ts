import { defineConfig } from 'vitest/config'
import vue from '@vitejs/plugin-vue'

const devTarget = {
  changeOrigin: true,
  secure: false,
}

export default defineConfig({
  plugins: [vue()],
  server: {
    port: 5273,
    strictPort: true,
    proxy: {
      '/api': { ...devTarget, target: 'https://localhost:8443' },
      '/healthz': { ...devTarget, target: 'https://localhost:8443' },
      '/audit': {
        ...devTarget,
        target: 'https://localhost:8444',
        rewrite: (path) => path.replace(/^\/audit/, ''),
      },
    },
  },
  test: {
    environment: 'jsdom',
    include: ['src/tests/**/*.test.ts'],
  },
})
