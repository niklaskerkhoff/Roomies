import { unwrap } from '@roomies/api'
import { useQuery } from '@tanstack/react-query'
import { useMemo } from 'react'
import { useCore } from '../context'
import { splitVouchers } from '../logic/points'
import { queryKeys } from '../queryKeys'
import type { ShopItemCreate, ShopItemPatch } from '../types'
import { useCurrentHousehold, useHouseholdId } from './household'
import { useHouseholdMutation } from './mutation'

export function usePoints() {
  const { api } = useCore()
  const hid = useHouseholdId()
  return useQuery({
    queryKey: queryKeys.points(hid),
    queryFn: () => unwrap(api.GET('/api/v1/households/{hid}/points', { params: { path: { hid } } })),
  })
}

export function useShopItems() {
  const { api } = useCore()
  const hid = useHouseholdId()
  return useQuery({
    queryKey: queryKeys.shop(hid),
    queryFn: () => unwrap(api.GET('/api/v1/households/{hid}/shop', { params: { path: { hid } } })),
  })
}

/** Vouchers split into own ones and open favors for others. */
export function useVouchers() {
  const { api } = useCore()
  const hid = useHouseholdId()
  const memberId = useCurrentHousehold()?.membershipId ?? ''
  const query = useQuery({
    queryKey: queryKeys.vouchers(hid),
    queryFn: () => unwrap(api.GET('/api/v1/households/{hid}/vouchers', { params: { path: { hid } } })),
  })
  const data = useMemo(() => query.data && splitVouchers(query.data, memberId), [query.data, memberId])
  return { data, error: query.error, isPending: query.isPending, refetch: query.refetch }
}

export function useCreateShopItem() {
  return useHouseholdMutation((api, hid, body: ShopItemCreate) =>
    unwrap(api.POST('/api/v1/households/{hid}/shop', { params: { path: { hid } }, body })))
}

export function useUpdateShopItem() {
  return useHouseholdMutation((api, hid, { id, ...body }: ShopItemPatch & { id: string }) =>
    unwrap(api.PATCH('/api/v1/households/{hid}/shop/{sid}', { params: { path: { hid, sid: id } }, body })))
}

export function useDeleteShopItem() {
  return useHouseholdMutation((api, hid, id: string) =>
    unwrap(api.DELETE('/api/v1/households/{hid}/shop/{sid}', { params: { path: { hid, sid: id } } })))
}

export function useBuyShopItem() {
  return useHouseholdMutation((api, hid, id: string) =>
    unwrap(api.POST('/api/v1/households/{hid}/shop/{sid}/buy', { params: { path: { hid, sid: id } } })))
}

export function useVoucherAction() {
  return useHouseholdMutation((api, hid, { id, action }: { id: string; action: 'redeem' | 'fulfill' | 'cancel' }) =>
    unwrap(api.POST(`/api/v1/households/{hid}/vouchers/{vid}/${action}`, { params: { path: { hid, vid: id } } })))
}
