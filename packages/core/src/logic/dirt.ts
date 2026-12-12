import type { Room, Task } from '../types'

const MS_PER_DAY = 86_400_000

/** 0 sparkling, 1 normal, 2 dusty, 3 neglected */
export type DirtStage = 0 | 1 | 2 | 3

/** Upper (exclusive) dirt limits of the stages 0, 1 and 2. */
export const DIRT_STAGE_LIMITS = [0.25, 1, 1.5] as const

/** Progress is capped, so that one forgotten task does not dominate a room forever. */
export const MAX_DIRT = 2

type DirtTask = Pick<Task, 'kind' | 'active' | 'intervalDays' | 'effortWeight' | 'createdAt' | 'lastCompletedAt'>

const countsForDirt = (task: DirtTask) => task.kind === 'recurring' && task.active && !!task.intervalDays

/** 0 just cleaned, 1 due, 2 (the maximum) at least one interval overdue. */
export function taskDirt(task: DirtTask, now: Date): number {
  const since = Date.parse(task.lastCompletedAt ?? task.createdAt)
  const progress = (now.getTime() - since) / ((task.intervalDays ?? 1) * MS_PER_DAY)
  return Math.min(Math.max(progress, 0), MAX_DIRT)
}

/** Mean dirt of the recurring tasks weighted by effort; 0 without such tasks. */
export function roomDirtLevel(tasks: DirtTask[], now: Date): number {
  let dirt = 0
  let weight = 0
  for (const task of tasks.filter(countsForDirt)) {
    dirt += task.effortWeight * taskDirt(task, now)
    weight += task.effortWeight
  }
  return weight === 0 ? 0 : dirt / weight
}

export function dirtStage(dirt: number): DirtStage {
  const stage = DIRT_STAGE_LIMITS.findIndex((limit) => dirt < limit)
  return (stage === -1 ? 3 : stage) as DirtStage
}

/** Cleanliness in percent: 100 is spotless, 50 means everything is just due. */
export function cleanliness(dirt: number): number {
  return Math.round(100 * (1 - dirt / MAX_DIRT))
}

export interface RoomStatus {
  room: Room
  tasks: Task[]
  dirt: number
  stage: DirtStage
}

export function roomStatuses(rooms: Room[], tasks: Task[], now: Date): RoomStatus[] {
  return rooms.map((room) => {
    const own = tasks.filter((t) => t.roomId === room.id)
    const dirt = roomDirtLevel(own, now)
    return { room, tasks: own, dirt, stage: dirtStage(dirt) }
  })
}

/** Mean dirt over all rooms, weighted by the effort of their tasks. */
export function flatDirt(rooms: RoomStatus[], now: Date): number {
  return roomDirtLevel(rooms.flatMap((r) => r.tasks), now)
}
