// Takes the screenshots for the install dialog: make screenshots
import { chromium } from '@playwright/test'
import fs from 'node:fs'
import path from 'node:path'

const out = path.resolve(import.meta.dirname, '../apps/web/public/screenshots')
const port = process.env.WEB_PORT ?? '5173'
const base = `http://localhost:${port}`
// Login of the demo household, see backend/internal/seed/seed.go.
const user = { email: 'anna@demo.test', password: 'roomies-demo' }

fs.mkdirSync(out, { recursive: true })
const browser = await chromium.launch({ channel: 'chromium', args: [`--host-resolver-rules=MAP localhost:${port} host.docker.internal:${port}`] })

async function take(file, url, options) {
  const context = await browser.newContext({ locale: 'de-DE', timezoneId: 'Europe/Berlin', reducedMotion: 'reduce', ...options })
  const page = await context.newPage()
  await page.addInitScript(() => localStorage.setItem('roomies.installDismissed', '1'))
  await page.goto(`${base}/login`)
  await page.getByLabel('E-Mail').fill(user.email)
  await page.getByLabel('Passwort').fill(user.password)
  await page.getByRole('button', { name: 'Anmelden' }).click()
  await page.getByRole('navigation').waitFor()
  await page.goto(base + url)
  await page.getByRole('navigation').waitFor()
  await page.waitForTimeout(1500) // sprites and fonts
  await page.screenshot({ path: path.join(out, file) })
  await context.close()
  console.log('wrote', file)
}

const phone = { viewport: { width: 360, height: 640 }, deviceScaleFactor: 3, isMobile: true, hasTouch: true }
await take('tasks.png', '/', phone)
await take('flat.png', '/flat', phone)
await take('wide.png', '/flat', { viewport: { width: 1280, height: 720 }, deviceScaleFactor: 1.5 })
await browser.close()
