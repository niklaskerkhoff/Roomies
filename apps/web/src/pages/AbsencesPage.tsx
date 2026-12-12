import {
  useAbsences, useCreateAbsence, useCurrentHousehold, useDeleteAbsence, useHousehold, useToday, useUpdateAbsence, type Absence,
} from '@roomies/core'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button, Checkbox, Empty, ErrorNote, Field, Input, Page, Panel, QueryView, Select } from '../ui'
import { formatDay } from '../ui/format'

function AbsenceForm({ absence, onDone }: { absence?: Absence; onDone: () => void }) {
  const { t } = useTranslation()
  const today = useToday()
  const me = useCurrentHousehold()
  const members = useHousehold().data?.members.filter((m) => m.active) ?? []
  const create = useCreateAbsence()
  const update = useUpdateAbsence()
  const [memberId, setMemberId] = useState(absence?.memberId ?? me?.membershipId)
  const [startDate, setStart] = useState(absence?.startDate ?? today)
  const [endDate, setEnd] = useState(absence?.endDate ?? '')
  const [openEnded, setOpenEnded] = useState(absence ? absence.endDate === null : false)
  const [note, setNote] = useState(absence?.note ?? '')
  const save = () => {
    const body = { startDate, endDate: openEnded ? null : endDate, note }
    if (absence) update.mutate({ id: absence.id, ...body }, { onSuccess: onDone })
    else create.mutate({ ...body, memberId }, { onSuccess: onDone })
  }
  return (
    <form onSubmit={(e) => { e.preventDefault(); save() }}>
      {me?.role === 'admin' && !absence && (
        <Field label={t('absences.who')}>
          <Select value={memberId} onChange={(e) => setMemberId(e.target.value)}>
            {members.map((m) => <option key={m.id} value={m.id}>{m.displayName}</option>)}
          </Select>
        </Field>
      )}
      <Field label={t('absences.start')}><Input type="date" required value={startDate} onChange={(e) => setStart(e.target.value)} /></Field>
      {!openEnded && (
        <Field label={t('absences.end')} hint={t('absences.endHint')}>
          <Input type="date" required min={startDate} value={endDate} onChange={(e) => setEnd(e.target.value)} />
        </Field>
      )}
      <Checkbox label={t('absences.openEnded')} checked={openEnded} onChange={(e) => setOpenEnded(e.target.checked)} />
      <Field label={t('absences.note')}><Input value={note} maxLength={200} onChange={(e) => setNote(e.target.value)} placeholder={t('absences.notePlaceholder')} /></Field>
      <ErrorNote error={create.error ?? update.error} />
      <div className="button-row">
        <Button type="submit" variant="primary" busy={create.isPending || update.isPending}>{t('common.save')}</Button>
        <Button variant="quiet" onClick={onDone}>{t('common.cancel')}</Button>
      </div>
    </form>
  )
}

function AbsenceRow({ absence }: { absence: Absence }) {
  const { t } = useTranslation()
  const me = useCurrentHousehold()
  const name = useHousehold().data?.members.find((m) => m.id === absence.memberId)?.displayName
  const remove = useDeleteAbsence()
  const [editing, setEditing] = useState(false)
  const editable = me?.role === 'admin' || me?.membershipId === absence.memberId
  if (editing) return <li><AbsenceForm absence={absence} onDone={() => setEditing(false)} /></li>
  return (
    <li>
      <div className="row">
        <div className="grow">
          <strong>{name}</strong>
          <small>
            {absence.endDate
              ? t('absences.range', { start: formatDay(absence.startDate), end: formatDay(absence.endDate) })
              : t('absences.since', { start: formatDay(absence.startDate) })}
            {absence.note && ` · ${absence.note}`}
          </small>
        </div>
        {editable && (
          <>
            <Button variant="quiet" aria-label={`${t('common.edit')}: ${name}`} onClick={() => setEditing(true)}>✎</Button>
            <Button variant="quiet" aria-label={`${t('common.delete')}: ${name}`} busy={remove.isPending} onClick={() => remove.mutate(absence.id)}>✕</Button>
          </>
        )}
      </div>
      <ErrorNote error={remove.error} />
    </li>
  )
}

export function AbsencesPage() {
  const { t } = useTranslation()
  const today = useToday()
  const absences = useAbsences()
  const [adding, setAdding] = useState(false)
  return (
    <Page title={t('absences.title')} back="/more">
      <Panel title={adding ? t('absences.add') : undefined}>
        <p>{t('absences.intro')}</p>
        {adding ? <AbsenceForm onDone={() => setAdding(false)} /> : <Button variant="primary" onClick={() => setAdding(true)}>{t('absences.add')}</Button>}
      </Panel>
      <QueryView query={absences}>
        {(list) => {
          const past = list.filter((a) => a.endDate !== null && a.endDate <= today).reverse()
          const current = list.filter((a) => !past.includes(a))
          return (
            <>
              <Panel title={t('absences.current')}>
                {current.length > 0 ? <ul className="list">{current.map((a) => <AbsenceRow key={a.id} absence={a} />)}</ul> : <Empty>{t('absences.none')}</Empty>}
              </Panel>
              {past.length > 0 && <Panel title={t('absences.past')}><ul className="list">{past.map((a) => <AbsenceRow key={a.id} absence={a} />)}</ul></Panel>}
            </>
          )
        }}
      </QueryView>
    </Page>
  )
}
