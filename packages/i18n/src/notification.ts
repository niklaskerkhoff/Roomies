import type { i18n } from 'i18next'

/** Content of a push message, see `Notification` in backend/internal/notify. */
export interface NotificationMessage {
  type: string
  params: Record<string, string>
  url: string
  tag: string
  /** Number of own tasks that are due or overdue, if the message is about one. */
  dueTasks?: number
}

/** Translates a push message; unknown types of newer servers get a neutral text. */
export function notificationText({ t, exists }: i18n, { type, params }: NotificationMessage): { title: string; body: string } {
  const key = exists(`push.${type}.title`) ? type : 'other'
  const options = { ...params, count: Number(params.count ?? 0) }
  return { title: t(`push.${key}.title`, options), body: t(`push.${key}.body`, options) }
}
