import type { LedgerEntry, Points, Task, Voucher } from '../types'

/** Points that completing the task earns right now, null if there are none (any more). */
export function pointsOffer(task: Pick<Task, 'points' | 'pointsDeadlineAt'>, now: Date): { points: number; until: string | null } | null {
  if (task.points === 0) return null
  if (task.pointsDeadlineAt && Date.parse(task.pointsDeadlineAt) < now.getTime()) return null
  return { points: task.points, until: task.pointsDeadlineAt }
}

export interface VoucherLists {
  /** Vouchers of the member, open ones first. */
  mine: Voucher[]
  /** Redeemed vouchers of others that are waiting for somebody. */
  favors: Voucher[]
}

const ORDER: Record<Voucher['status'], number> = { owned: 0, redeemed: 1, fulfilled: 2, cancelled: 3 }

export function splitVouchers(vouchers: Voucher[], memberId: string): VoucherLists {
  return {
    mine: vouchers.filter((v) => v.ownerId === memberId).sort((a, b) => ORDER[a.status] - ORDER[b.status]),
    favors: vouchers.filter((v) => v.ownerId !== memberId && v.status === 'redeemed'),
  }
}

export function pointsOf(points: Points, memberId: string): number {
  return points.balances.find((b) => b.memberId === memberId)?.points ?? 0
}

/** Translation key below `points.` that explains a ledger entry. */
export function ledgerText({ reason, delta }: Pick<LedgerEntry, 'reason' | 'delta'>): LedgerText {
  switch (reason) {
    case 'task': return delta > 0 ? 'points.reason.task' : 'points.reason.undone'
    case 'purchase': return delta < 0 ? 'points.reason.purchase' : 'points.reason.refund'
    case 'voucher_fulfilled': return 'points.reason.fulfilled'
    case 'adjustment': return 'points.reason.adjustment'
  }
}
export type LedgerText =
  | 'points.reason.task' | 'points.reason.undone' | 'points.reason.purchase' | 'points.reason.refund' | 'points.reason.fulfilled'
  | 'points.reason.adjustment'
