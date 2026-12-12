import { useCurrentHousehold, useHousehold, useTasks, type Task } from '@roomies/core'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useNavigate, useParams } from 'react-router'
import { BalanceBars } from '../charts/Bars'
import { DueLabel, PointsLabel, useCompleteWithUndo } from '../tasks/TaskCard'
import { Button, ButtonLink, Empty, ErrorNote, Field, Page, Panel, QueryView, Select } from '../ui'
import { formatDateTime } from '../ui/format'

export function TaskPage() {
  const { t } = useTranslation()
  const { id } = useParams()
  const tasks = useTasks()
  return (
    <QueryView query={tasks}>
      {(list) => {
        const task = list.find((x) => x.id === id)
        return task ? <TaskDetails task={task} /> : <Page title={t('tasks.title')} back="/"><Panel><Empty>{t('errors.not_found')}</Empty></Panel></Page>
      }}
    </QueryView>
  )
}

function TaskDetails({ task }: { task: Task }) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const me = useCurrentHousehold()
  const household = useHousehold().data
  const members = household?.members ?? []
  const nameOf = (id: string | null) => members.find((m) => m.id === id)?.displayName
  const [doer, setDoer] = useState(me?.membershipId)
  const complete = useCompleteWithUndo()
  const room = household?.rooms.find((r) => r.id === task.roomId)
  const facts: [string, React.ReactNode][] = [
    [t('tasks.due'), <DueLabel key="due" task={task} />],
    ...(task.kind === 'recurring' ? [
      [t('tasks.next'), nameOf(task.nextAssigneeId) ?? t('tasks.nobody')],
      [t('tasks.interval'), t('tasks.everyDays', { count: task.intervalDays ?? 0 })],
      [t('tasks.last'), task.lastCompletedAt ? `${nameOf(task.lastCompletedBy)}, ${formatDateTime(task.lastCompletedAt)}` : t('tasks.never')],
    ] as [string, React.ReactNode][] : []),
    ...(room ? [[t('tasks.room'), room.name] as [string, React.ReactNode]] : []),
    ...(task.points > 0 ? [[t('tasks.points'), <PointsLabel key="points" task={task} />] as [string, React.ReactNode]] : []),
  ]
  return (
    <Page title={task.title} back actions={me?.role === 'admin' && <ButtonLink variant="quiet" to={`/tasks/${task.id}/edit`}>{t('common.edit')}</ButtonLink>}>
      <Panel>
        {task.description && <p className="prose">{task.description}</p>}
        <dl className="facts">
          {facts.map(([label, value]) => <div key={label}><dt>{label}</dt><dd>{value}</dd></div>)}
        </dl>
      </Panel>
      {task.active && (
        <Panel>
          <Field label={t('tasks.doer')}>
            <Select value={doer} onChange={(e) => setDoer(e.target.value)}>
              {members.filter((m) => m.active).map((m) => <option key={m.id} value={m.id}>{m.displayName}</option>)}
            </Select>
          </Field>
          <ErrorNote error={complete.error} />
          <Button variant="primary" busy={complete.isPending} onClick={() => complete.run(task, doer, () => task.kind === 'one_off' && navigate('/'))}>
            {t('tasks.done')}
          </Button>
        </Panel>
      )}
      {task.balances.length > 1 && (
        <Panel title={t('stats.balance')}>
          <small>{t('stats.balanceHint')}</small>
          <BalanceBars rows={task.balances.map((b) => ({ id: b.memberId, label: nameOf(b.memberId) ?? '', value: b.balance }))} />
        </Panel>
      )}
    </Page>
  )
}
