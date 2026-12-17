// @vitest-environment jsdom
import type { Household, Member, Task } from '@roomies/core'
import { cleanup, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, expect, it } from 'vitest'
import { App } from '../App'
import { renderApp } from '../testing'

afterEach(cleanup)

const member = (id: string, displayName: string): Member => ({
  id, userId: `u-${id}`, displayName, role: 'member', joinedAt: '2026-01-01', leftAt: null, active: true, character: null, absence: null,
})
const household: Household = {
  id: 'h1', name: 'Villa', timezone: 'Europe/Berlin', today: '2026-03-02', members: [member('m1', 'Anna'), member('m2', 'Ben')], rooms: [],
}
const task = (id: string, title: string, nextAssigneeId: string | null, patch: Partial<Task> = {}): Task => ({
  id, title, nextAssigneeId, roomId: null, description: '', kind: 'recurring', intervalDays: 7, effortWeight: 1, points: 0,
  pointsDeadlineHours: null, pointsDeadlineAt: null, active: true, participantIds: [], createdAt: '2020-01-01T00:00:00Z', lastCompletedAt: null,
  lastCompletedBy: null, dueDate: '2020-01-08', overdue: true, balances: [], ...patch,
})
const routes = {
  'GET /me': {
    user: { id: 'u-m1', email: 'a@example.com', displayName: 'Anna' },
    households: [{ id: 'h1', name: 'Villa', membershipId: 'm1', role: 'member', hasCharacter: true }],
  },
  'GET /households/h1': household,
  'GET /households/h1/tasks': [
    task('t1', 'Bad putzen', 'm1'), task('t2', 'Flur wischen', 'm2'),
    task('t3', 'Altglas', null, { kind: 'one_off', intervalDays: null, dueDate: null }),
  ],
  'POST /households/h1/tasks/t1/complete': { id: 'c1' },
  'POST /households/h1/completions/c1/undo': { id: 'c1' },
}
const panel = async (title: string) => (await screen.findByRole('heading', { name: title })).closest('section')!

it('separates own, open and other tasks', async () => {
  renderApp(<App />, { routes })
  expect(within(await panel('Du bist dran')).getByText('Bad putzen')).toBeTruthy()
  expect(within(await panel('Für alle offen')).getByText('Altglas')).toBeTruthy()
  const others = await panel('Andere Aufgaben')
  expect(within(others).getByText('Flur wischen')).toBeTruthy()
  expect(within(others).getByText(/Ben/)).toBeTruthy()
  expect(screen.queryByText('Neue Aufgabe')).toBeNull() // admins only
})

it('completes with one tap and offers undo', async () => {
  const { requests } = renderApp(<App />, { routes })
  await userEvent.click(await screen.findByRole('button', { name: 'Erledigt: Bad putzen' }))
  await userEvent.click(await screen.findByRole('button', { name: 'Rückgängig' }))
  await waitFor(() => expect(requests.map((r) => r.route)).toContain('POST /households/h1/completions/c1/undo'))
})

it('confirms and offers undo even if the card is gone before the answer arrives', async () => {
  let answer = (_completion: unknown) => {}
  const pending = new Promise((resolve) => { answer = resolve })
  const { requests } = renderApp(<App />, { routes: { ...routes, 'POST /households/h1/tasks/t1/complete': pending } })
  await userEvent.click(await screen.findByRole('button', { name: 'Erledigt: Bad putzen' }))
  await userEvent.click(screen.getByRole('link', { name: 'Mehr' }))
  expect(screen.queryByRole('button', { name: 'Erledigt: Bad putzen' })).toBeNull()
  answer(routes['POST /households/h1/tasks/t1/complete'])
  await userEvent.click(await screen.findByRole('button', { name: 'Rückgängig' }))
  await waitFor(() => expect(requests.map((r) => r.route)).toContain('POST /households/h1/completions/c1/undo'))
})
