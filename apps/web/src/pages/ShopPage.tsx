import {
  ledgerText, pointsOf, useBuyShopItem, useCreateShopItem, useCurrentHousehold, useDeleteShopItem, useHousehold, usePoints, useShopItems,
  useUpdateShopItem, useVoucherAction, useVouchers, type Points, type ShopItem, type Voucher,
} from '@roomies/core'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { CharacterSprite } from '../sprites/CharacterSprite'
import { Button, Checkbox, Empty, ErrorNote, Field, Input, Page, Panel, QueryView } from '../ui'
import { formatDateTime } from '../ui/format'
import { useToast } from '../ui/Toast'

const LEDGER_PREVIEW = 8

function useMembers() {
  const members = useHousehold().data?.members ?? []
  return (id: string | null) => members.find((m) => m.id === id)
}

export const Star = ({ points }: { points: number | string }) => <span className="star">★ {points}</span>

function Balances({ points }: { points: Points }) {
  const { t } = useTranslation()
  const member = useMembers()
  const me = useCurrentHousehold()?.membershipId ?? ''
  return (
    <Panel title={t('shop.balance')}>
      <p className="balance"><Star points={pointsOf(points, me)} /></p>
      <ul className="points-row">
        {points.balances.filter((b) => b.memberId !== me).map((b) => (
          <li key={b.memberId}>
            <CharacterSprite config={member(b.memberId)?.character ?? null} head scale={2} />
            <small>{member(b.memberId)?.displayName}</small>
            <Star points={b.points} />
          </li>
        ))}
      </ul>
    </Panel>
  )
}

function Favor({ voucher }: { voucher: Voucher }) {
  const { t } = useTranslation()
  const member = useMembers()
  const action = useVoucherAction()
  const owner = member(voucher.ownerId)
  return (
    <li>
      <div className="row">
        <CharacterSprite config={owner?.character ?? null} head scale={2} />
        <div className="grow">
          <strong>{voucher.title}</strong>
          <small>{t('shop.favorOf', { name: owner?.displayName ?? '?' })}{voucher.payFulfiller && <> · <Star points={`+${voucher.cost}`} /></>}</small>
        </div>
        <Button variant="primary" busy={action.isPending} aria-label={`${t('shop.fulfill')}: ${voucher.title}`} onClick={() => action.mutate({ id: voucher.id, action: 'fulfill' })}>
          {t('shop.fulfill')}
        </Button>
      </div>
      <ErrorNote error={action.error} />
    </li>
  )
}

function MyVoucher({ voucher }: { voucher: Voucher }) {
  const { t } = useTranslation()
  const member = useMembers()
  const action = useVoucherAction()
  const run = (name: 'redeem' | 'cancel') => action.mutate({ id: voucher.id, action: name })
  return (
    <li>
      <strong>{voucher.title}</strong>
      {voucher.status === 'redeemed' && <small>{t('shop.waiting')}</small>}
      {voucher.status === 'fulfilled' && <small>{t('shop.fulfilledBy', { name: member(voucher.fulfilledBy)?.displayName ?? '?' })}</small>}
      {voucher.status === 'owned' && (
        <div className="button-row">
          <Button variant="primary" busy={action.isPending} onClick={() => run('redeem')}>{t('shop.redeem')}</Button>
          <Button variant="quiet" busy={action.isPending} onClick={() => run('cancel')}>{t('shop.return')}</Button>
        </div>
      )}
      <ErrorNote error={action.error} />
    </li>
  )
}

function ItemForm({ item, onDone }: { item?: ShopItem; onDone: () => void }) {
  const { t } = useTranslation()
  const create = useCreateShopItem()
  const update = useUpdateShopItem()
  const remove = useDeleteShopItem()
  const [title, setTitle] = useState(item?.title ?? '')
  const [description, setDescription] = useState(item?.description ?? '')
  const [cost, setCost] = useState(String(item?.cost ?? 5))
  const [payFulfiller, setPayFulfiller] = useState(item?.payFulfiller ?? true)
  const [active, setActive] = useState(item?.active ?? true)
  const [confirming, setConfirming] = useState(false)
  const save = () => {
    const body = { title, description, cost: Number(cost), payFulfiller }
    if (item) update.mutate({ id: item.id, ...body, active }, { onSuccess: onDone })
    else create.mutate(body, { onSuccess: onDone })
  }
  return (
    <form onSubmit={(e) => { e.preventDefault(); save() }}>
      <Field label={t('shop.itemTitle')}><Input value={title} required maxLength={80} placeholder={t('shop.itemPlaceholder')} onChange={(e) => setTitle(e.target.value)} /></Field>
      <Field label={t('shop.itemDescription')}><Input value={description} maxLength={500} onChange={(e) => setDescription(e.target.value)} /></Field>
      <Field label={t('shop.cost')}><Input type="number" inputMode="numeric" min={1} max={10000} required value={cost} onChange={(e) => setCost(e.target.value)} /></Field>
      <Checkbox label={t('shop.payFulfiller')} checked={payFulfiller} onChange={(e) => setPayFulfiller(e.target.checked)} />
      {item && <Checkbox label={t('shop.active')} checked={active} onChange={(e) => setActive(e.target.checked)} />}
      <ErrorNote error={create.error ?? update.error ?? remove.error} />
      {confirming && <p>{t('shop.deleteConfirm')}</p>}
      <div className="button-row">
        <Button type="submit" variant="primary" busy={create.isPending || update.isPending}>{t('common.save')}</Button>
        {item && (
          <Button variant="danger" busy={remove.isPending} onClick={() => (confirming ? remove.mutate(item.id, { onSuccess: onDone }) : setConfirming(true))}>
            {t('common.delete')}
          </Button>
        )}
        <Button variant="quiet" onClick={onDone}>{t('common.cancel')}</Button>
      </div>
    </form>
  )
}

