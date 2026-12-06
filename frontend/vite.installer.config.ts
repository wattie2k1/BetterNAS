import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import { fileURLToPath, URL } from 'node:url'

// Baut die Seite des Installers (zweiter Einstieg) in das Go-Paket, das sie einbettet.
const target = process.env.BNAS_INSTALLER_API ?? 'http://127.0.0.1:8080'

export default defineConfig({
  plugins: [vue()],
  base: './',
  resolve: { alias: { '@': fileURLToPath(new URL('./src', import.meta.url)) } },
  build: {
    target: 'es2022',
    outDir: '../backend/internal/installer/web/dist',
    emptyOutDir: true,
    rollupOptions: { input: fileURLToPath(new URL('./installer.html', import.meta.url)) },
  },
  server: { proxy: { '/api': { target, ws: true, changeOrigin: false } } },
})
