import { NOTIFICATION_TYPES, useNotificationPreferences, usePushStatus, useSetNotification, useTogglePush } from '@roomies/core'
import { useTranslation } from 'react-i18next'
import { Checkbox, ErrorNote, Panel, QueryView } from '../ui'

/** Switch for this device, and one per type that applies to all devices of the user. */
export function NotificationsPanel() {
  const { t } = useTranslation()
  const push = usePushStatus()
  const toggle = useTogglePush()
  const preferences = useNotificationPreferences()
  const set = useSetNotification()
  return (
    <Panel title={t('notifications.title')}>
      <QueryView query={push}>
        {({ status, publicKey }) => (status === 'on' || status === 'off') && publicKey ? (
          <Checkbox label={t('notifications.device')} checked={toggle.isPending ? toggle.variables.enabled : status === 'on'} disabled={toggle.isPending}
            onChange={(e) => toggle.mutate({ enabled: e.target.checked, publicKey })} />
        ) : <p>{t(`notifications.status.${status}`)}</p>}
      </QueryView>
      <ErrorNote error={toggle.error} />
      {push.data?.status === 'on' && preferences.data && (
        <fieldset disabled={set.isPending}>
          <legend>{t('notifications.types')}</legend>
          {NOTIFICATION_TYPES.map((type) => (
            <Checkbox key={type} label={t(`notifications.type.${type}`)} checked={!preferences.data.disabled.includes(type)}
              onChange={(e) => set.mutate({ type, enabled: e.target.checked })} />
          ))}
        </fieldset>
      )}
      <ErrorNote error={preferences.error ?? set.error} />
    </Panel>
  )
}
