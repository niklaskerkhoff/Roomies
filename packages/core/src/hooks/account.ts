import { unwrap } from '@roomies/api'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useCore } from '../context'
import { queryKeys } from '../queryKeys'
import type { EmailChange, PasswordChange } from '../types'
import { useForgetSession } from './session'

/** What the login screens need to know about this instance. */
export function usePublicConfig() {
  const { api } = useCore()
  return useQuery({ queryKey: queryKeys.config, queryFn: () => unwrap(api.GET('/api/v1/config')) })
}

export function useChangePassword() {
  const { api } = useCore()
  const client = useQueryClient()
  return useMutation({
    mutationFn: (body: PasswordChange) => unwrap(api.POST('/api/v1/me/password', { body })),
    onSuccess: () => client.invalidateQueries({ queryKey: queryKeys.devices }), // the others are signed out
  })
}

export function useChangeEmail() {
  const { api } = useCore()
  const client = useQueryClient()
  return useMutation({
    mutationFn: (body: EmailChange) => unwrap(api.POST('/api/v1/me/email', { body })),
    onSuccess: () => client.invalidateQueries({ queryKey: queryKeys.me }),
  })
}

export function useDeleteAccount() {
  const { api, push } = useCore()
  const forget = useForgetSession()
  return useMutation({
    mutationFn: (currentPassword: string) => unwrap(api.POST('/api/v1/me/delete', { body: { currentPassword } })),
    onSuccess: async () => {
      await push?.unsubscribe().catch(() => undefined)
      forget()
    },
  })
}

/** Devices on which the user is signed in, this one first. */
export function useDevices() {
  const { api } = useCore()
  return useQuery({ queryKey: queryKeys.devices, queryFn: () => unwrap(api.GET('/api/v1/me/sessions')) })
}

/** Signs out on the device with the given id, or on all other devices without one. */
export function useRevokeDevice() {
  const { api } = useCore()
  const client = useQueryClient()
  return useMutation({
    mutationFn: (sessionId?: string) => unwrap(sessionId
      ? api.DELETE('/api/v1/me/sessions/{sessionId}', { params: { path: { sessionId } } })
      : api.DELETE('/api/v1/me/sessions')),
    onSettled: () => client.invalidateQueries({ queryKey: queryKeys.devices }),
  })
}

export function useRequestPasswordReset() {
  const { api } = useCore()
  return useMutation({ mutationFn: (email: string) => unwrap(api.POST('/api/v1/auth/password-reset/request', { body: { email } })) })
}

/** Succeeds with true if the reset link is valid. */
export function useResetLink(token: string) {
  const { api } = useCore()
  return useQuery({
    queryKey: queryKeys.resetLink(token),
    staleTime: Infinity, // the server limits how often links are checked
    queryFn: async () => {
      await unwrap(api.GET('/api/v1/auth/password-reset/{token}', { params: { path: { token } } }))
      return true
    },
  })
}

/** Sets a new password and signs in on this device. */
export function useResetPassword(token: string) {
  const { api } = useCore()
  const client = useQueryClient()
  const forget = useForgetSession()
  return useMutation({
    mutationFn: (password: string) => unwrap(api.POST('/api/v1/auth/password-reset/{token}', { params: { path: { token } }, body: { password } })),
    onSuccess: () => {
      forget() // somebody else may have been signed in
      // Not awaited: the page has to leave the used link before the app switches to the signed-in routes.
      void client.invalidateQueries({ queryKey: queryKeys.me })
    },
  })
}
