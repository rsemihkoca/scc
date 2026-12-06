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
        // Buttons are ghost everywhere (enabled or disabled); a button asks for another look only on purpose.
        button: { defaultVariants: { variant: 'ghost' } },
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
