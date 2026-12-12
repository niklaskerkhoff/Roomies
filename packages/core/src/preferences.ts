import { createStore, type StoreApi } from 'zustand/vanilla'
import { createJSONStorage, persist } from 'zustand/middleware'
import type { StorageAdapter } from './adapters'

/** Client state that survives a restart. */
export interface Preferences {
  /** The household the user looked at last. */
  householdId: string | null
  setHouseholdId(id: string | null): void
}

export type PreferencesStore = StoreApi<Preferences>

export function createPreferences(storage: StorageAdapter): PreferencesStore {
  return createStore<Preferences>()(
    persist(
      (set) => ({
        householdId: null,
        setHouseholdId: (householdId) => set({ householdId }),
      }),
      {
        name: 'roomies.preferences',
        storage: createJSONStorage(() => storage),
        partialize: ({ householdId }) => ({ householdId }) as Preferences,
      },
    ),
  )
}
