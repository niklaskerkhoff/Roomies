// @vitest-environment jsdom
import { act, cleanup, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, expect, it, vi } from 'vitest'
import { App } from '../App'
import { renderApp } from '../testing'
import { watchUpdates } from '../update'
import { UpdatePrompt } from './UpdatePrompt'

afterEach(cleanup)

/** The calendar day in a number of days, as the app sees it. */
const day = (days: number) => new Date(Date.now() + days * 86_400_000).toLocaleDateString('sv', { timeZone: 'Europe/Berlin' })
const task = (id: string, dueDate: string, nextAssigneeId: string) => ({ id, title: id, kind: 'recurring', active: true, points: 0, participantIds: [], nextAssigneeId, dueDate })
const routes = {
  'GET /me': {
    user: { id: 'u1', email: 'a@example.com', displayName: 'Anna' },
    households: [{ id: 'h1', name: 'Villa', membershipId: 'm1', role: 'member', hasCharacter: true }],
  },
  'GET /households/h1': { id: 'h1', name: 'Villa', timezone: 'Europe/Berlin', today: day(0), members: [], rooms: [] },
  'GET /households/h1/tasks': [task('late', day(-1), 'm1'), task('today', day(0), 'm1'), task('soon', day(1), 'm1'), task('other', day(-1), 'm2')],
}

it('shows the number of own due tasks on the app icon', async () => {
  const setAppBadge = vi.fn(() => Promise.resolve())
  const clearAppBadge = vi.fn(() => Promise.resolve())
  Object.assign(navigator, { setAppBadge, clearAppBadge })
  renderApp(<App />, { path: '/more', routes })
  await waitFor(() => expect(setAppBadge).toHaveBeenCalledWith(2))
  expect(clearAppBadge).not.toHaveBeenCalled()
  cleanup()
  expect(clearAppBadge).toHaveBeenCalled()
})

function newVersion() {
  const serviceWorker = new EventTarget()
  Object.defineProperty(navigator, 'serviceWorker', { value: serviceWorker, configurable: true })
  const activate = vi.fn(() => Promise.resolve())
  const reload = vi.fn()
  watchUpdates((options) => {
    queueMicrotask(() => act(() => options.onNeedRefresh!()))
    return activate
  }, reload)
  return { activate, reload, takeOver: () => act(() => void serviceWorker.dispatchEvent(new Event('controllerchange'))) }
}

it('reloads for a new version only when asked to', async () => {
  renderApp(<UpdatePrompt />)
  expect(screen.queryByRole('status')).toBeNull()
  const { activate, reload, takeOver } = newVersion()
  expect(await screen.findByText('Neue Version verfügbar')).toBeTruthy()
  expect(activate).not.toHaveBeenCalled()
  await userEvent.click(screen.getByRole('button', { name: 'Neu laden' }))
  expect(activate).toHaveBeenCalledOnce()
  expect(reload).not.toHaveBeenCalled()
  takeOver()
  expect(reload).toHaveBeenCalledOnce()
})

it('keeps a tab as it is when the new version was accepted in another one', async () => {
  renderApp(<UpdatePrompt />)
  const { activate, reload, takeOver } = newVersion()
  await screen.findByText('Neue Version verfügbar')
  takeOver()
  expect(reload).not.toHaveBeenCalled()
  await userEvent.click(screen.getByRole('button', { name: 'Neu laden' }))
  expect(reload).toHaveBeenCalledOnce()
  expect(activate).not.toHaveBeenCalled()
})
