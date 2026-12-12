import type { DeviceSubscription, PushAdapter } from '@roomies/core'

const supported = () => 'serviceWorker' in navigator && 'PushManager' in window && 'Notification' in window

async function getSubscription(): Promise<PushSubscription | null> {
  if (!supported()) return null
  const registration = await navigator.serviceWorker.getRegistration()
  return (await registration?.pushManager.getSubscription()) ?? null
}

function toDevice(subscription: PushSubscription): DeviceSubscription | null {
  const { endpoint, keys } = subscription.toJSON()
  return endpoint && keys?.p256dh && keys.auth ? { kind: 'webpush', endpoint, keys: { p256dh: keys.p256dh, auth: keys.auth } } : null
}

/** Web Push through the service worker. There is none in development, see README. */
export const webPush: PushAdapter = {
  async status() {
    if (!supported() || !(await navigator.serviceWorker.getRegistration())) return 'unsupported'
    if (Notification.permission === 'denied') return 'denied'
    return (await getSubscription()) ? 'on' : 'off'
  },
  async subscribe(publicKey) {
    if ((await Notification.requestPermission()) !== 'granted') return null
    const { pushManager } = await navigator.serviceWorker.ready
    const options = { userVisibleOnly: true, applicationServerKey: publicKey }
    try {
      return toDevice(await pushManager.subscribe(options))
    } catch {
      // Happens if the server got new VAPID keys: start over.
      await (await pushManager.getSubscription())?.unsubscribe()
      return toDevice(await pushManager.subscribe(options))
    }
  },
  async current() {
    const subscription = await getSubscription()
    return subscription && toDevice(subscription)
  },
  async unsubscribe() {
    await (await getSubscription())?.unsubscribe()
  },
}
