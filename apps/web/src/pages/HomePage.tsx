import { groupTasksByUrgency, useCurrentHousehold, useMe, useMyMember, useMyTasks, useToday } from '@roomies/core'
import { useTranslation } from 'react-i18next'
import { CharacterSprite } from '../sprites/CharacterSprite'
import { TaskList } from '../tasks/TaskCard'
import { InstallHint } from '../ui/InstallHint'
import { ButtonLink, Empty, Page, Panel, QueryView } from '../ui'

export function HomePage() {
  const { t } = useTranslation()
  const household = useCurrentHousehold()
  const me = useMyMember()
  const name = useMe().data?.user.displayName
  const today = useToday()
  const tasks = useMyTasks()

  const groups = groupTasksByUrgency(tasks.data?.mine ?? [], today)
  const urgent = groups.overdue.length + groups.today.length
  const mood = me?.absence ? 'home.away' : groups.overdue.length > 0 ? 'home.overdue' : urgent > 0 ? 'home.todo' : 'home.relaxed'
  return (
    <Page title={household?.name}>
      <div className="hero">
        <CharacterSprite config={me?.character ?? null} animation={urgent > 0 ? 'clean' : 'idle.down'} scale={5} />
        <p className="speech">{t('home.hello', { name })} {tasks.data && t(mood, { count: urgent })}</p>
      </div>
      <InstallHint />
      <QueryView query={tasks}>
        {({ mine, open, others }) => (
          <>
            <Panel title={t('home.mine')}>
              {mine.length > 0 ? <TaskList tasks={mine} /> : <Empty>{t('home.nothing')}</Empty>}
            </Panel>
            {open.length > 0 && <Panel title={t('home.open')}><TaskList tasks={open} /></Panel>}
            {others.length > 0 && <Panel title={t('home.others')}><TaskList tasks={others} /></Panel>}
            {household?.role === 'admin' && <ButtonLink to="/tasks/new">{t('tasks.new')}</ButtonLink>}
          </>
        )}
      </QueryView>
    </Page>
  )
}
