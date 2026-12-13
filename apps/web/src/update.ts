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
export function watchUpdates(
  registerSW: (options: RegisterSWOptions) => (reload?: boolean) => Promise<void>,
  reload = () => window.location.reload(),
): void {
  const update = registerSW({
    immediate: true,
    onNeedRefresh: () => {
      let agreed = false
      navigator.serviceWorker.addEventListener('controllerchange', () => {
        if (agreed) reload()
        else useUpdate.setState({ apply: reload }) // the user agreed in another tab
      }, { once: true })
      useUpdate.setState({
        apply: () => {
          agreed = true
          void update()
        },
      })
    },
    // The library would reload tabs where nobody agreed, but not a page from the very first visit.
    onNeedReload: () => undefined,
    onRegisteredSW: (_url, registration) => {
      // An installed app can stay open for weeks without any navigation.
      document.addEventListener('visibilitychange', () => {
        if (document.visibilityState === 'visible') void registration?.update().catch(() => undefined)
      })
    },
  })
}
