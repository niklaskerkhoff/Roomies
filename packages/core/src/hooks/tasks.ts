import { unwrap } from '@roomies/api'
import { useInfiniteQuery, useQuery } from '@tanstack/react-query'
import { useMemo } from 'react'
import { useCore } from '../context'
import { splitTasks } from '../logic/tasks'
import { queryKeys } from '../queryKeys'
import type { TaskCreate, TaskPatch } from '../types'
import { useCurrentHousehold, useHouseholdId } from './household'
import { useHouseholdMutation } from './mutation'

export function useTasks() {
  const { api } = useCore()
  const hid = useHouseholdId()
  return useQuery({
    queryKey: queryKeys.tasks(hid),
    queryFn: () => unwrap(api.GET('/api/v1/households/{hid}/tasks', { params: { path: { hid } } })),
  })
}

/** Tasks split by responsibility, see splitTasks. */
export function useMyTasks() {
  const query = useTasks()
  const memberId = useCurrentHousehold()?.membershipId ?? ''
  const data = useMemo(() => query.data && splitTasks(query.data, memberId), [query.data, memberId])
  return { data, error: query.error, isPending: query.isPending, refetch: query.refetch }
}

export function useCompleteTask() {
  return useHouseholdMutation((api, hid, { taskId, doerId }: { taskId: string; doerId?: string }) =>
    unwrap(api.POST('/api/v1/households/{hid}/tasks/{tid}/complete', { params: { path: { hid, tid: taskId } }, body: { doerId } })))
}

export function useUndoCompletion() {
  return useHouseholdMutation((api, hid, completionId: string) =>
    unwrap(api.POST('/api/v1/households/{hid}/completions/{cid}/undo', { params: { path: { hid, cid: completionId } } })))
}

export function useCreateTask() {
  return useHouseholdMutation((api, hid, body: TaskCreate) =>
    unwrap(api.POST('/api/v1/households/{hid}/tasks', { params: { path: { hid } }, body })))
}

export function useUpdateTask() {
  return useHouseholdMutation((api, hid, { id, ...body }: TaskPatch & { id: string }) =>
    unwrap(api.PATCH('/api/v1/households/{hid}/tasks/{tid}', { params: { path: { hid, tid: id } }, body })))
}

export function useDeleteTask() {
  return useHouseholdMutation((api, hid, id: string) =>
    unwrap(api.DELETE('/api/v1/households/{hid}/tasks/{tid}', { params: { path: { hid, tid: id } } })))
}

/** Completion history, newest first. */
export function useCompletions() {
  const { api } = useCore()
  const hid = useHouseholdId()
  return useInfiniteQuery({
    queryKey: queryKeys.completions(hid),
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam }) =>
      unwrap(api.GET('/api/v1/households/{hid}/completions', { params: { path: { hid }, query: { before: pageParam } } })),
    getNextPageParam: (page) => page.nextBefore ?? undefined,
  })
}

export function useStats() {
  const { api } = useCore()
  const hid = useHouseholdId()
  return useQuery({
    queryKey: queryKeys.stats(hid),
    queryFn: () => unwrap(api.GET('/api/v1/households/{hid}/stats', { params: { path: { hid } } })),
  })
}
