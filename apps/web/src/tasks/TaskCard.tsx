import {
  formatDue, pointsOffer, urgency, useCompleteTask, useCurrentHousehold, useHousehold, useNow, useToday, useUndoCompletion, type Task,
} from '@roomies/core'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { CharacterSprite } from '../sprites/CharacterSprite'
import { Button, ErrorNote } from '../ui'
import { formatDateTime } from '../ui/format'
import { useToast } from '../ui/Toast'

export function DueLabel({ task }: { task: Task }) {
  const { t } = useTranslation()
  const today = useToday()
  const due = formatDue(task, today)
  return <span className={`due due-${task.active ? urgency(task, today) : 'later'}`}>{t(due.key, { count: due.count })}</span>
}

/** Points that can be earned at the moment, with the deadline. */
export function PointsLabel({ task }: { task: Task }) {
  const { t } = useTranslation()
  const offer = pointsOffer(task, useNow())
  if (!offer) return null
  return (
    <span className="star" aria-label={t('points.offer', { count: offer.points })}>
      ★ {offer.points}{offer.until && ` ${t('points.until', { time: formatDateTime(offer.until) })}`}
    </span>
  )
}

/** Completes a task and offers to undo it. */
export function useCompleteWithUndo() {
  const { t } = useTranslation()
  const complete = useCompleteTask()
  const undo = useUndoCompletion()
  const show = useToast((s) => s.show)
  // Not the callbacks of mutate(): they are dropped when the card disappears before the answer
  // arrives, for example because the live update is faster. Errors are in `error`.
  const run = (task: Task, doerId?: string, onDone?: () => void) =>
    void complete.mutateAsync({ taskId: task.id, doerId }).then((completion) => {
      onDone?.()
      const earned = completion.pointsAwarded > 0 ? ` ★ +${completion.pointsAwarded}` : ''
      show(t('tasks.completed', { title: task.title }) + earned, {
        label: t('tasks.undo'),
        run: () => void undo.mutateAsync(completion.id).catch(() => show(t('tasks.undoFailed'))),
      })
    }, () => undefined)
  return { run, isPending: complete.isPending, error: complete.error }
}

export function TaskCard({ task, showRoom = true }: { task: Task; showRoom?: boolean }) {
  const { t } = useTranslation()
  const household = useHousehold().data
  const me = useCurrentHousehold()?.membershipId
  const complete = useCompleteWithUndo()
  const room = household?.rooms.find((r) => r.id === task.roomId)
  const assignee = household?.members.find((m) => m.id === task.nextAssigneeId)
  const mine = task.nextAssigneeId === me
  return (
    <li className="task">
      <div className="row">
        {assignee && !mine && <CharacterSprite config={assignee.character} head scale={2} />}
        <Link className="grow task-link" to={`/tasks/${task.id}`}>
          <strong>{task.title}</strong>
          <small>
            <DueLabel task={task} />
            {showRoom && room && ` · ${room.name}`}
            {task.kind === 'recurring' && task.active && !mine && ` · ${assignee ? assignee.displayName : t('tasks.nobody')}`}
          </small>
          {task.active && <small><PointsLabel task={task} /></small>}
        </Link>
        {task.active && (
          <Button variant={mine ? 'primary' : 'default'} busy={complete.isPending} aria-label={`${t(mine ? 'tasks.done' : 'tasks.takeOver')}: ${task.title}`}
            onClick={() => complete.run(task)}>
            {t(mine ? 'tasks.done' : 'tasks.takeOver')}
          </Button>
        )}
      </div>
      <ErrorNote error={complete.error} />
    </li>
  )
}

export function TaskList({ tasks, showRoom }: { tasks: Task[]; showRoom?: boolean }) {
  return <ul className="list">{tasks.map((task) => <TaskCard key={task.id} task={task} showRoom={showRoom} />)}</ul>
}
