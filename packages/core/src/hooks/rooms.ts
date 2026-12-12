import { unwrap } from '@roomies/api'
import { useMemo } from 'react'
import { flatDirt, roomStatuses } from '../logic/dirt'
import type { Room, RoomCreate, RoomPatch } from '../types'
import { useHousehold } from './household'
import { useHouseholdMutation } from './mutation'
import { useTasks } from './tasks'
import { useNow } from './time'

/** Rooms with their tasks and dirt, plus the dirt of the whole flat. */
export function useRooms() {
  const household = useHousehold()
  const tasks = useTasks()
  const now = useNow()
  const data = useMemo(() => {
    if (!household.data || !tasks.data) return undefined
    const rooms = roomStatuses(household.data.rooms, tasks.data, now)
    return { rooms, dirt: flatDirt(rooms, now) }
  }, [household.data, tasks.data, now])
  return {
    data,
    error: household.error ?? tasks.error,
    isPending: household.isPending || tasks.isPending,
    refetch: () => Promise.all([household.refetch(), tasks.refetch()]),
  }
}

export function useCreateRoom() {
  return useHouseholdMutation((api, hid, body: RoomCreate) =>
    unwrap(api.POST('/api/v1/households/{hid}/rooms', { params: { path: { hid } }, body })))
}

export function useUpdateRoom() {
  return useHouseholdMutation((api, hid, { id, ...body }: RoomPatch & { id: string }) =>
    unwrap(api.PATCH('/api/v1/households/{hid}/rooms/{rid}', { params: { path: { hid, rid: id } }, body })))
}

/** Saves a new order of all rooms. */
export function useReorderRooms() {
  return useHouseholdMutation((api, hid, rooms: Room[]) =>
    Promise.all(rooms.map((room, sortOrder) =>
      unwrap(api.PATCH('/api/v1/households/{hid}/rooms/{rid}', { params: { path: { hid, rid: room.id } }, body: { sortOrder } })))))
}

export function useDeleteRoom() {
  return useHouseholdMutation((api, hid, id: string) =>
    unwrap(api.DELETE('/api/v1/households/{hid}/rooms/{rid}', { params: { path: { hid, rid: id } } })))
}
