/// <reference lib="webworker" />
import { createI18n, notificationText, type NotificationMessage } from '@roomies/i18n'
import type { SpriteManifest } from '@roomies/scene'
import { showBadge } from './badge'
import { cleanupOutdatedCaches, createHandlerBoundToURL, precacheAndRoute } from 'workbox-precaching'
import { NavigationRoute, registerRoute } from 'workbox-routing'
import { NetworkFirst } from 'workbox-strategies'

declare const self: ServiceWorkerGlobalScope & typeof globalThis

// A new version takes over when the user agrees, see update.ts.
self.addEventListener('message', (event) => {
  if ((event.data as { type?: string } | null)?.type === 'SKIP_WAITING') void self.skipWaiting()
})
self.addEventListener('activate', (event) => event.waitUntil(self.clients.claim()))

/* ---- offline shell ---- */

// All build output is precached and every app route resolves to index.html.
precacheAndRoute(self.__WB_MANIFEST)
cleanupOutdatedCaches()
registerRoute(new NavigationRoute(createHandlerBoundToURL('/index.html'), { denylist: [/^\/api\//, /^\/healthz/] }))

// Sprites may be replaced on the server at any time, so they are not part of the precache.
const SPRITES = 'sprites'
registerRoute(({ url }) => url.origin === self.location.origin && url.pathname.startsWith('/pixel/'), new NetworkFirst({ cacheName: SPRITES, networkTimeoutSeconds: 3 }))
self.addEventListener('install', (event) => event.waitUntil(cacheSprites().catch(() => undefined)))

async function cacheSprites() {
  const cache = await caches.open(SPRITES)
  await cache.add('/pixel/manifest.json')
  const manifest = (await (await cache.match('/pixel/manifest.json'))!.json()) as SpriteManifest
  await cache.addAll(Object.values(manifest.sheets).map((path) => `/pixel/${path}`))
}

/* ---- notifications ---- */

const i18n = createI18n()

self.addEventListener('push', (event) => {
  const message = event.data?.json() as NotificationMessage | undefined
  if (!message) return
  const { title, body } = notificationText(i18n, message)
  const show = self.registration.showNotification(title, {
    body, tag: message.tag, icon: '/icons/icon-192.png', lang: i18n.language, data: { url: message.url },
  })
  event.waitUntil(message.dueTasks === undefined ? show : Promise.all([show, showBadge(message.dueTasks)]))
})

self.addEventListener('notificationclick', (event) => {
  event.notification.close()
  const { url } = event.notification.data as { url: string }
  event.waitUntil(open(new URL(url, self.location.origin)))
})

async function open(url: URL) {
  if (url.origin !== self.location.origin) return
  const [client] = await self.clients.matchAll({ type: 'window' })
  if (client) {
    await client.focus()
    await client.navigate(url.href)
  } else {
    await self.clients.openWindow(url.href)
  }
}
