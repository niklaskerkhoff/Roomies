/** Keys of all cached queries. Household data is nested below the household id. */
export const queryKeys = {
  me: ['me'] as const,
  pushStatus: ['push', 'status'] as const,
  notificationPreferences: ['push', 'preferences'] as const,
  invite: (token: string) => ['invite', token] as const,
  household: (hid: string) => ['household', hid] as const,
  overview: (hid: string) => ['household', hid, 'overview'] as const,
  tasks: (hid: string) => ['household', hid, 'tasks'] as const,
  absences: (hid: string) => ['household', hid, 'absences'] as const,
  completions: (hid: string) => ['household', hid, 'completions'] as const,
  points: (hid: string) => ['household', hid, 'points'] as const,
  shop: (hid: string) => ['household', hid, 'shop'] as const,
  vouchers: (hid: string) => ['household', hid, 'vouchers'] as const,
  shopping: (hid: string) => ['household', hid, 'shopping'] as const,
  stats: (hid: string) => ['household', hid, 'stats'] as const,
}
