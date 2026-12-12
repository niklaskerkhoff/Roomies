// @vitest-environment jsdom
import type { DeviceSubscription, PushAdapter, PushStatus } from '@roomies/core'
import { onlineManager } from '@tanstack/react-query'
import { act, cleanup, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, expect, it } from 'vitest'
import { App } from '../App'
import { renderApp } from '../testing'

afterEach(cleanup)

const device: DeviceSubscription = { kind: 'webpush', endpoint: 'https://push.example.com/1', keys: { p256dh: 'p', auth: 'a' } }
function fakePush(status: PushStatus, refuse = false): PushAdapter {
  return {
    status: async () => status,
    subscribe: async () => {
      status = refuse ? 'denied' : 'on'
      return refuse ? null : device
    },
    current: async () => (status === 'on' ? device : null),
    unsubscribe: async () => void (status = 'off'),
  }
}
const routes = {
  'GET /me': {
    user: { id: 'u1', email: 'a@example.com', displayName: 'Anna' },
    households: [
      { id: 'h1', name: 'Villa', membershipId: 'm1', role: 'member', hasCharacter: true },
      { id: 'h2', name: 'Altbau', membershipId: 'm2', role: 'member', hasCharacter: true },
    ],
  },
  'GET /households/h1': { id: 'h1', name: 'Villa', timezone: 'Europe/Berlin', today: '2026-03-02', members: [], rooms: [] },
  'GET /households/h2': { id: 'h2', name: 'Altbau', timezone: 'Europe/Berlin', today: '2026-03-02', members: [], rooms: [] },
  'GET /push/config': { publicKey: 'KEY' },
  'GET /push/preferences': { disabled: ['task_due'] },
  'PUT /push/preferences': { disabled: [] },
  'POST /push/subscriptions': {},
  'DELETE /push/subscriptions': {},
  'POST /auth/logout': {},
}

it('enables notifications on this device and shows the types', async () => {
  const { requests } = renderApp(<App />, { path: '/settings', routes, push: fakePush('off') })
  await userEvent.click(await screen.findByRole('checkbox', { name: 'Auf diesem Gerät benachrichtigen' }))
  await waitFor(() => expect(requests.find((r) => r.route === 'POST /push/subscriptions')?.body).toEqual(device))
  const due = await screen.findByRole<HTMLInputElement>('checkbox', { name: 'Meine Aufgabe ist heute fällig' })
  expect(due.checked).toBe(false)
  await userEvent.click(due)
  await waitFor(() => expect(due.checked).toBe(true))
  expect(requests.find((r) => r.route === 'PUT /push/preferences')?.body).toEqual({ disabled: [] })
})

it('explains why notifications are not possible', async () => {
  renderApp(<App />, { path: '/settings', routes, push: fakePush('off', true) })
  await userEvent.click(await screen.findByRole('checkbox', { name: 'Auf diesem Gerät benachrichtigen' }))
  expect(await screen.findByText(/sind blockiert/)).toBeTruthy()
  cleanup()
  renderApp(<App />, { path: '/settings', routes: { ...routes, 'GET /push/config': { publicKey: null } } })
  expect(await screen.findByText(/Auf diesem Server/)).toBeTruthy()
})

it('removes the device before logging out', async () => {
  const { requests } = renderApp(<App />, { path: '/settings', routes, push: fakePush('on') })
  await userEvent.click(await screen.findByRole('button', { name: 'Abmelden' }))
  expect(await screen.findByRole('button', { name: 'Anmelden' })).toBeTruthy()
  const order = requests.map((r) => r.route).filter((r) => r === 'DELETE /push/subscriptions' || r === 'POST /auth/logout')
  expect(order).toEqual(['DELETE /push/subscriptions', 'POST /auth/logout'])
})

it('opens notifications in their household', async () => {
  const { requests } = renderApp(<App />, { path: '/h/h2/settings', routes })
  await waitFor(() => expect(requests.map((r) => r.route)).toContain('GET /households/h2'))
  expect(await screen.findByRole('heading', { name: 'Einstellungen' })).toBeTruthy()
})

it('tells when the device is offline', async () => {
  renderApp(<App />, { path: '/settings', routes })
  await screen.findByRole('heading', { name: 'Einstellungen' })
  act(() => onlineManager.setOnline(false))
  expect(screen.getByText(/^Offline/)).toBeTruthy()
  act(() => onlineManager.setOnline(true))
  expect(screen.queryByText(/^Offline/)).toBeNull()
})
