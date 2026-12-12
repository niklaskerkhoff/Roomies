import { expect, test } from '@playwright/test'
import { createRoom, createTask, foundHousehold, joinHousehold } from './helpers'

test('two people share chores: takeover, live update and undo', async ({ page: anna, browser }) => {
  await foundHousehold(anna)
  await createRoom(anna, 'Bad', 'Großes Bad')
  await createTask(anna, { title: 'Bad putzen', room: 'Großes Bad' })
  const ben = await joinHousehold(browser, anna)

  // Anna is next. Ben does it for her, which Anna sees without reloading.
  await anna.goto('/tasks')
  await expect(anna.getByRole('button', { name: 'Erledigt: Bad putzen' })).toBeVisible()
  await anna.getByText('Bad putzen').click()
  await expect(anna.getByText('noch nie')).toBeVisible()
  await ben.getByRole('button', { name: 'Mach ich: Bad putzen' }).click()
  await expect(ben.getByText('„Bad putzen“ erledigt!')).toBeVisible()
  await expect(anna.getByText(/^Ben, /)).toBeVisible()
  // Anna still owes, so she stays next.
  await expect(ben.getByRole('button', { name: 'Mach ich: Bad putzen' })).toBeVisible()

  await ben.getByRole('button', { name: 'Rückgängig' }).click()
  await expect(anna.getByText('noch nie')).toBeVisible()
})

test('the shopping list is shared live', async ({ page: anna, browser }) => {
  await foundHousehold(anna)
  const ben = await joinHousehold(browser, anna)
  await anna.getByRole('link', { name: 'Einkauf' }).click()
  await ben.getByRole('link', { name: 'Einkauf' }).click()
  await anna.getByLabel('Was fehlt?').fill('2 l Milch')
  await anna.getByLabel('Was fehlt?').press('Enter')
  await ben.getByRole('checkbox', { name: 'Milch (2 l)' }).click() // moves to another list at once
  await expect(anna.getByRole('heading', { name: 'Im Wagen' })).toBeVisible()
  await expect(anna.getByRole('checkbox', { name: 'Milch (2 l)' })).toBeChecked()
})

test('effort points buy a favor', async ({ page: anna, browser }) => {
  await foundHousehold(anna)
  const ben = await joinHousehold(browser, anna)
  await createTask(anna, { title: 'Altglas', oneOff: true, points: 5 })
  await anna.getByRole('link', { name: 'Aufgaben' }).click()
  await anna.getByRole('button', { name: 'Mach ich: Altglas' }).click()
  await expect(anna.getByText('„Altglas“ erledigt! ★ +5')).toBeVisible()

  await anna.getByRole('link', { name: 'Shop' }).click()
  await anna.getByRole('button', { name: 'Angebot hinzufügen' }).click()
  await anna.getByLabel('Was gibt es?').fill('Ben kocht')
  await anna.getByLabel('Preis in Punkten').fill('4')
  await anna.getByRole('button', { name: 'Speichern' }).click()
  await anna.getByRole('button', { name: 'Ben kocht für 4 Punkte kaufen' }).click()
  await anna.getByRole('button', { name: 'Einlösen' }).click()

  await ben.getByRole('link', { name: 'Shop' }).click()
  await ben.getByRole('button', { name: 'Erledigt: Ben kocht' }).click()
  await expect(anna.getByText('Erfüllt von Ben')).toBeVisible()
  await expect(ben.locator('.balance')).toHaveText('★ 4')
  await expect(anna.locator('.balance')).toHaveText('★ 1')
})

test('the status board draws the flat and opens rooms', async ({ page }) => {
  await foundHousehold(page)
  await createRoom(page, 'Küche', 'Küche')
  await createRoom(page, 'Balkon', 'Dachterrasse')
  await page.getByRole('link', { name: 'WG' }).click()
  const canvas = page.locator('.scene-canvas')
  await expect(canvas).toBeVisible()
  await expect(async () => {
    // Many colours mean that the sprites arrived, not only the walls.
    const image = await canvas.screenshot()
    expect(image.length).toBeGreaterThan(4000)
  }).toPass()
  const box = (await canvas.boundingBox())!
  await canvas.click({ position: { x: box.width * 0.75, y: box.height / 2 } })
  await expect(page.getByRole('heading', { name: 'Dachterrasse' })).toBeVisible()
})
