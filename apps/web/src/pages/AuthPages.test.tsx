// @vitest-environment jsdom
import { cleanup, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, expect, it } from 'vitest'
import { App } from '../App'
import { Problem, renderApp, type Routes } from '../testing'

afterEach(cleanup)

const config = (registrationMode: string, passwordReset = 'admin') => ({ 'GET /config': { registrationMode, passwordReset } })

it('explains how to get a reset link while there is no mail', async () => {
  renderApp(<App />, { path: '/login', routes: config('open') })
  await userEvent.click(await screen.findByRole('link', { name: 'Passwort vergessen?' }))
  expect(await screen.findByText(/Wende dich an die Person, die Roomies für euch betreibt/)).toBeTruthy()
})

it('tells how long to wait after too many attempts', async () => {
  const locked = new Problem(429, 'rate_limited', { 'Retry-After': '230' })
  renderApp(<App />, { path: '/login', routes: { ...config('open'), 'POST /auth/login': locked } })
  await userEvent.type(await screen.findByLabelText('E-Mail'), 'anna@example.com')
  await userEvent.type(screen.getByLabelText('Passwort'), 'falsch')
  await userEvent.click(screen.getByRole('button', { name: 'Anmelden' }))
  expect((await screen.findByRole('alert')).textContent).toBe('Zu viele Versuche. Bitte warte 4 Minuten.')
})

it('asks for the address once links are sent by mail', async () => {
  const { requests } = renderApp(<App />, { path: '/forgot', routes: { ...config('open', 'email'), 'POST /auth/password-reset/request': {} } })
  await userEvent.type(await screen.findByLabelText('E-Mail'), 'anna@example.com')
  await userEvent.click(screen.getByRole('button', { name: 'Link anfordern' }))
  expect(await screen.findByRole('status')).toBeTruthy()
  expect(requests.find((r) => r.route === 'POST /auth/password-reset/request')?.body).toEqual({ email: 'anna@example.com' })
})

it('sets a new password with a reset link', async () => {
  const routes: Routes = { 'GET /auth/password-reset/tok': {}, 'POST /auth/password-reset/tok': {} }
  const { requests } = renderApp(<App />, { path: '/reset/tok', routes })
  await userEvent.type(await screen.findByLabelText(/Neues Passwort/), 'lampe-kaktus-7')
  routes['GET /me'] = { user: { id: 'u1', email: 'anna@example.com', displayName: 'Anna' }, households: [] }
  await userEvent.click(screen.getByRole('button', { name: 'Passwort speichern' }))
  expect(await screen.findByRole('heading', { name: 'Oder einer WG beitreten' })).toBeTruthy()
  expect(requests.filter((r) => r.route === 'GET /auth/password-reset/tok')).toHaveLength(1)
  await waitFor(() => expect(requests.find((r) => r.route === 'POST /auth/password-reset/tok')?.body).toEqual({ password: 'lampe-kaktus-7' }))
})

it('rejects expired reset links', async () => {
  renderApp(<App />, { path: '/reset/old', routes: { 'GET /auth/password-reset/old': new Problem(404, 'reset_invalid') } })
  expect(await screen.findByText(/ungültig oder abgelaufen/)).toBeTruthy()
  expect(screen.queryByLabelText(/Neues Passwort/)).toBeNull()
})

it('offers registration only with an invite in invite mode', async () => {
  renderApp(<App />, { path: '/register', routes: config('invite') })
  expect(await screen.findByText(/nur mit einem Einladungslink/)).toBeTruthy()
  expect(screen.queryByLabelText('E-Mail')).toBeNull()
  cleanup()
  const { requests } = renderApp(<App />, {
    path: '/join/inv',
    routes: { ...config('invite'), 'GET /invites/inv': { householdName: 'Villa' }, 'POST /auth/register': {} },
  })
  await userEvent.type(await screen.findByLabelText('E-Mail'), 'ben@example.com')
  await userEvent.type(screen.getByLabelText(/Name/), 'Ben')
  await userEvent.type(screen.getByLabelText(/^Passwort/), 'lampe-kaktus-7')
  await userEvent.click(screen.getByRole('button', { name: 'Registrieren' }))
  await waitFor(() => expect(requests.find((r) => r.route === 'POST /auth/register')?.body).toMatchObject({ inviteToken: 'inv' }))
})
