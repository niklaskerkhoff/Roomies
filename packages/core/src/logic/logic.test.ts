import { describe, expect, it } from 'vitest'
import type { Member, Room, Task } from '../types'
import { addDays, dayIn, daysBetween } from './days'
import { cleanliness, dirtStage, flatDirt, roomDirtLevel, roomStatuses, taskDirt } from './dirt'
import { CLEANING_MS, householdSceneInput } from './scene'
import { formatDue, groupTasksByUrgency, splitTasks, urgency } from './tasks'

const NOW = new Date('2026-03-15T12:00:00Z')
const TODAY = '2026-03-15'
const daysAgo = (days: number) => new Date(NOW.getTime() - days * 86_400_000).toISOString()

let id = 0
function task(patch: Partial<Task> = {}): Task {
  return {
    id: `t${++id}`, roomId: 'kitchen', title: 'Task', description: '', kind: 'recurring', intervalDays: 10, effortWeight: 1,
    points: 0, pointsDeadlineHours: null, pointsDeadlineAt: null, active: true, participantIds: [], createdAt: daysAgo(100), lastCompletedAt: daysAgo(0),
    lastCompletedBy: null, dueDate: null, overdue: false, nextAssigneeId: null, balances: [], ...patch,
  }
}

describe('days', () => {
  it('uses the household timezone for day boundaries', () => {
    const lateEvening = new Date('2026-07-01T22:30:00Z')
    expect(dayIn(lateEvening, 'Europe/Berlin')).toBe('2026-07-02')
    expect(dayIn(lateEvening, 'America/New_York')).toBe('2026-07-01')
  })

  it('counts calendar days across daylight saving changes', () => {
    expect(daysBetween('2026-03-28', '2026-03-30')).toBe(2)
    expect(daysBetween('2026-03-02', '2026-02-27')).toBe(-3)
    expect(addDays('2026-02-27', 3)).toBe('2026-03-02')
  })
})

describe('dirt', () => {
  it.each([
    ['just cleaned', 0, 0],
    ['half way', 5, 0.5],
    ['due', 10, 1],
    ['overdue', 15, 1.5],
    ['capped', 90, 2],
    ['completed in the future (clock skew)', -1, 0],
  ])('task: %s', (_, days, expected) => {
    expect(taskDirt(task({ lastCompletedAt: daysAgo(days) }), NOW)).toBeCloseTo(expected)
  })

  it('starts counting when the task was created', () => {
    expect(taskDirt(task({ lastCompletedAt: null, createdAt: daysAgo(5) }), NOW)).toBeCloseTo(0.5)
  })

  it('weights tasks by effort', () => {
    const tasks = [task({ effortWeight: 3, lastCompletedAt: daysAgo(10) }), task({ effortWeight: 1, lastCompletedAt: daysAgo(20) })]
    expect(roomDirtLevel(tasks, NOW)).toBeCloseTo((3 * 1 + 1 * 2) / 4)
  })

  it('ignores one-off and paused tasks', () => {
    const dirty = { lastCompletedAt: daysAgo(20) }
    expect(roomDirtLevel([task({ ...dirty, kind: 'one_off', intervalDays: null }), task({ ...dirty, active: false })], NOW)).toBe(0)
    expect(roomDirtLevel([], NOW)).toBe(0)
  })

  it.each([[0, 0], [0.249, 0], [0.25, 1], [0.999, 1], [1, 2], [1.499, 2], [1.5, 3], [2, 3]])('dirt %f is stage %i', (dirt, stage) => {
    expect(dirtStage(dirt)).toBe(stage)
  })

  it('derives rooms and the flat score', () => {
    const rooms = [{ id: 'kitchen' }, { id: 'bath' }, { id: 'empty' }] as Room[]
    const tasks = [
      task({ lastCompletedAt: daysAgo(20), effortWeight: 1 }),
      task({ roomId: 'bath', lastCompletedAt: daysAgo(0), effortWeight: 3 }),
      task({ roomId: null, lastCompletedAt: daysAgo(20) }),
    ]
    const statuses = roomStatuses(rooms, tasks, NOW)
    expect(statuses.map((s) => s.stage)).toEqual([3, 0, 0])
    expect(flatDirt(statuses, NOW)).toBeCloseTo(0.5)
    expect(cleanliness(0.5)).toBe(75)
    expect(cleanliness(2)).toBe(0)
  })
})

