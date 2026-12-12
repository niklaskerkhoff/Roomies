// @vitest-environment jsdom
import { cleanup, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, expect, it } from 'vitest'
import { App } from '../App'
import { renderApp } from '../testing'

afterEach(cleanup)

const member = (id: string, displayName: string) => ({
  id, userId: `u-${id}`, displayName, role: 'member', joinedAt: '2026-01-01', leftAt: null, active: true, character: null, absence: null,
})
const item = (id: string, title: string, cost: number) => ({ id, title, description: '', cost, payFulfiller: true, active: true })
const voucher = (id: string, title: string, ownerId: string, status: string) => ({
  id, title, cost: 5, payFulfiller: true, ownerId, status, purchasedAt: '2026-01-01T00:00:00Z', redeemedAt: null, fulfilledBy: null, fulfilledAt: null,
})
const routes = {
  'GET /me': {
    user: { id: 'u1', email: 'a@example.com', displayName: 'Anna' },
    households: [{ id: 'h1', name: 'Villa', membershipId: 'm1', role: 'member', hasCharacter: true }],
  },
  'GET /households/h1': { id: 'h1', name: 'Villa', timezone: 'Europe/Berlin', today: '2026-03-02', members: [member('m1', 'Anna'), member('m2', 'Ben')], rooms: [] },
  'GET /households/h1/points': {
    balances: [{ memberId: 'm1', points: 6 }, { memberId: 'm2', points: 2 }],
    ledger: [{ id: 'l1', memberId: 'm1', delta: 6, reason: 'task', title: 'Altglas', createdAt: '2026-03-01T12:00:00Z' }],
  },
  'GET /households/h1/shop': [item('s1', 'Kochen', 5), item('s2', 'Frühstück', 8)],
  'GET /households/h1/vouchers': [voucher('v1', 'Massage', 'm1', 'owned'), voucher('v2', 'Einkaufen', 'm2', 'redeemed')],
  'POST /households/h1/shop/s1/buy': voucher('v3', 'Kochen', 'm1', 'owned'),
  'POST /households/h1/vouchers/v1/redeem': voucher('v1', 'Massage', 'm1', 'redeemed'),
  'POST /households/h1/vouchers/v2/fulfill': voucher('v2', 'Einkaufen', 'm2', 'fulfilled'),
  'POST /households/h1/vouchers/v3/cancel': voucher('v3', 'Kochen', 'm1', 'cancelled'),
}

it('sells only what one can afford and can return it at once', async () => {
  const { requests } = renderApp(<App />, { path: '/shop', routes })
  const buy = await screen.findByRole<HTMLButtonElement>('button', { name: 'Kochen für 5 Punkte kaufen' })
  await waitFor(() => expect(buy.disabled).toBe(false))
  expect(screen.getByRole<HTMLButtonElement>('button', { name: 'Frühstück für 8 Punkte kaufen' }).disabled).toBe(true)
  await userEvent.click(buy)
  await userEvent.click(await screen.findByRole('button', { name: 'Rückgängig' }))
  await waitFor(() => expect(requests.map((r) => r.route)).toContain('POST /households/h1/vouchers/v3/cancel'))
})

it('redeems own vouchers and fulfills favors of others', async () => {
  const { requests } = renderApp(<App />, { path: '/shop', routes })
  const mine = (await screen.findByRole('heading', { name: 'Meine Gutscheine' })).closest('section')!
  await userEvent.click(within(mine).getByRole('button', { name: 'Einlösen' }))
  await userEvent.click(await screen.findByRole('button', { name: 'Erledigt: Einkaufen' }))
  await waitFor(() => expect(requests.map((r) => r.route)).toEqual(expect.arrayContaining([
    'POST /households/h1/vouchers/v1/redeem', 'POST /households/h1/vouchers/v2/fulfill',
  ])))
})
