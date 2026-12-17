import { createServer } from 'node:http'
import type { AddressInfo } from 'node:net'
import { expect } from '@playwright/test'
import { foundHousehold, test } from './helpers'

test('shows translated push messages', async ({ page, context }) => {
  await context.grantPermissions(['notifications'])
  await foundHousehold(page)
  await page.evaluate(() => navigator.serviceWorker.ready)
  const worker = context.serviceWorkers()[0]!
  // `ready` comes while the worker is still activating; Chromium drops simulated messages until it is done.
  await expect.poll(() => worker.evaluate(() => (self as unknown as ServiceWorkerGlobalScope).registration.active?.state)).toBe('activated')

  // Without a notification service, as in the container, Chromium closes notifications again at
  // once. So record them instead of asking which ones are open.
  await worker.evaluate(() => {
    const scope = self as unknown as ServiceWorkerGlobalScope & { shown: string[] }
    const show = scope.registration.showNotification.bind(scope.registration)
    scope.shown = []
    scope.registration.showNotification = async (title, options) => {
      await show(title, options)
      scope.shown.push(`${title} / ${options?.body}`)
    }
  })

  const cdp = await context.newCDPSession(page)
  const registration = new Promise<string>((resolve) => {
    cdp.on('ServiceWorker.workerRegistrationUpdated', ({ registrations }) => registrations[0] && resolve(registrations[0].registrationId))
  })
  await cdp.send('ServiceWorker.enable')
  await cdp.send('ServiceWorker.deliverPushMessage', {
    origin: new URL(page.url()).origin,
    registrationId: await registration,
    data: JSON.stringify({ type: 'task_due', params: { task: 'Bad putzen' }, url: '/shopping', tag: 'task-1' }),
  })
  const shown = () => worker.evaluate(() => (self as unknown as { shown: string[] }).shown)
  await expect.poll(shown).toEqual(['Du bist dran: Bad putzen / Heute fällig.'])
})

// Must not open a CDP session: that breaks the emulation of navigator.onLine.
test('starts without a connection and recovers', async ({ page, context }) => {
  await foundHousehold(page)
  await page.evaluate(() => navigator.serviceWorker.ready)
  await context.setOffline(true)
  await page.reload()
  await expect(page.getByText('Du bist offline.')).toBeVisible()
  await context.setOffline(false)
  await expect(page.getByRole('heading', { name: 'Villa Test' })).toBeVisible()
})

test('keeps the session after a reload and logs out', async ({ page }) => {
  await foundHousehold(page)
  await page.reload()
  await expect(page.getByRole('heading', { name: 'Villa Test' })).toBeVisible()
  await page.goto('/settings')
  await page.getByRole('button', { name: 'Abmelden' }).click()
  await expect(page.getByRole('button', { name: 'Anmelden' })).toBeVisible()
})

interface ManifestImage { src: string; sizes: string; type: string; purpose?: string; form_factor?: string }

test('can be installed', async ({ page, request }) => {
  await page.goto('/login')
  const href = await page.locator('link[rel=manifest]').getAttribute('href')
  const response = await request.get(href!)
  expect(response.headers()['content-type']).toBe('application/manifest+json')
  const manifest = await response.json() as Record<string, unknown> & {
    icons: ManifestImage[]; screenshots: ManifestImage[]; shortcuts: { name: string; url: string; icons: ManifestImage[] }[]
  }
  expect(manifest).toMatchObject({
    id: '/', name: 'Roomies', short_name: 'Roomies', start_url: '/', scope: '/', lang: 'de', display: 'standalone',
    theme_color: '#3c3a5c', background_color: '#3c3a5c', categories: ['lifestyle', 'productivity'],
  })
  expect(manifest.icons.map((i) => `${i.purpose ?? 'any'} ${i.sizes}`).sort()).toEqual(
    ['any 192x192', 'any 512x512', 'maskable 192x192', 'maskable 512x512', 'monochrome 512x512'])
  expect(manifest.screenshots.map((s) => s.form_factor).sort()).toEqual(['narrow', 'narrow', 'wide'])
  expect(manifest.shortcuts.map((s) => s.url)).toEqual(['/', '/shopping'])

  const startScreens = await page.locator('link[rel=apple-touch-startup-image]').evaluateAll((links) => (links as HTMLLinkElement[]).map((l) => new URL(l.href).pathname))
  expect(startScreens.length).toBeGreaterThan(5)
  const images: Pick<ManifestImage, 'src' | 'sizes' | 'type'>[] = [
    ...manifest.icons, ...manifest.screenshots, ...manifest.shortcuts.flatMap((s) => s.icons),
    ...startScreens.map((src) => ({ src, sizes: /\d+x\d+/.exec(src)![0], type: 'image/png' })),
  ]
  for (const { src, sizes, type } of images) {
    const image = await request.get(src)
    expect(image.headers()['content-type'], src).toBe(type)
    const png = await image.body()
    expect(`${png.readUInt32BE(16)}x${png.readUInt32BE(20)}`, src).toBe(sizes)
  }
  for (const icon of ['/favicon.ico', '/favicon.svg', '/icons/apple-touch-icon.png']) expect((await request.get(icon)).ok(), icon).toBe(true)

  await page.evaluate(() => navigator.serviceWorker.ready)
  expect((await request.get('/sw.js')).headers()['cache-control']).toBe('no-cache')
  const cdp = await page.context().newCDPSession(page)
  const { installabilityErrors } = await cdp.send('Page.getInstallabilityErrors')
  // Contexts of Playwright count as incognito windows, where nothing can be installed.
  expect(installabilityErrors.map((e) => e.errorId).filter((id) => id !== 'in-incognito')).toEqual([])
})

test('offers a new version and reloads only when asked to', async ({ page, baseURL }) => {
  // A proxy in front of the app that can pretend that another version was deployed.
  let version = ''
  const proxy = createServer((req, res) => {
    void fetch(baseURL! + req.url!).then(async (answer) => {
      const headers = Object.fromEntries(['content-type', 'cache-control'].flatMap((h) => answer.headers.get(h) ? [[h, answer.headers.get(h)!]] : []))
      const body = Buffer.from(await answer.arrayBuffer())
      res.writeHead(answer.status, headers).end(req.url === '/sw.js' ? Buffer.concat([body, Buffer.from(version)]) : body)
    })
  })
  await new Promise<void>((done) => proxy.listen(0, 'localhost', done))
  try {
    await page.goto(`http://localhost:${(proxy.address() as AddressInfo).port}/login`)
    await page.evaluate(() => navigator.serviceWorker.ready)
    await page.getByLabel('E-Mail').fill('halb@getippt')
    const prompt = page.getByText('Neue Version verfügbar')
    await expect(prompt).toBeHidden()

    version = '\n// new'
    // The app returns to the foreground.
    await page.evaluate(() => document.dispatchEvent(new Event('visibilitychange')))
    await expect(prompt).toBeVisible()
    await expect(page.getByLabel('E-Mail')).toHaveValue('halb@getippt')

    await page.getByRole('button', { name: 'Neu laden' }).click()
    await expect(page.getByLabel('E-Mail')).toHaveValue('')
    await expect(prompt).toBeHidden()
  } finally {
    proxy.closeAllConnections()
    proxy.close()
  }
})
