import type { RegisterSWOptions } from 'vite-plugin-pwa/types'
import { create } from 'zustand'

interface UpdateState {
  /** Loads the new version. Null while there is none. */
  apply: (() => void) | null
}

export const useUpdate = create<UpdateState>()(() => ({ apply: null }))

/**
 * Registers the service worker. A new version waits until the user agrees, because the
 * reload would discard whatever is in a form.
 */
export function watchUpdates(registerSW: (options: RegisterSWOptions) => (reload?: boolean) => Promise<void>): void {
  const update = registerSW({
    immediate: true,
    onNeedRefresh: () => useUpdate.setState({ apply: () => void update(true) }),
    onRegisteredSW: (_url, registration) => {
      // An installed app can stay open for weeks without any navigation.
      document.addEventListener('visibilitychange', () => {
        if (document.visibilityState === 'visible') void registration?.update().catch(() => undefined)
      })
    },
  })
}
