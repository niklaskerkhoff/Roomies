// @vitest-environment jsdom
import { cleanup, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, expect, it } from 'vitest'
import { App } from '../App'
import { renderApp } from '../testing'

afterEach(cleanup)

const item = (id: string, name: string, checkedAt: string | null = null) => ({
  id, name, quantity: null, addedBy: 'm1', addedAt: '2026-01-01T00:00:00Z', checkedBy: checkedAt && 'm1', checkedAt,
})
const routes = {
  'GET /me': {
    user: { id: 'u1', email: 'a@example.com', displayName: 'Anna' },
    households: [{ id: 'h1', name: 'Villa', membershipId: 'm1', role: 'member', hasCharacter: true }],
  },
  'GET /households/h1': { id: 'h1', name: 'Villa', timezone: 'Europe/Berlin', today: '2026-03-02', members: [], rooms: [] },
  'GET /households/h1/shopping': {
    items: [item('i1', 'Milch'), item('i2', 'Brot', new Date().toISOString()), item('i3', 'Uralt', '2020-01-01T00:00:00Z')],
    suggestions: ['Kaffee'],
  },
  'POST /households/h1/shopping': item('i4', 'Kaffee'),
  'PATCH /households/h1/shopping/i1': item('i1', 'Milch', new Date().toISOString()),
}

it('shows open and recently checked items', async () => {
  renderApp(<App />, { path: '/shopping', routes })
  expect((await screen.findByRole<HTMLInputElement>('checkbox', { name: 'Milch' })).checked).toBe(false)
  const cart = screen.getByRole('heading', { name: 'Im Wagen' }).closest('section')!
  expect(within(cart).getByRole<HTMLInputElement>('checkbox', { name: 'Brot' }).checked).toBe(true)
  expect(screen.queryByText('Uralt')).toBeNull()
})

it('adds typed and suggested items and checks them off', async () => {
  const { requests } = renderApp(<App />, { path: '/shopping', routes })
  const sent = (route: string) => requests.filter((r) => r.route === route).map((r) => r.body)
  await userEvent.type(await screen.findByLabelText('Was fehlt?'), '2 l Hafermilch{Enter}')
  await waitFor(() => expect(sent('POST /households/h1/shopping')).toEqual([{ name: 'Hafermilch', quantity: '2 l' }]))
  await userEvent.click(await screen.findByRole('button', { name: '+ Kaffee' }))
  await waitFor(() => expect(sent('POST /households/h1/shopping')[1]).toEqual({ name: 'Kaffee' }))
  await userEvent.click(screen.getByRole('checkbox', { name: 'Milch' }))
  await waitFor(() => expect(sent('PATCH /households/h1/shopping/i1')).toEqual([{ checked: true }]))
})
