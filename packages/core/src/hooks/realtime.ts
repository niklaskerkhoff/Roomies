import { useQueryClient } from '@tanstack/react-query'
import { useEffect } from 'react'
import { useCore } from '../context'
import { queryKeys } from '../queryKeys'
import { connectRealtime } from '../realtime/client'
import { staleKeys } from '../realtime/events'
import { useHouseholdId } from './household'

/** Keeps all cached data of the current household up to date while mounted. */
export function useRealtime(): void {
  const { realtimeUrl } = useCore()
  const client = useQueryClient()
  const hid = useHouseholdId()
  useEffect(() => {
    if (!realtimeUrl) return
    return connectRealtime({
      url: realtimeUrl(hid),
      onMessage: (message) => staleKeys(message).forEach((queryKey) => void client.invalidateQueries({ queryKey })),
      onReconnect: () => void client.invalidateQueries({ queryKey: queryKeys.household(hid) }),
    })
  }, [realtimeUrl, client, hid])
}
