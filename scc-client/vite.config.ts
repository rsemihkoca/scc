import vue from '@vitejs/plugin-vue'
import ui from '@nuxt/ui/vite'
import { defineConfig } from 'vite'

export default defineConfig({
  plugins: [
    vue(),
    ui({
      ui: { colors: { primary: 'violet', neutral: 'zinc' } },
    }),
  ],
  // Dev only (scripts/dev.sh): served at scc-dev.rsemihkoca.com through the tunnel, /api goes to the local gateway.
  server: {
    host: '0.0.0.0',
    port: 5173,
    strictPort: true,
    allowedHosts: ['scc-dev.rsemihkoca.com'],
    proxy: { '/api': 'http://127.0.0.1:8080' },
  },
})
