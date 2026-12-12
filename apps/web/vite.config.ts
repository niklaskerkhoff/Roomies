import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'
import { VitePWA } from 'vite-plugin-pwa'
import { sprites } from './vite-sprites'

export default defineConfig({
  plugins: [
    react(),
    sprites({ builtin: '../../assets', external: '/assets-external' }),
    VitePWA({
      strategies: 'injectManifest',
      srcDir: 'src',
      filename: 'sw.ts',
      registerType: 'autoUpdate',
      injectManifest: { globPatterns: ['**/*.{js,css,html,woff2,png}'], globIgnores: ['pixel/**'] },
      manifest: {
        name: 'Roomies',
        short_name: 'Roomies',
        description: 'Eure WG in Pixeln',
        lang: 'de',
        start_url: '/',
        display: 'standalone',
        orientation: 'portrait',
        background_color: '#3c3a5c',
        theme_color: '#3c3a5c',
        icons: [
          { src: '/icons/icon-192.png', sizes: '192x192', type: 'image/png' },
          { src: '/icons/icon-512.png', sizes: '512x512', type: 'image/png' },
          { src: '/icons/icon-maskable-512.png', sizes: '512x512', type: 'image/png', purpose: 'maskable' },
        ],
      },
    }),
  ],
  server: {
    port: 5173,
    strictPort: true,
    // The container sees edits through a bind mount.
    watch: { usePolling: process.env.VITE_POLL === 'true' },
    proxy: {
      '/api': { target: process.env.API_PROXY_TARGET ?? 'http://localhost:8080', ws: true },
    },
  },
})
