import { unwrap } from '@roomies/api'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useEffect } from 'react'
import type { PushStatus } from '../adapters'
import { useCore } from '../context'
import { queryKeys } from '../queryKeys'
import type { NotificationPreferences, NotificationType } from '../types'

export const NOTIFICATION_TYPES: NotificationType[] = ['task_due', 'task_overdue', 'task_taken_over', 'voucher_redeemed', 'voucher_fulfilled']

/** Whether this device receives notifications. `unavailable`: the server is not set up for it. */
export function usePushStatus() {
  const { api, push } = useCore()
  return useQuery({
    queryKey: queryKeys.pushStatus,
    queryFn: async (): Promise<{ status: PushStatus | 'unavailable'; publicKey: string | null }> => {
      const { publicKey } = await unwrap(api.GET('/api/v1/push/config'))
      if (!publicKey) return { status: 'unavailable', publicKey }
      return { status: push ? await push.status() : 'unsupported', publicKey }
    },
  })
}

/** Switches notifications on this device on or off. */
export function useTogglePush() {
  const { api, push } = useCore()
  const client = useQueryClient()
  return useMutation({
    mutationFn: async ({ enabled, publicKey }: { enabled: boolean; publicKey: string }) => {
      if (!push) return
      if (enabled) {
        const subscription = await push.subscribe(publicKey)
        if (subscription) await unwrap(api.POST('/api/v1/push/subscriptions', { body: subscription }))
      } else {
        const subscription = await push.current()
        if (subscription) await unwrap(api.DELETE('/api/v1/push/subscriptions', { body: { endpoint: subscription.endpoint } }))
        await push.unsubscribe()
      }
    },
    onSettled: () => client.invalidateQueries({ queryKey: queryKeys.pushStatus }),
  })
}

/** Registers the device again on every start: browsers may replace subscriptions at any time. */
export function usePushSync(): void {
  const { api, push } = useCore()
  useEffect(() => {
    void push?.current()
      .then((body) => body && unwrap(api.POST('/api/v1/push/subscriptions', { body })))
      .catch(() => undefined) // the next start tries again
  }, [api, push])
}

export function useNotificationPreferences() {
  const { api } = useCore()
  return useQuery({ queryKey: queryKeys.notificationPreferences, queryFn: () => unwrap(api.GET('/api/v1/push/preferences')) })
}

export function useSetNotification() {
  const { api } = useCore()
  const client = useQueryClient()
  const queryKey = queryKeys.notificationPreferences
  return useMutation({
    mutationFn: ({ type, enabled }: { type: NotificationType; enabled: boolean }) => {
      const disabled = client.getQueryData<NotificationPreferences>(queryKey)?.disabled ?? []
      const others = disabled.filter((t) => t !== type)
      return unwrap(api.PUT('/api/v1/push/preferences', { body: { disabled: enabled ? others : [...others, type] } }))
    },
    onSuccess: (preferences) => client.setQueryData(queryKey, preferences),
  })
}
