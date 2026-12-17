import { expect, test as base, type Browser, type Page } from '@playwright/test'
import { randomInt } from 'node:crypto'

const part = () => randomInt(1, 255)

/** Every test has an address of its own and fails if anything violates the content security policy. */
export const test = base.extend<{ csp: void }>({
  // eslint-disable-next-line no-empty-pattern -- required by Playwright
  extraHTTPHeaders: async ({}, provide) => provide({ 'X-Forwarded-For': `10.${part()}.${part()}.${part()}` }),
  csp: [async ({ context }, provide) => {
    const violations: string[] = []
    await context.exposeFunction('reportViolation', (text: string) => violations.push(text))
    await context.addInitScript(() => {
      document.addEventListener('securitypolicyviolation', (event) => {
        (window as unknown as { reportViolation(text: string): void }).reportViolation(`${event.violatedDirective}: ${event.blockedURI} on ${location.pathname}`)
      })
    })
    await provide()
    expect(violations).toEqual([])
  }, { auto: true }],
})

const button = (page: Page, name: string) => page.getByRole('button', { name, exact: true })

export interface Account { email: string; password: string }

async function register(page: Page, name: string): Promise<Account> {
  const account = { email: `${name.toLowerCase()}-${crypto.randomUUID()}@example.com`, password: crypto.randomUUID() }
  await page.getByLabel('Dein Name').fill(name)
  await page.getByLabel('E-Mail').fill(account.email)
  await page.getByLabel('Passwort').fill(account.password)
  await button(page, 'Registrieren').click()
  return account
}

export async function login(page: Page, { email, password }: Account) {
  await page.goto('/login')
  await page.getByLabel('E-Mail').fill(email)
  await page.getByLabel('Passwort').fill(password)
  await button(page, 'Anmelden').click()
}

async function createCharacter(page: Page) {
  await expect(page.getByRole('heading', { name: 'Erstelle deine Figur' })).toBeVisible()
  await button(page, 'Zufall').click()
  await button(page, 'Speichern').click()
  await expect(page.getByRole('navigation')).toBeVisible()
}

/** Registers Anna, who founds a household and becomes its admin. */
export async function foundHousehold(page: Page): Promise<Account> {
  await page.goto('/register')
  const account = await register(page, 'Anna')
  await page.getByLabel('Name der WG').fill('Villa Test')
  await button(page, 'WG gründen').click()
  await createCharacter(page)
  return account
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
