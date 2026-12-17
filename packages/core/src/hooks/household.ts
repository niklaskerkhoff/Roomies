import { unwrap } from '@roomies/api'
import type { CharacterConfig } from '@roomies/scene'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { createContext, createElement, useContext, type ReactNode } from 'react'
import { useStore } from 'zustand'
import { useCore } from '../context'
import { queryKeys } from '../queryKeys'
import type { HouseholdPatch, Member, MemberPatch, MyHousehold } from '../types'
import { useMe } from './session'

/** The selected household of the user: the last used one, else the first. */
export function useCurrentHousehold(): MyHousehold | undefined {
  const { preferences } = useCore()
  const selected = useStore(preferences, (s) => s.householdId)
  const households = useMe().data?.households ?? []
  return households.find((h) => h.id === selected) ?? households[0]
}

export function useSelectHousehold(): (id: string) => void {
  return useStore(useCore().preferences, (s) => s.setHouseholdId)
}

const HouseholdContext = createContext<string | null>(null)

/**
 * Fixes the household for the screens below. They do not read it from the session
 * directly, because that vanishes on logout while they are still mounted.
 */
export function HouseholdScope({ id, children }: { id: string; children: ReactNode }) {
  return createElement(HouseholdContext.Provider, { value: id }, children)
}

/** Id of the household of the surrounding HouseholdScope. */
export function useHouseholdId(): string {
  const id = useContext(HouseholdContext)
  if (!id) throw new Error('HouseholdScope is missing')
  return id
}

/** Invalidates everything that belongs to the current household. */
export function useInvalidateHousehold() {
  const client = useQueryClient()
  const hid = useHouseholdId()
  return () => client.invalidateQueries({ queryKey: queryKeys.household(hid) })
}

export function useHousehold() {
  const { api } = useCore()
  const hid = useHouseholdId()
  return useQuery({
    queryKey: queryKeys.overview(hid),
    queryFn: () => unwrap(api.GET('/api/v1/households/{hid}', { params: { path: { hid } } })),
  })
}

/** The own membership in the current household. */
export function useMyMember(): Member | undefined {
  const id = useCurrentHousehold()?.membershipId
  return useHousehold().data?.members.find((m) => m.id === id)
}

export function useCreateHousehold() {
  const { api, preferences } = useCore()
  const client = useQueryClient()
  return useMutation({
    mutationFn: (name: string) => unwrap(api.POST('/api/v1/households', { body: { name, timezone: localTimezone() } })),
    onSuccess: (household) => {
      preferences.getState().setHouseholdId(household.id)
      return client.invalidateQueries({ queryKey: queryKeys.me })
    },
  })
}

function localTimezone(): string {
  return Intl.DateTimeFormat().resolvedOptions().timeZone || 'Europe/Berlin'
}

export function useUpdateHousehold() {
  const { api } = useCore()
  const client = useQueryClient()
  const hid = useHouseholdId()
  return useMutation({
    mutationFn: (body: HouseholdPatch) => unwrap(api.PATCH('/api/v1/households/{hid}', { params: { path: { hid } }, body })),
    onSuccess: () => client.invalidateQueries(),
  })
}

export function useCreateInvite() {
  const { api } = useCore()
  const hid = useHouseholdId()
  return useMutation({
    mutationFn: () => unwrap(api.POST('/api/v1/households/{hid}/invites', { params: { path: { hid } }, body: {} })),
  })
}

export function useInvite(token: string) {
  const { api } = useCore()
  return useQuery({
    queryKey: queryKeys.invite(token),
    staleTime: Infinity, // the server limits how often links are looked up
    queryFn: () => unwrap(api.GET('/api/v1/invites/{token}', { params: { path: { token } } })),
  })
}

export function useAcceptInvite() {
  const { api, preferences } = useCore()
  const client = useQueryClient()
  return useMutation({
    mutationFn: (token: string) => unwrap(api.POST('/api/v1/invites/{token}/accept', { params: { path: { token } } })),
    onSuccess: (household) => {
      preferences.getState().setHouseholdId(household.id)
      return client.invalidateQueries({ queryKey: queryKeys.me })
    },
  })
}

export function useUpdateMember() {
  const { api } = useCore()
  const client = useQueryClient()
  const hid = useHouseholdId()
  return useMutation({
    mutationFn: ({ id, ...body }: MemberPatch & { id: string }) =>
      unwrap(api.PATCH('/api/v1/households/{hid}/members/{mid}', { params: { path: { hid, mid: id } }, body })),
    onSuccess: () => Promise.all([
      client.invalidateQueries({ queryKey: queryKeys.household(hid) }),
      client.invalidateQueries({ queryKey: queryKeys.me }),
    ]),
  })
}

export function useSaveCharacter() {
  const { api } = useCore()
  const client = useQueryClient()
  const household = useCurrentHousehold()
  return useMutation({
    mutationFn: (body: CharacterConfig) => {
      if (!household) throw new Error('no current household')
      return unwrap(api.PUT('/api/v1/households/{hid}/members/{mid}/character', {
        params: { path: { hid: household.id, mid: household.membershipId } }, body,
      }))
    },
    onSuccess: () => Promise.all([
      client.invalidateQueries({ queryKey: queryKeys.me }),
      client.invalidateQueries({ queryKey: queryKeys.household(household!.id) }),
    ]),
  })
}
