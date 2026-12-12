import { queryKeys } from '../queryKeys'

type QueryKey = readonly unknown[]

/** Which cached queries each server event makes stale. */
const STALE: Record<string, (hid: string) => QueryKey[]> = {
  'task.completed': (hid) => [queryKeys.tasks(hid), queryKeys.completions(hid), queryKeys.stats(hid)],
  'completion.undone': (hid) => [queryKeys.tasks(hid), queryKeys.completions(hid), queryKeys.stats(hid)],
  'task.updated': (hid) => [queryKeys.tasks(hid), queryKeys.stats(hid)],
  'absence.changed': (hid) => [queryKeys.absences(hid), queryKeys.overview(hid), queryKeys.tasks(hid), queryKeys.stats(hid)],
  'member.changed': (hid) => [queryKeys.household(hid), queryKeys.me],
  'character.changed': (hid) => [queryKeys.overview(hid)],
  'household.changed': (hid) => [queryKeys.overview(hid), queryKeys.tasks(hid), queryKeys.me],
  'points.changed': (hid) => [queryKeys.points(hid)],
  'voucher.changed': (hid) => [queryKeys.vouchers(hid)],
  'shop.changed': (hid) => [queryKeys.shop(hid)],
  'shopping.changed': (hid) => [queryKeys.shopping(hid)],
}

/** Returns the query keys to invalidate for a message, nothing for unknown ones. */
export function staleKeys(message: unknown): QueryKey[] {
  if (typeof message !== 'object' || message === null) return []
  const { type, householdId } = message as { type?: unknown; householdId?: unknown }
  if (typeof type !== 'string' || typeof householdId !== 'string' || !Object.hasOwn(STALE, type)) return []
  return STALE[type]!(householdId)
}
