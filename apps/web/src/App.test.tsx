// @vitest-environment jsdom
import { cleanup, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it } from 'vitest'
import { App } from './App'
import { renderApp } from './testing'

afterEach(cleanup)

const user = { id: 'u1', email: 'a@example.com', displayName: 'Anna' }
const mine = { id: 'h1', name: 'Villa', membershipId: 'm1', role: 'admin', hasCharacter: true }

describe('entry points', () => {
  it('asks visitors to log in', async () => {
    renderApp(<App />)
    expect(await screen.findByRole('button', { name: 'Anmelden' })).toBeTruthy()
  })

  it('shows who invites on the join page', async () => {
    renderApp(<App />, { path: '/join/abc', routes: { 'GET /invites/abc': { householdName: 'Villa' } } })
    expect(await screen.findByText('Einladung in „Villa“')).toBeTruthy()
    expect(screen.getByRole('button', { name: 'Registrieren' })).toBeTruthy()
  })

  it('lets a new user create a household', async () => {
    const { requests } = renderApp(<App />, { routes: { 'GET /me': { user, households: [] }, 'POST /households': mine } })
    await userEvent.type(await screen.findByLabelText('Name der WG'), 'Villa')
    await userEvent.click(screen.getByRole('button', { name: 'WG gründen' }))
    await waitFor(() => expect(requests.find((r) => r.route === 'POST /households')?.body).toMatchObject({ name: 'Villa' }))
  })

  it('asks new members for a character first', async () => {
    const { requests } = renderApp(<App />, {
      routes: {
        'GET /me': { user, households: [{ ...mine, hasCharacter: false }] },
        'GET /households/h1': { id: 'h1', name: 'Villa', timezone: 'Europe/Berlin', today: '2026-03-02', members: [], rooms: [] },
        'PUT /households/h1/members/m1/character': {},
      },
    })
    await userEvent.click(await screen.findByRole('button', { name: 'Oberteil 3' }))
    await userEvent.click(screen.getByRole('button', { name: 'Speichern' }))
    await waitFor(() => expect(requests.find((r) => r.route.startsWith('PUT'))?.body).toMatchObject({ top: 2, accessory: null }))
  })
})
