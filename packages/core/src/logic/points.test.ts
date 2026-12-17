import { describe, expect, it } from 'vitest'
import type { Voucher } from '../types'
import { ledgerText, pointsOf, pointsOffer, splitVouchers } from './points'

const NOW = new Date('2026-03-15T12:00:00Z')

describe('points', () => {
  it('offers points until the deadline', () => {
    expect(pointsOffer({ points: 0, pointsDeadlineAt: null }, NOW)).toBeNull()
    expect(pointsOffer({ points: 2, pointsDeadlineAt: null }, NOW)).toEqual({ points: 2, until: null })
    expect(pointsOffer({ points: 2, pointsDeadlineAt: '2026-03-15T12:00:00Z' }, NOW)?.points).toBe(2)
    expect(pointsOffer({ points: 2, pointsDeadlineAt: '2026-03-15T11:59:59Z' }, NOW)).toBeNull()
  })

  it('splits vouchers into own ones and favors', () => {
    const voucher = (id: string, ownerId: string, status: Voucher['status']): Voucher => ({
      id, ownerId, status, title: id, cost: 1, payFulfiller: true, purchasedAt: '', redeemedAt: null, fulfilledBy: null, fulfilledAt: null,
    })
    const { mine, favors } = splitVouchers([
      voucher('done', 'a', 'fulfilled'), voucher('open', 'a', 'owned'), voucher('favor', 'b', 'redeemed'), voucher('theirs', 'b', 'owned'),
    ], 'a')
    expect([mine, favors].map((l) => l.map((v) => v.id))).toEqual([['open', 'done'], ['favor']])
  })

  it('reads balances and explains entries', () => {
    expect(pointsOf({ balances: [{ memberId: 'a', points: 4 }], ledger: [] }, 'a')).toBe(4)
    expect(pointsOf({ balances: [], ledger: [] }, 'a')).toBe(0)
    expect([
      ledgerText({ reason: 'task', delta: 1 }), ledgerText({ reason: 'task', delta: -1 }), ledgerText({ reason: 'purchase', delta: -1 }), ledgerText({ reason: 'purchase', delta: 1 }),
    ]).toEqual(['points.reason.task', 'points.reason.undone', 'points.reason.purchase', 'points.reason.refund'])
  })
})
