import type { SceneInput } from '@roomies/scene'
import type { Member } from '../types'
import type { RoomStatus } from './dirt'

/** Members are shown cleaning for this long after they completed a task. */
export const CLEANING_MS = 30 * 60_000
const ROOM_CHANGE_MS = 60 * 60_000

/** Translates household data into what the scene needs to know. */
export function householdSceneInput(members: Member[], rooms: RoomStatus[], now: Date): SceneInput {
  return {
    slot: Math.floor(now.getTime() / ROOM_CHANGE_MS),
    members: members.filter((m) => m.active).map((m) => ({
      id: m.id,
      name: m.displayName,
      character: m.character,
      absence: m.absence && { returnsOn: m.absence.endDate },
    })),
    rooms: rooms.map(({ room, tasks, stage }) => ({
      id: room.id,
      name: room.name,
      template: room.template,
      stage,
      cleanedBy: tasks.flatMap((t) =>
        t.lastCompletedBy && t.lastCompletedAt && now.getTime() - Date.parse(t.lastCompletedAt) < CLEANING_MS ? [t.lastCompletedBy] : []),
    })),
  }
}
