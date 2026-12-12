import type { StorageAdapter } from '@roomies/core'

/** localStorage that tolerates being blocked (private mode, strict cookie settings). */
export const webStorage: StorageAdapter = {
  getItem(key) {
    try {
      return localStorage.getItem(key)
    } catch {
      return null
    }
  },
  setItem(key, value) {
    try {
      localStorage.setItem(key, value)
    } catch {
      // not persisted, the app still works for this session
    }
  },
  removeItem(key) {
    try {
      localStorage.removeItem(key)
    } catch {
      // see setItem
    }
  },
}
