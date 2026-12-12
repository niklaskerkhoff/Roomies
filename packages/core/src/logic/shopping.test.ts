import { expect, it } from 'vitest'
import type { ShoppingItem } from '../types'
import { fade, parseShoppingInput, splitShopping } from './shopping'

const NOW = new Date('2026-03-15T12:00:00Z')
const item = (id: string, hoursAgo: number | null): ShoppingItem => ({
  id, name: id, quantity: null, addedBy: 'm1', addedAt: '2026-03-01T00:00:00Z', checkedBy: hoursAgo === null ? null : 'm1',
  checkedAt: hoursAgo === null ? null : new Date(NOW.getTime() - hoursAgo * 3_600_000).toISOString(),
})

it('fades checked items out over 24 hours', () => {
  expect([item('a', null), item('b', 0), item('c', 12), item('d', 24), item('e', -1)].map((i) => fade(i, NOW))).toEqual([1, 1, 0.5, 0, 1])
  const { open, checked } = splitShopping([item('a', null), item('b', 1), item('c', 25)], NOW)
  expect([open, checked].map((l) => l.map((i) => i.id))).toEqual([['a'], ['b']])
})

it.each([
  ['Milch', null, 'Milch'],
  ['  2 l   Milch ', '2 l', 'Milch'],
  ['3x Brot', '3x', 'Brot'],
  ['500g Hack', '500g', 'Hack'],
  ['1,5 kg Kartoffeln', '1,5 kg', 'Kartoffeln'],
  ['6 Eier', '6', 'Eier'],
  ['2 Gurken', '2', 'Gurken'],
  ['7up', null, '7up'],
  ['42', null, '42'],
])('parses "%s"', (text, quantity, name) => {
  expect(parseShoppingInput(text)).toEqual({ quantity, name })
})
