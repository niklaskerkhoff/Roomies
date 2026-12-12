import { onlineManager } from '@tanstack/react-query'
import { useSyncExternalStore } from 'react'

/** Whether the device has a connection. Requests wait until it has one again. */
export function useOnline(): boolean {
  return useSyncExternalStore((onChange) => onlineManager.subscribe(onChange), () => onlineManager.isOnline())
}
