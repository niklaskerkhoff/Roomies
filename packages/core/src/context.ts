import type { ApiClient } from '@roomies/api'
import { createContext, createElement, useContext, useState, type ReactNode } from 'react'
import { systemClock, type ClockAdapter, type PushAdapter, type StorageAdapter } from './adapters'
import { createPreferences, type PreferencesStore } from './preferences'

export interface CoreServices {
  api: ApiClient
  storage: StorageAdapter
  clock: ClockAdapter
  /** Missing on platforms without notifications. */
  push?: PushAdapter
  /** WebSocket URL for the events of a household; without it there are no live updates. */
  realtimeUrl?: (householdId: string) => string
}

interface CoreContextValue extends CoreServices {
  preferences: PreferencesStore
}

const CoreContext = createContext<CoreContextValue | null>(null)

/** Injects the platform specific services into all core hooks. */
export function CoreProvider({ services, children }: { services: Omit<CoreServices, 'clock'> & { clock?: ClockAdapter }; children: ReactNode }) {
  const [value] = useState<CoreContextValue>(() => ({
    clock: systemClock,
    ...services,
    preferences: createPreferences(services.storage),
  }))
  return createElement(CoreContext.Provider, { value }, children)
}

export function useCore(): CoreContextValue {
  const value = useContext(CoreContext)
  if (!value) throw new Error('CoreProvider is missing')
  return value
}
