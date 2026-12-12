import type { PushSubscription } from './types'


/** Persistent key-value storage. Web: localStorage, React Native: AsyncStorage/SecureStore. */
export interface StorageAdapter {
  getItem(key: string): string | null | Promise<string | null>
  setItem(key: string, value: string): void | Promise<void>
  removeItem(key: string): void | Promise<void>
}

/** Source of the current time, replaceable in tests. */
export interface ClockAdapter {
  now(): Date
}

export const systemClock: ClockAdapter = { now: () => new Date() }

/** Keys of a device at its push service, sent to the server. */
export type DeviceSubscription = PushSubscription

/**
 * - `unsupported`: this device cannot receive notifications (yet)
 * - `denied`: the user blocked them in the system settings
 */
export type PushStatus = 'unsupported' | 'denied' | 'off' | 'on'

/** Push notifications. Web: Push API with a service worker, React Native: Expo notifications. */
export interface PushAdapter {
  status(): Promise<PushStatus>
  /** Asks for permission if necessary and returns the subscription, or null if it was refused. */
  subscribe(publicKey: string): Promise<DeviceSubscription | null>
  /** The subscription of this device without asking for anything. */
  current(): Promise<DeviceSubscription | null>
  unsubscribe(): Promise<void>
}