function Offer({ item, points, isAdmin }: { item: ShopItem; points: number; isAdmin: boolean }) {
  const { t } = useTranslation()
  const buy = useBuyShopItem()
  const action = useVoucherAction()
  const show = useToast((s) => s.show)
  const [editing, setEditing] = useState(false)
  if (editing) return <li><ItemForm item={item} onDone={() => setEditing(false)} /></li>
  // Promises instead of callbacks, which are dropped when the user leaves the page.
  const purchase = () => void buy.mutateAsync(item.id).then((voucher) => show(t('shop.bought', { title: item.title }), {
    label: t('tasks.undo'),
    run: () => void action.mutateAsync({ id: voucher.id, action: 'cancel' }).catch(() => show(t('tasks.undoFailed'))),
  }), () => undefined)
  return (
    <li>
      <div className="row">
        <div className="grow">
          <strong>{item.title}</strong>
          {item.description && <small>{item.description}</small>}
          {!item.active && <small>{t('shop.inactive')}</small>}
        </div>
        {isAdmin && <Button variant="quiet" aria-label={`${t('common.edit')}: ${item.title}`} onClick={() => setEditing(true)}>✎</Button>}
        <Button busy={buy.isPending} disabled={!item.active || points < item.cost} aria-label={t('shop.buy', { title: item.title, count: item.cost })} onClick={purchase}>
          ★ {item.cost}
        </Button>
      </div>
      <ErrorNote error={buy.error} />
    </li>
  )
}

function Ledger({ points }: { points: Points }) {
  const { t } = useTranslation()
  const member = useMembers()
  const [all, setAll] = useState(false)
  if (points.ledger.length === 0) return null
  return (
    <Panel title={t('shop.ledger')}>
      <ul className="list">
        {points.ledger.slice(0, all ? undefined : LEDGER_PREVIEW).map((entry) => (
          <li key={entry.id}>
            <div className="row">
              <div className="grow">
                <strong>{t(ledgerText(entry), { title: entry.title })}</strong>
                <small>{member(entry.memberId)?.displayName ?? '?'} · {formatDateTime(entry.createdAt)}</small>
              </div>
              <Star points={entry.delta > 0 ? `+${entry.delta}` : `−${-entry.delta}`} />
            </div>
          </li>
        ))}
      </ul>
      {!all && points.ledger.length > LEDGER_PREVIEW && <Button variant="quiet" onClick={() => setAll(true)}>{t('stats.more')}</Button>}
    </Panel>
  )
}

export function ShopPage() {
  const { t } = useTranslation()
  const household = useCurrentHousehold()
  const points = usePoints()
  const items = useShopItems()
  const vouchers = useVouchers()
  const [adding, setAdding] = useState(false)
  const isAdmin = household?.role === 'admin'
  const mine = points.data ? pointsOf(points.data, household?.membershipId ?? '') : 0
  return (
    <Page title={t('shop.title')}>
      <QueryView query={points}>{(data) => <Balances points={data} />}</QueryView>
      {!!vouchers.data?.favors.length && (
        <Panel title={t('shop.favors')}><ul className="list">{vouchers.data.favors.map((v) => <Favor key={v.id} voucher={v} />)}</ul></Panel>
      )}
      {!!vouchers.data?.mine.length && (
        <Panel title={t('shop.mine')}><ul className="list">{vouchers.data.mine.map((v) => <MyVoucher key={v.id} voucher={v} />)}</ul></Panel>
      )}
      <QueryView query={items}>
        {(list) => {
          const visible = list.filter((i) => i.active || isAdmin)
          return (
            <Panel title={t('shop.offers')}>
              {visible.length > 0
                ? <ul className="list">{visible.map((i) => <Offer key={i.id} item={i} points={mine} isAdmin={isAdmin} />)}</ul>
                : <Empty>{t('shop.empty')}</Empty>}
              {adding ? <ItemForm onDone={() => setAdding(false)} /> : <Button variant="quiet" onClick={() => setAdding(true)}>{t('shop.add')}</Button>}
            </Panel>
          )
        }}
      </QueryView>
      {points.data && <Ledger points={points.data} />}
    </Page>
  )
}
