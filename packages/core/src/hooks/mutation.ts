import type { ApiClient } from '@roomies/api'
import { useMutation } from '@tanstack/react-query'
import { useCore } from '../context'
import { useHouseholdId, useInvalidateHousehold } from './household'

/** A mutation on the current household that refreshes all of its data afterwards. */
export function useHouseholdMutation<V, R>(run: (api: ApiClient, hid: string, variables: V) => Promise<R>) {
  const { api } = useCore()
  const hid = useHouseholdId()
  const invalidate = useInvalidateHousehold()
  return useMutation({ mutationFn: (variables: V) => run(api, hid, variables), onSuccess: invalidate })
}
