import { unwrap } from '@roomies/api'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useMemo } from 'react'
import { useCore } from '../context'
import { splitShopping } from '../logic/shopping'
import { queryKeys } from '../queryKeys'
import type { ShoppingItemCreate, ShoppingList } from '../types'
import { useHouseholdId } from './household'
import { useHouseholdMutation } from './mutation'
import { useNow } from './time'

export function useShoppingList() {
  const { api } = useCore()
  const hid = useHouseholdId()
  const now = useNow()
  const query = useQuery({
    queryKey: queryKeys.shopping(hid),
    queryFn: () => unwrap(api.GET('/api/v1/households/{hid}/shopping', { params: { path: { hid } } })),
  })
  const data = useMemo(
    () => query.data && { ...splitShopping(query.data.items, now), suggestions: query.data.suggestions },
    [query.data, now],
  )
  return { data, error: query.error, isPending: query.isPending, refetch: query.refetch }
}

export function useAddShoppingItem() {
  return useHouseholdMutation((api, hid, body: ShoppingItemCreate) =>
    unwrap(api.POST('/api/v1/households/{hid}/shopping', { params: { path: { hid } }, body })))
}

export function useDeleteShoppingItem() {
  return useHouseholdMutation((api, hid, id: string) =>
    unwrap(api.DELETE('/api/v1/households/{hid}/shopping/{iid}', { params: { path: { hid, iid: id } } })))
}

/** Checks or unchecks an item. The list changes at once, also with a slow connection in the shop. */
export function useCheckShoppingItem() {
  const { api, clock } = useCore()
  const client = useQueryClient()
  const hid = useHouseholdId()
  const queryKey = queryKeys.shopping(hid)
  return useMutation({
    mutationFn: ({ id, checked }: { id: string; checked: boolean }) =>
      unwrap(api.PATCH('/api/v1/households/{hid}/shopping/{iid}', { params: { path: { hid, iid: id } }, body: { checked } })),
    onMutate: async ({ id, checked }) => {
      await client.cancelQueries({ queryKey })
      const previous = client.getQueryData<ShoppingList>(queryKey)
      client.setQueryData<ShoppingList>(queryKey, (list) => list && {
        ...list,
        items: list.items.map((i) => (i.id === id ? { ...i, checkedAt: checked ? clock.now().toISOString() : null } : i)),
      })
      return { previous }
    },
    onError: (_error, _variables, context) => client.setQueryData(queryKey, context?.previous),
    onSettled: () => client.invalidateQueries({ queryKey }),
  })
}
