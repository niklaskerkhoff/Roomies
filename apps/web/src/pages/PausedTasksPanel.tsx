import { useTasks } from '@roomies/core'
import { useTranslation } from 'react-i18next'
import { TaskList } from '../tasks/TaskCard'
import { Panel } from '../ui'

/** Paused tasks are hidden everywhere else, so admins can find them here. */
export function PausedTasksPanel() {
  const { t } = useTranslation()
  const paused = useTasks().data?.filter((task) => !task.active) ?? []
  if (paused.length === 0) return null
  return <Panel title={t('tasks.paused')}><TaskList tasks={paused} /></Panel>
}
