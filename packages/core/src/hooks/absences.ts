import { unwrap } from '@roomies/api'
import { useQuery } from '@tanstack/react-query'
import { useCore } from '../context'
import { queryKeys } from '../queryKeys'
import type { AbsenceCreate, AbsencePatch } from '../types'
import { useHouseholdId } from './household'
import { useHouseholdMutation } from './mutation'

export function useAbsences() {
  const { api } = useCore()
  const hid = useHouseholdId()
  return useQuery({
    queryKey: queryKeys.absences(hid),
    queryFn: () => unwrap(api.GET('/api/v1/households/{hid}/absences', { params: { path: { hid } } })),
  })
}

export function useCreateAbsence() {
  return useHouseholdMutation((api, hid, body: AbsenceCreate) =>
    unwrap(api.POST('/api/v1/households/{hid}/absences', { params: { path: { hid } }, body })))
}

export function useUpdateAbsence() {
  return useHouseholdMutation((api, hid, { id, ...body }: AbsencePatch & { id: string }) =>
    unwrap(api.PATCH('/api/v1/households/{hid}/absences/{aid}', { params: { path: { hid, aid: id } }, body })))
}

export function useDeleteAbsence() {
  return useHouseholdMutation((api, hid, id: string) =>
    unwrap(api.DELETE('/api/v1/households/{hid}/absences/{aid}', { params: { path: { hid, aid: id } } })))
}
