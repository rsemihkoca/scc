import vue from '@vitejs/plugin-vue'
import ui from '@nuxt/ui/vite'
import { fileURLToPath } from 'node:url'
import { defineConfig } from 'vite'

export default defineConfig({
  resolve: { alias: { '@': fileURLToPath(new URL('./src', import.meta.url)) } }, // imports from the src root, never ../
  plugins: [
    vue(),
    ui({
      // One palette (D38): violet for everything that went well or is in progress, amber only for
      // what needs a look, rose only for what failed; zinc for the rest. No green, blue or teal.
      ui: {
        colors: { primary: 'violet', secondary: 'violet', success: 'violet', info: 'violet', warning: 'amber', error: 'rose', neutral: 'zinc' },
        // A button that cannot be used looks like a ghost: no fill, no ring, greyed text (enabled ones
        // keep their look).
        button: { slots: { base: 'disabled:!bg-transparent disabled:!text-dimmed disabled:!ring-0 aria-disabled:!bg-transparent aria-disabled:!text-dimmed aria-disabled:!ring-0 disabled:opacity-100' } },
      },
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
