import {
  useCreateTask, useDeleteTask, useHousehold, useTasks, useUpdateTask, type Household, type Task, type TaskCreate,
} from '@roomies/core'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useNavigate, useParams, useSearchParams } from 'react-router'
import { Button, Checkbox, Empty, ErrorNote, Field, Input, Page, Panel, QueryView, Select } from '../ui'

const INTERVAL_PRESETS = [1, 3, 7, 14, 28]
const EFFORTS = [0.5, 1, 2, 3]

export function TaskEditorPage() {
  const { t } = useTranslation()
  const { id } = useParams()
  const [params] = useSearchParams()
  const household = useHousehold()
  const tasks = useTasks()
  return (
    <QueryView query={household}>
      {(h) => (
        <QueryView query={tasks}>
          {(list) => {
            const task = list.find((x) => x.id === id)
            if (id && !task) return <Page title={t('tasks.title')} back="/"><Panel><Empty>{t('errors.not_found')}</Empty></Panel></Page>
            return <TaskEditor household={h} task={task} roomId={params.get('room')} />
          }}
        </QueryView>
      )}
    </QueryView>
  )
}

/** Number inputs are kept as text while typing; an empty one means "not set". */
const toNumber = (text: string) => (text.trim() === '' ? null : Number(text))

function TaskEditor({ household, task, roomId }: { household: Household; task?: Task; roomId: string | null }) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const create = useCreateTask()
  const update = useUpdateTask()
  const remove = useDeleteTask()
  const [title, setTitle] = useState(task?.title ?? '')
  const [description, setDescription] = useState(task?.description ?? '')
  const [room, setRoom] = useState(task?.roomId ?? roomId ?? '')
  const [kind, setKind] = useState<Task['kind']>(task?.kind ?? 'recurring')
  const [interval, setInterval] = useState(String(task?.intervalDays ?? 7))
  const [effort, setEffort] = useState(task?.effortWeight ?? 1)
  const [points, setPoints] = useState(String(task?.points ?? 0))
  const [deadline, setDeadline] = useState(task?.pointsDeadlineHours ? String(task.pointsDeadlineHours) : '')
  const [participants, setParticipants] = useState(task?.participantIds ?? [])
  const [active, setActive] = useState(task?.active ?? true)
  const [confirming, setConfirming] = useState(false)

  const recurring = kind === 'recurring'
  const members = household.members.filter((m) => m.active || participants.includes(m.id))
  const save = () => {
    const body = {
      title, description, roomId: room || null, effortWeight: effort,
      points: toNumber(points) ?? 0, pointsDeadlineHours: toNumber(deadline),
      // Nobody selected means everybody, also people who move in later.
      participantIds: recurring ? participants : [],
    }
    const intervalDays = toNumber(interval) ?? 0
    if (task) {
      update.mutate({ id: task.id, active, ...body, ...(recurring && { intervalDays }) }, { onSuccess: () => navigate(-1) })
    } else {
      const created: TaskCreate = { ...body, kind, intervalDays: recurring ? intervalDays : null }
      create.mutate(created, { onSuccess: () => navigate(-1) })
    }
  }

  return (
    <Page title={t(task ? 'tasks.edit' : 'tasks.new')} back>
      <Panel>
        <form onSubmit={(e) => { e.preventDefault(); save() }}>
          <Field label={t('editor.title')}><Input value={title} maxLength={80} required onChange={(e) => setTitle(e.target.value)} placeholder={t('editor.titlePlaceholder')} /></Field>
          <Field label={t('editor.description')}>
            <textarea className="input" rows={2} maxLength={1000} value={description} onChange={(e) => setDescription(e.target.value)} />
          </Field>
          <Field label={t('tasks.room')}>
            <Select value={room} onChange={(e) => setRoom(e.target.value)}>
              <option value="">{t('editor.noRoom')}</option>
              {household.rooms.map((r) => <option key={r.id} value={r.id}>{r.name}</option>)}
            </Select>
          </Field>
          {!task && (
            <Field label={t('editor.kind')}>
              <Select value={kind} onChange={(e) => setKind(e.target.value as Task['kind'])}>
                <option value="recurring">{t('editor.recurring')}</option>
                <option value="one_off">{t('editor.oneOff')}</option>
              </Select>
            </Field>
          )}
          {recurring && (
            <Field label={t('editor.interval')}>
              <Input type="number" inputMode="numeric" min={1} max={365} required list="intervals" value={interval} onChange={(e) => setInterval(e.target.value)} />
              <datalist id="intervals">{INTERVAL_PRESETS.map((d) => <option key={d} value={d} />)}</datalist>
            </Field>
          )}
          <Field label={t('editor.effort')} hint={t('editor.effortHint')}>
            <Select value={effort} onChange={(e) => setEffort(Number(e.target.value))}>
              {[...new Set([...EFFORTS, effort])].sort((a, b) => a - b).map((e) => (
                <option key={e} value={e}>{t(`editor.efforts.${String(e).replace('.', '_')}`, { defaultValue: String(e) })}</option>
              ))}
            </Select>
          </Field>
          <Field label={t('editor.points')} hint={t('editor.pointsHint')}>
            <Input type="number" inputMode="numeric" min={0} max={1000} value={points} onChange={(e) => setPoints(e.target.value)} />
          </Field>
          {Number(points) > 0 && (
            <Field label={t('editor.deadline')} hint={t(recurring ? 'editor.deadlineHintRecurring' : 'editor.deadlineHintOneOff')}>
              <Input type="number" inputMode="numeric" min={1} max={8760} value={deadline} onChange={(e) => setDeadline(e.target.value)} placeholder={t('editor.noDeadline')} />
            </Field>
          )}
          {recurring && (
            <fieldset>
              <legend>{t('editor.participants')}</legend>
              <small>{t('editor.participantsHint')}</small>
              {members.map((m) => (
                <Checkbox key={m.id} label={m.displayName} checked={participants.includes(m.id)}
                  onChange={(e) => setParticipants(e.target.checked ? [...participants, m.id] : participants.filter((p) => p !== m.id))} />
              ))}
            </fieldset>
          )}
          {task && <Checkbox label={t('editor.active')} checked={active} onChange={(e) => setActive(e.target.checked)} />}
          <ErrorNote error={create.error ?? update.error} />
          <Button type="submit" variant="primary" busy={create.isPending || update.isPending}>{t('common.save')}</Button>
        </form>
      </Panel>
      {task && (
        <Panel>
          <ErrorNote error={remove.error} />
          {confirming && <p>{t('editor.deleteConfirm')}</p>}
          <div className="button-row">
            <Button variant="danger" busy={remove.isPending}
              onClick={() => (confirming ? remove.mutate(task.id, { onSuccess: () => navigate('/', { replace: true }) }) : setConfirming(true))}>
              {t('common.delete')}
            </Button>
            {confirming && <Button variant="quiet" onClick={() => setConfirming(false)}>{t('common.cancel')}</Button>}
          </div>
        </Panel>
      )}
    </Page>
  )
}
