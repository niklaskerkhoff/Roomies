import { defaultLanguage } from '@roomies/i18n'

const day = new Intl.DateTimeFormat(defaultLanguage, { day: 'numeric', month: 'short', timeZone: 'UTC' })
const dateTime = new Intl.DateTimeFormat(defaultLanguage, { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' })

/** Formats a calendar day such as 2026-03-02, independent of the device timezone. */
export const formatDay = (isoDay: string): string => day.format(new Date(isoDay))

/** Formats an instant in the device timezone. */
export const formatDateTime = (iso: string): string => dateTime.format(new Date(iso))
