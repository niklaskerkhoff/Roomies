import { expect, type Browser, type Page } from '@playwright/test'

const button = (page: Page, name: string) => page.getByRole('button', { name, exact: true })

async function register(page: Page, name: string) {
  await page.getByLabel('Dein Name').fill(name)
  await page.getByLabel('E-Mail').fill(`${name.toLowerCase()}-${crypto.randomUUID()}@example.com`)
  await page.getByLabel('Passwort').fill(crypto.randomUUID())
  await button(page, 'Registrieren').click()
}

async function createCharacter(page: Page) {
  await expect(page.getByRole('heading', { name: 'Erstelle deine Figur' })).toBeVisible()
  await button(page, 'Zufall').click()
  await button(page, 'Speichern').click()
  await expect(page.getByRole('navigation')).toBeVisible()
}

/** Registers Anna, who founds a household and becomes its admin. */
export async function foundHousehold(page: Page) {
  await page.goto('/register')
  await register(page, 'Anna')
  await page.getByLabel('Name der WG').fill('Villa Test')
  await button(page, 'WG gründen').click()
  await createCharacter(page)
}

/** Lets Ben join with an invite link of Anna, on his own device. */
export async function joinHousehold(browser: Browser, admin: Page): Promise<Page> {
  await admin.goto('/settings')
  await button(admin, 'Link erstellen').click()
  const link = await admin.getByLabel('Einladungslink').inputValue()
  const ben = await (await browser.newContext()).newPage()
  await ben.goto(link)
  await register(ben, 'Ben')
  await button(ben, 'Beitreten').click()
  await createCharacter(ben)
  return ben
}

export async function createRoom(page: Page, template: string, name: string) {
  await page.goto('/settings')
  await button(page, 'Raum hinzufügen').click()
  await page.getByLabel('Vorlage').selectOption({ label: template })
  await page.getByLabel('Name', { exact: true }).fill(name)
  await page.locator('form', { has: page.getByLabel('Vorlage') }).getByRole('button', { name: 'Speichern' }).click()
  await expect(button(page, `Bearbeiten: ${name}`)).toBeVisible()
}

interface TaskInput { title: string; room?: string; oneOff?: boolean; points?: number }

export async function createTask(page: Page, { title, room, oneOff, points }: TaskInput) {
  await page.goto('/tasks/new')
  await page.getByLabel('Titel').fill(title)
  if (room) await page.getByRole('combobox', { name: 'Raum', exact: true }).selectOption({ label: room })
  if (oneOff) await page.getByRole('combobox', { name: 'Art', exact: true }).selectOption({ label: 'Einmalig' })
  if (points) await page.getByLabel(/^Punkte\s*Extra/).fill(String(points))
  await button(page, 'Speichern').click()
  await expect(page).not.toHaveURL(/new/)
}
