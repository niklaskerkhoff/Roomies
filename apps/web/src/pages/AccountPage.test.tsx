// @vitest-environment jsdom
import { cleanup, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, expect, it } from 'vitest'
import { App } from '../App'
import { Problem, renderApp } from '../testing'

afterEach(cleanup)

const household = { id: 'h1', name: 'Villa', membershipId: 'm1', role: 'member', hasCharacter: true }
const routes = {
  'GET /me': { user: { id: 'u1', email: 'anna@example.com', displayName: 'Anna' }, households: [household] },
  'GET /households/h1': { id: 'h1', name: 'Villa', timezone: 'Europe/Berlin', today: '2026-03-02', members: [], rooms: [] },
  'GET /me/sessions': [
    { id: 's1', browser: 'Safari', platform: 'iPhone', createdAt: '2026-03-01T08:00:00Z', lastUsedAt: '2026-03-02T08:00:00Z', current: true },
    { id: 's2', browser: 'Firefox', platform: 'Windows', createdAt: '2026-02-01T08:00:00Z', lastUsedAt: '2026-02-03T08:00:00Z', current: false },
  ],
  'DELETE /me/sessions': {},
  'DELETE /me/sessions/s2': {},
  'POST /me/password': {},
  'POST /me/delete': {},
}

it('is linked from the settings', async () => {
  renderApp(<App />, { path: '/settings', routes })
  await userEvent.click(await screen.findByRole('link', { name: 'Konto' }))
  expect(await screen.findByRole('heading', { name: 'Konto' })).toBeTruthy()
  expect(screen.getByText('anna@example.com')).toBeTruthy()
  expect(screen.getByRole('link', { name: 'Daten herunterladen' }).getAttribute('href')).toBe('/api/v1/me/export')
})

it('changes the password', async () => {
  const { requests } = renderApp(<App />, { path: '/account', routes })
  await userEvent.click(await screen.findByRole('button', { name: 'Passwort ändern' }))
  await userEvent.type(screen.getByLabelText('Aktuelles Passwort'), 'altes-passwort')
  await userEvent.type(screen.getByLabelText(/Neues Passwort/), 'lampe-kaktus-7')
  await userEvent.click(screen.getByRole('button', { name: 'Speichern' }))
  expect(await screen.findByText('Dein Passwort wurde geändert.')).toBeTruthy()
  expect(requests.find((r) => r.route === 'POST /me/password')?.body).toEqual({ currentPassword: 'altes-passwort', newPassword: 'lampe-kaktus-7' })
})

it('explains why a password is refused', async () => {
  renderApp(<App />, { path: '/account', routes: { ...routes, 'POST /me/password': new Problem(422, 'password_too_common') } })
  await userEvent.click(await screen.findByRole('button', { name: 'Passwort ändern' }))
  await userEvent.type(screen.getByLabelText('Aktuelles Passwort'), 'altes-passwort')
  await userEvent.type(screen.getByLabelText(/Neues Passwort/), 'password123')
  await userEvent.click(screen.getByRole('button', { name: 'Speichern' }))
  expect(await screen.findByText(/zu verbreitet/)).toBeTruthy()
})

it('lists devices and signs the others out', async () => {
  const { requests } = renderApp(<App />, { path: '/account', routes })
  expect((await screen.findByText('Safari auf iPhone')).closest('li')!.textContent).toContain('dieses Gerät')
  const other = screen.getByText('Firefox auf Windows').closest('li')!
  await userEvent.click(within(other).getByRole('button', { name: 'Abmelden' }))
  await waitFor(() => expect(requests.map((r) => r.route)).toContain('DELETE /me/sessions/s2'))
  await userEvent.click(await screen.findByRole('button', { name: 'Auf allen anderen Geräten abmelden' }))
  await waitFor(() => expect(requests.map((r) => r.route)).toContain('DELETE /me/sessions'))
})

it('deletes the account only after a confirmation', async () => {
  const { requests } = renderApp(<App />, { path: '/account', routes })
  await userEvent.click(await screen.findByRole('button', { name: 'Konto löschen' }))
  const dialog = await screen.findByRole('dialog')
  expect(requests.map((r) => r.route)).not.toContain('POST /me/delete')
  await userEvent.type(within(dialog).getByLabelText('Aktuelles Passwort'), 'lampe-kaktus-7')
  await userEvent.click(within(dialog).getByRole('button', { name: 'Endgültig löschen' }))
  expect(await screen.findByRole('button', { name: 'Anmelden' })).toBeTruthy()
  expect(requests.find((r) => r.route === 'POST /me/delete')?.body).toEqual({ currentPassword: 'lampe-kaktus-7' })
})

it('can be reached without a household', async () => {
  renderApp(<App />, { path: '/', routes: { ...routes, 'GET /me': { ...routes['GET /me'], households: [] } } })
  await userEvent.click(await screen.findByRole('link', { name: 'Konto' }))
  expect(await screen.findByRole('button', { name: 'Konto löschen' })).toBeTruthy()
})
