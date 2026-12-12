/** Keys of all cached queries. Household data is nested below the household id. */
export const queryKeys = {
  me: ['me'] as const,
  invite: (token: string) => ['invite', token] as const,
  household: (hid: string) => ['household', hid] as const,
  overview: (hid: string) => ['household', hid, 'overview'] as const,
}
