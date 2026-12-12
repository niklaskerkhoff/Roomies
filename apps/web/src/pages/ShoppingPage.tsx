import {
  fade, parseShoppingInput, useAddShoppingItem, useCheckShoppingItem, useDeleteShoppingItem, useNow, useShoppingList,
  type ShoppingItem,
} from '@roomies/core'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button, Checkbox, Empty, ErrorNote, Input, Page, Panel, QueryView } from '../ui'

function ItemRow({ item }: { item: ShoppingItem }) {
  const { t } = useTranslation()
  const now = useNow()
  const check = useCheckShoppingItem()
  const remove = useDeleteShoppingItem()
  const checked = !!item.checkedAt
  return (
    <li>
      {/* never fully transparent, so that the text stays readable until it disappears */}
      <div className={`shopping-item ${checked ? 'checked' : ''}`} style={checked ? { opacity: 0.45 + 0.55 * fade(item, now) } : undefined}>
        <Checkbox label={item.quantity ? `${item.name} (${item.quantity})` : item.name} checked={checked}
          onChange={(e) => check.mutate({ id: item.id, checked: e.target.checked })} />
        <button type="button" className="icon-button" aria-label={`${t('common.delete')}: ${item.name}`} disabled={remove.isPending} onClick={() => remove.mutate(item.id)}>✕</button>
      </div>
      <ErrorNote error={check.error ?? remove.error} />
    </li>
  )
}

export function ShoppingPage() {
  const { t } = useTranslation()
  const list = useShoppingList()
  const add = useAddShoppingItem()
  const [text, setText] = useState('')
  const submit = () => add.mutate(parseShoppingInput(text), { onSuccess: () => setText('') })
  return (
    <Page title={t('shopping.title')}>
      <Panel>
        <form className="add-row" onSubmit={(e) => { e.preventDefault(); if (text.trim()) submit() }}>
          <Input value={text} maxLength={120} aria-label={t('shopping.input')} placeholder={t('shopping.placeholder')} enterKeyHint="done" onChange={(e) => setText(e.target.value)} />
          <Button type="submit" variant="primary" busy={add.isPending} aria-label={t('shopping.add')}>+</Button>
        </form>
        <ErrorNote error={add.error} />
        {list.data && list.data.suggestions.length > 0 && (
          <div className="chips" role="group" aria-label={t('shopping.suggestions')}>
            {list.data.suggestions.map((name) => (
              <button key={name} type="button" className="chip" disabled={add.isPending} onClick={() => add.mutate({ name })}>+ {name}</button>
            ))}
          </div>
        )}
      </Panel>
      <QueryView query={list}>
        {({ open, checked }) => (
          <>
            <Panel>
              {open.length > 0 ? <ul className="list">{open.map((i) => <ItemRow key={i.id} item={i} />)}</ul> : <Empty>{t('shopping.empty')}</Empty>}
            </Panel>
            {checked.length > 0 && (
              <Panel title={t('shopping.checked')}>
                <small>{t('shopping.checkedHint')}</small>
                <ul className="list">{checked.map((i) => <ItemRow key={i.id} item={i} />)}</ul>
              </Panel>
            )}
          </>
        )}
      </QueryView>
    </Page>
  )
}
