import {
  formatDue, urgency, useCompleteTask, useCurrentHousehold, useHousehold, useToday, useUndoCompletion, type Task,
} from '@roomies/core'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { CharacterSprite } from '../sprites/CharacterSprite'
import { Button, ErrorNote } from '../ui'
import { useToast } from '../ui/Toast'

export function DueLabel({ task }: { task: Task }) {
  const { t } = useTranslation()
  const today = useToday()
  const due = formatDue(task, today)
  return <span className={`due due-${task.active ? urgency(task, today) : 'later'}`}>{t(due.key, { count: due.count })}</span>
}

/** Completes a task and offers to undo it. */
export function useCompleteWithUndo() {
  const { t } = useTranslation()
  const complete = useCompleteTask()
  const undo = useUndoCompletion()
  const show = useToast((s) => s.show)
  const run = (task: Task, doerId?: string, onDone?: () => void) =>
    complete.mutate({ taskId: task.id, doerId }, {
      onSuccess: (completion) => {
        onDone?.()
        show(t('tasks.completed', { title: task.title }), {
          label: t('tasks.undo'),
          run: () => undo.mutate(completion.id, { onError: () => show(t('tasks.undoFailed')) }),
        })
      },
    })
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
