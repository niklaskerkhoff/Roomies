import { createInstance, type i18n } from 'i18next'
import de from './de.json'

export const resources = { de: { translation: de } } as const
export const defaultLanguage = 'de'

/** Creates an initialised i18next instance. Platform bindings (react-i18next) are passed as plugins. */
export function createI18n(configure: (instance: i18n) => i18n = (i) => i): i18n {
  const instance = configure(createInstance())
  void instance.init({
    resources,
    lng: defaultLanguage,
    fallbackLng: defaultLanguage,
    interpolation: { escapeValue: false },
    initAsync: false,
  })
  return instance
}

export * from './notification'