describe('tasks', () => {
  it.each([
    ['2026-03-12', 'overdue', 'due.overdue', 3],
    ['2026-03-15', 'today', 'due.today', 0],
    ['2026-03-16', 'soon', 'due.tomorrow', 1],
    ['2026-03-17', 'soon', 'due.inDays', 2],
    ['2026-03-18', 'later', 'due.inDays', 3],
  ])('due %s is %s', (dueDate, group, key, count) => {
    expect(urgency({ dueDate }, TODAY)).toBe(group)
    expect(formatDue(task({ dueDate }), TODAY)).toEqual({ key, count })
  })

  it('describes tasks without a due date', () => {
    expect(formatDue(task({ kind: 'one_off' }), TODAY).key).toBe('due.oneOff')
    expect(formatDue(task({ active: false }), TODAY).key).toBe('due.paused')
  })

  it('groups by urgency, earliest first', () => {
    const tasks = ['2026-03-13', '2026-03-10', '2026-03-15', '2026-04-01'].map((dueDate) => task({ dueDate }))
    const groups = groupTasksByUrgency(tasks, TODAY)
    expect(groups.overdue.map((t) => t.dueDate)).toEqual(['2026-03-10', '2026-03-13'])
    expect([groups.today.length, groups.soon.length, groups.later.length]).toEqual([1, 0, 1])
  })

  it('splits by responsibility and hides paused tasks', () => {
    const mine = task({ nextAssigneeId: 'me', dueDate: '2026-03-20' })
    const mineFirst = task({ nextAssigneeId: 'me', dueDate: '2026-03-16' })
    const others = task({ nextAssigneeId: 'you', dueDate: '2026-03-16' })
    const nobody = task({ dueDate: '2026-03-17' })
    const open = task({ kind: 'one_off' })
    const lists = splitTasks([mine, open, nobody, others, mineFirst, task({ active: false })], 'me')
    expect(lists).toEqual({ mine: [mineFirst, mine], open: [open], others: [others, nobody] })
  })
})

describe('householdSceneInput', () => {
  const member = (memberId: string, patch: Partial<Member> = {}): Member => ({
    id: memberId, userId: memberId, displayName: memberId, role: 'member', joinedAt: TODAY, leftAt: null, active: true, character: null, absence: null, ...patch,
  })

  it('maps active members and recently cleaned rooms', () => {
    const rooms: Room[] = [{ id: 'kitchen', name: 'Küche', template: 'kitchen', sortOrder: 0 }]
    const minutesAgo = (minutes: number) => new Date(NOW.getTime() - minutes * 60_000).toISOString()
    const tasks = [
      task({ lastCompletedBy: 'a', lastCompletedAt: minutesAgo(5) }),
      task({ lastCompletedBy: 'b', lastCompletedAt: minutesAgo(CLEANING_MS / 60_000) }),
    ]
    const members = [
      member('a'), member('b', { absence: { id: 'x', memberId: 'b', startDate: TODAY, endDate: '2026-03-20', note: '' } }), member('gone', { active: false }),
    ]
    const input = householdSceneInput(members, roomStatuses(rooms, tasks, NOW), NOW)
    expect(input.rooms).toEqual([{ id: 'kitchen', name: 'Küche', template: 'kitchen', stage: 0, cleanedBy: ['a'] }])
    expect(input.members).toEqual([
      { id: 'a', name: 'a', character: null, absence: null },
      { id: 'b', name: 'b', character: null, absence: { returnsOn: '2026-03-20' } },
    ])
  })
})
