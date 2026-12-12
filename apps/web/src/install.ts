import { create } from 'zustand'
import { webStorage } from './adapters/storage'

// Not standardized and therefore missing in the DOM types.
interface BeforeInstallPromptEvent extends Event {
  prompt(): Promise<void>
  userChoice: Promise<{ outcome: 'accepted' | 'dismissed' }>
}

const DISMISSED = 'roomies.installDismissed'

interface InstallState {
  /** How the app can be installed here: with a button, manually on iOS, or not at all (or already done). */
  mode: 'prompt' | 'ios' | null
  install(): Promise<void>
  dismiss(): void
}

let deferred: BeforeInstallPromptEvent | undefined

const isStandalone = () => matchMedia('(display-mode: standalone)').matches || ('standalone' in navigator && navigator.standalone === true)
// iPads pretend to be Macs but have a touch screen.
const isIos = () => /iPhone|iPad|iPod/.test(navigator.userAgent) || (navigator.userAgent.includes('Macintosh') && navigator.maxTouchPoints > 1)

export const useInstall = create<InstallState>()((set) => ({
  mode: null,
  async install() {
    await deferred?.prompt()
    await deferred?.userChoice
    deferred = undefined // can be used only once
    set({ mode: null })
  },
  dismiss() {
    webStorage.setItem(DISMISSED, '1')
    set({ mode: null })
  },
}))

/** Starts listening for the install prompt of the browser. Must run before it fires. */
export function watchInstallPrompt(): void {
  if (isStandalone() || webStorage.getItem(DISMISSED)) return
  if (isIos()) useInstall.setState({ mode: 'ios' })
  window.addEventListener('beforeinstallprompt', (event) => {
    event.preventDefault()
    deferred = event as BeforeInstallPromptEvent
    useInstall.setState({ mode: 'prompt' })
  })
  window.addEventListener('appinstalled', () => useInstall.setState({ mode: null }))
}
