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
