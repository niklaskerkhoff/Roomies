import type { ShoppingItem } from '../types'

/** Checked items stay on the list for this long. */
export const CHECKED_VISIBLE_MS = 24 * 60 * 60 * 1000

/** Splits the list; checked items that are older than 24 hours are dropped. */
export function splitShopping(items: ShoppingItem[], now: Date): { open: ShoppingItem[]; checked: ShoppingItem[] } {
  return {
    open: items.filter((i) => !i.checkedAt),
    checked: items.filter((i) => i.checkedAt && fade(i, now) > 0),
  }
}

/** 1 for an item that was just checked, falling to 0 after 24 hours. */
export function fade(item: ShoppingItem, now: Date): number {
  if (!item.checkedAt) return 1
  const age = now.getTime() - Date.parse(item.checkedAt)
  return Math.min(1, Math.max(0, 1 - age / CHECKED_VISIBLE_MS))
}

const QUANTITY = /^(\d+(?:[.,]\d+)?\s?(?:x|kg|g|l|ml|cl|stk\.?|stück|pck\.?|packungen|packung|dosen|dose|flaschen|flasche|gläser|glas|bund)?)\s+(\S.*)$/i

/** Understands entries like "2 l Milch" or "3x Brot". */
export function parseShoppingInput(text: string): { name: string; quantity: string | null } {
  const trimmed = text.trim().replace(/\s+/g, ' ')
  const match = QUANTITY.exec(trimmed)
  return match ? { quantity: match[1]!, name: match[2]! } : { quantity: null, name: trimmed }
}
