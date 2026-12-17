import { buildScene, type SceneModel } from '@roomies/scene'
import { useMemo } from 'react'
import { householdSceneInput } from '../logic/scene'
import { useHousehold } from './household'
import { useRooms } from './rooms'
import { useNow } from './time'

/** The flat with everyone in it. */
export function useHouseholdScene(): SceneModel | undefined {
  const household = useHousehold().data
  const rooms = useRooms().data?.rooms
  const now = useNow()
  return useMemo(
    () => household && rooms && buildScene(householdSceneInput(household.members, rooms, now)),
    [household, rooms, now],
  )
}

/** Only one room with everyone who is in it at the moment. */
export function useRoomScene(roomId: string): SceneModel | undefined {
  const scene = useHouseholdScene()
  return useMemo(() => scene && { tiles: scene.tiles.filter((t) => t.id === roomId) }, [scene, roomId])
}
