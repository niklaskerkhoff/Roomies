import { ApiError, unwrap } from '@roomies/api'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useCore } from '../context'
import { queryKeys } from '../queryKeys'
import type { LoginRequest, Me, RegisterRequest } from '../types'

/** The signed-in user, or null without a session. */
export function useMe() {
  const { api } = useCore()
  return useQuery({
    queryKey: queryKeys.me,
    queryFn: async (): Promise<Me | null> => {
      try {
        return await unwrap(api.GET('/api/v1/me'))
      } catch (error) {
        if (error instanceof ApiError && error.status === 401) return null
        throw error
      }
    },
  })
}

export function useLogin() {
  const { api } = useCore()
  const client = useQueryClient()
  return useMutation({
    mutationFn: (body: LoginRequest) => unwrap(api.POST('/api/v1/auth/login', { body })),
    onSuccess: () => client.invalidateQueries({ queryKey: queryKeys.me }),
  })
}

export function useRegister() {
  const { api } = useCore()
  const client = useQueryClient()
  return useMutation({
    mutationFn: (body: RegisterRequest) => unwrap(api.POST('/api/v1/auth/register', { body })),
    onSuccess: () => client.invalidateQueries({ queryKey: queryKeys.me }),
  })
}

/** Forgets everything about the user who was signed in on this device. */
export function useForgetSession(): () => void {
  const { preferences } = useCore()
  const client = useQueryClient()
  return () => {
    preferences.getState().setHouseholdId(null)
    client.setQueryData(queryKeys.me, null)
    client.removeQueries({ predicate: (query) => query.queryKey[0] !== queryKeys.me[0] && query.queryKey[0] !== queryKeys.config[0] })
  }
}

export function useLogout() {
  const { api, push } = useCore()
  const forget = useForgetSession()
  return useMutation({
    mutationFn: async () => {
      // The next person on this device must not get notifications for this one.
      try {
        const device = await push?.current()
        if (device) await unwrap(api.DELETE('/api/v1/push/subscriptions', { body: { endpoint: device.endpoint } }))
        await push?.unsubscribe()
      } catch {
        // never keep anyone from logging out
      }
      await unwrap(api.POST('/api/v1/auth/logout'))
    },
    onSuccess: forget,
  })
}

export function useUpdateMe() {
  const { api } = useCore()
  const client = useQueryClient()
  return useMutation({
    mutationFn: (displayName: string) => unwrap(api.PATCH('/api/v1/me', { body: { displayName } })),
    onSuccess: () => client.invalidateQueries(),
  })
}
