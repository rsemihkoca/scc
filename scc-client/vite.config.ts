import vue from '@vitejs/plugin-vue'
import ui from '@nuxt/ui/vite'
import { fileURLToPath } from 'node:url'
import { defineConfig } from 'vite'

export default defineConfig({
  resolve: { alias: { '@': fileURLToPath(new URL('./src', import.meta.url)) } }, // imports from the src root, never ../
  plugins: [
    vue(),
    ui({
      ui: { colors: { primary: 'insider', neutral: 'plum' } }, // Insider One's palette (src/assets/theme.css)
    }),
  ],
  // docker-compose.yml: /api goes to the brief service.
  server: {
    host: '0.0.0.0',
    port: 5173,
    strictPort: true,
    proxy: Object.fromEntries(
      ['/api', '/healthz', '/readyz', '/openapi.json', '/docs', '/metrics'].map((p) => [p, process.env.API_TARGET ?? 'http://127.0.0.1:8080']),
    ),
    watch: process.env.CHOKIDAR_USEPOLLING ? { usePolling: true, interval: 300 } : undefined,
  },
})
