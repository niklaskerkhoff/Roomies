import type { Task } from '../types'
import { daysBetween } from './days'

export type Urgency = 'overdue' | 'today' | 'soon' | 'later'

/** Days before the due day from which a task counts as `soon`. */
export const SOON_DAYS = 2

/** A translation key below `due.` with its parameters. Platforms translate it with i18next. */
export interface DueText {
  key: 'due.overdue' | 'due.today' | 'due.tomorrow' | 'due.inDays' | 'due.oneOff' | 'due.paused'
  count: number
}

export function urgency(task: Pick<Task, 'dueDate'>, today: string): Urgency {
  if (!task.dueDate) return 'later'
  const days = daysBetween(today, task.dueDate)
  if (days < 0) return 'overdue'
  if (days === 0) return 'today'
  return days <= SOON_DAYS ? 'soon' : 'later'
}

export function formatDue(task: Pick<Task, 'dueDate' | 'kind' | 'active'>, today: string): DueText {
  if (!task.active) return { key: 'due.paused', count: 0 }
  if (!task.dueDate) return { key: 'due.oneOff', count: 0 }
  const days = daysBetween(today, task.dueDate)
  if (days < 0) return { key: 'due.overdue', count: -days }
  if (days === 0) return { key: 'due.today', count: 0 }
  if (days === 1) return { key: 'due.tomorrow', count: 1 }
  return { key: 'due.inDays', count: days }
}

/** Orders by due date; tasks without one come last, ties are ordered by title. */
export function compareDue(a: Task, b: Task): number {
  return (a.dueDate ?? '9999').localeCompare(b.dueDate ?? '9999') || a.title.localeCompare(b.title)
}

export function groupTasksByUrgency(tasks: Task[], today: string): Record<Urgency, Task[]> {
  const groups: Record<Urgency, Task[]> = { overdue: [], today: [], soon: [], later: [] }
  for (const task of [...tasks].sort(compareDue)) groups[urgency(task, today)].push(task)
  return groups
}

export interface TaskLists {
  /** Recurring tasks where it is the member's turn. */
  mine: Task[]
  /** One-off tasks that anybody can do. */
  open: Task[]
  /** Recurring tasks of others (or of nobody, if everybody is away). */
  others: Task[]
}

export function splitTasks(tasks: Task[], memberId: string): TaskLists {
  const active = tasks.filter((t) => t.active).sort(compareDue)
  return {
    mine: active.filter((t) => t.nextAssigneeId === memberId),
    open: active.filter((t) => t.kind === 'one_off'),
    others: active.filter((t) => t.kind === 'recurring' && t.nextAssigneeId !== memberId),
  }
}
