import { expect, test } from '@playwright/test'
import { foundHousehold } from './helpers'

test('shows translated push messages', async ({ page, context }) => {
  await context.grantPermissions(['notifications'])
  await foundHousehold(page)
  await page.evaluate(() => navigator.serviceWorker.ready)
  const worker = context.serviceWorkers()[0]!
  // `ready` comes while the worker is still activating; Chromium drops simulated messages until it is done.
  await expect.poll(() => worker.evaluate(() => (self as unknown as ServiceWorkerGlobalScope).registration.active?.state)).toBe('activated')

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
  const shown = () => worker.evaluate(async () =>
    (await (self as unknown as ServiceWorkerGlobalScope).registration.getNotifications()).map((n) => `${n.title} / ${n.body}`))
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
