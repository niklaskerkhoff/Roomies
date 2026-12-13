import react from '@vitejs/plugin-react'
import { defineConfig, type Plugin } from 'vite'
import { VitePWA } from 'vite-plugin-pwa'
import splash from './splash.json' with { type: 'json' }
import { sprites } from './vite-sprites'

/** Links the start screens from `make sprites`; iOS does not use the manifest for them. */
function iosSplashScreens(): Plugin {
  return {
    name: 'roomies-splash',
    transformIndexHtml: () => splash.map(([width, height, ratio]) => ({
      tag: 'link',
      injectTo: 'head',
      attrs: {
        rel: 'apple-touch-startup-image',
        href: `/splash/${width! * ratio!}x${height! * ratio!}.png`,
        media: `(device-width: ${width}px) and (device-height: ${height}px) and (-webkit-device-pixel-ratio: ${ratio}) and (orientation: portrait)`,
      },
    })),
  }
}

export default defineConfig({
  plugins: [
    react(),
    sprites({ builtin: '../../assets', external: process.env.ASSET_DIR }),
    iosSplashScreens(),
    VitePWA({
      strategies: 'injectManifest',
      srcDir: 'src',
      filename: 'sw.ts',
      registerType: 'prompt',
      injectManifest: { globPatterns: ['**/*.{js,css,html,woff2,png}'], globIgnores: ['pixel/**', 'splash/**', 'screenshots/**'] },
      manifest: {
        name: 'Roomies',
        short_name: 'Roomies',
        description: 'Eure WG in Pixeln',
        lang: 'de',
        id: '/',
        start_url: '/',
        scope: '/',
        display: 'standalone',
        display_override: ['standalone'],
        orientation: 'portrait',
        background_color: '#3c3a5c',
        theme_color: '#3c3a5c',
        categories: ['lifestyle', 'productivity'],
        icons: [
          { src: '/icons/icon-192.png', sizes: '192x192', type: 'image/png' },
          { src: '/icons/icon-512.png', sizes: '512x512', type: 'image/png' },
          { src: '/icons/icon-maskable-512.png', sizes: '512x512', type: 'image/png', purpose: 'maskable' },
          { src: '/icons/icon-maskable-192.png', sizes: '192x192', type: 'image/png', purpose: 'maskable' },
          { src: '/icons/icon-monochrome-512.png', sizes: '512x512', type: 'image/png', purpose: 'monochrome' },
        ],
        shortcuts: [
          { name: 'Meine Aufgaben', short_name: 'Aufgaben', url: '/', icons: [{ src: '/icons/shortcut-tasks-96.png', sizes: '96x96', type: 'image/png' }] },
          { name: 'Einkaufsliste', short_name: 'Einkauf', url: '/shopping', icons: [{ src: '/icons/shortcut-shopping-96.png', sizes: '96x96', type: 'image/png' }] },
        ],
        // Created by `make screenshots`.
        screenshots: [
          { src: '/screenshots/tasks.png', sizes: '1080x1920', type: 'image/png', form_factor: 'narrow', label: 'Wer ist dran? Deine Aufgaben auf einen Blick' },
          { src: '/screenshots/flat.png', sizes: '1080x1920', type: 'image/png', form_factor: 'narrow', label: 'Eure WG und wie sauber sie gerade ist' },
          { src: '/screenshots/wide.png', sizes: '1920x1080', type: 'image/png', form_factor: 'wide', label: 'Roomies am Computer' },
        ],
      },
    }),
  ],
  server: {
    port: Number(process.env.WEB_PORT ?? 5173),
    strictPort: true,
    proxy: {
      '/api': { target: process.env.API_PROXY_TARGET ?? 'http://127.0.0.1:8088', ws: true },
    },
  },
})
