import { expect } from '@playwright/test'
import { execFile } from 'node:child_process'
import { promisify } from 'node:util'
import { createRoom, foundHousehold, login, test } from './helpers'

const newPassword = 'tasse-fenster-3'

test('changes the password and signs out everywhere', async ({ page, browser }) => {
  const account = await foundHousehold(page)
  const phone = await (await browser.newContext()).newPage()
  await login(phone, account)
  await expect(phone.getByRole('heading', { name: 'Villa Test' })).toBeVisible()

  // The other device is signed out together with the old password.
  await page.goto('/account')
  await page.getByRole('button', { name: 'Passwort ändern' }).click()
  await page.getByLabel('Aktuelles Passwort').fill(account.password)
  await page.getByLabel('Neues Passwort').fill(newPassword)
  await page.getByRole('button', { name: 'Speichern' }).click()
  await expect(page.getByText('Dein Passwort wurde geändert.')).toBeVisible()
  await phone.reload()
  await login(phone, { ...account, password: newPassword })
  await expect(phone.getByRole('heading', { name: 'Villa Test' })).toBeVisible()

  await page.reload()
  await page.getByRole('button', { name: 'Auf allen anderen Geräten abmelden' }).click()
  await expect(page.getByRole('button', { name: 'Auf allen anderen Geräten abmelden' })).toBeHidden()
  await phone.reload()
  await expect(phone.getByRole('button', { name: 'Anmelden' })).toBeVisible()
})

test('a forgotten password is replaced with a link from the operator', async ({ page, browser }) => {
  const account = await foundHousehold(page)
  const other = await (await browser.newContext()).newPage()
  await other.goto('/login')
  await other.getByRole('link', { name: 'Passwort vergessen?' }).click()
  await expect(other.getByText(/Wende dich an die Person, die Roomies für euch betreibt/)).toBeVisible()

  const { stdout } = await promisify(execFile)('e2e/.bin/server', ['admin', 'reset-link', account.email])
  const link = /http\S+/.exec(stdout)![0]
  await other.goto(link)
  await other.getByLabel('Neues Passwort').fill(newPassword)
  await other.getByRole('button', { name: 'Passwort speichern' }).click()
  await expect(other.getByRole('heading', { name: 'Villa Test' })).toBeVisible()

  await other.goto(link)
  await expect(other.getByText(/ungültig oder abgelaufen/)).toBeVisible()
  await page.reload()
  await expect(page.getByRole('button', { name: 'Anmelden' })).toBeVisible()
})

test('too many wrong passwords lock the account', async ({ page, browser }) => {
  const account = await foundHousehold(page)
  const other = await (await browser.newContext()).newPage()
  for (let i = 0; i < 5; i++) {
    await login(other, { ...account, password: 'falsch-geraten' })
    await expect(other.getByText('E-Mail oder Passwort ist falsch.')).toBeVisible()
  }
  await login(other, account)
  await expect(other.getByText('Zu viele Versuche. Bitte warte eine Minute.')).toBeVisible()
})

// The fixture in helpers.ts fails the test on any violation.
test('no screen violates the content security policy', async ({ page }) => {
  await foundHousehold(page)
  await createRoom(page, 'Küche', 'Küche')
  for (const path of ['/', '/flat', '/tasks/new', '/shopping', '/shop', '/stats', '/absences', '/more', '/settings', '/account', '/character']) {
    await page.goto(path)
    await expect(page.locator('h1')).toBeVisible()
    await page.waitForLoadState('networkidle')
  }
  await page.goto('/flat')
  await expect(page.locator('.scene-canvas')).toBeVisible()
})
