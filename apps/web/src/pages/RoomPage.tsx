import { cleanliness, compareDue, useCurrentHousehold, useRooms } from '@roomies/core'
import { useTranslation } from 'react-i18next'
import { useParams } from 'react-router'
import { TaskList } from '../tasks/TaskCard'
import { ButtonLink, Empty, Page, Panel, QueryView } from '../ui'
import { DirtMeter } from './FlatPage'

export function RoomPage() {
  const { t } = useTranslation()
  const { id } = useParams()
  const isAdmin = useCurrentHousehold()?.role === 'admin'
  const rooms = useRooms()
  return (
    <QueryView query={rooms}>
      {({ rooms: list }) => {
        const status = list.find((s) => s.room.id === id)
        if (!status) return <Page title={t('flat.rooms')} back="/flat"><Panel><Empty>{t('errors.not_found')}</Empty></Panel></Page>
        return (
          <Page title={status.room.name} back="/flat">
            <Panel title={t(`dirt.${status.stage}`)}>
              <DirtMeter dirt={status.dirt} label={status.room.name} />
              <small>{t('flat.clean', { percent: cleanliness(status.dirt) })}</small>
            </Panel>
            <Panel title={t('tasks.title')}>
              {status.tasks.length > 0
                ? <TaskList tasks={[...status.tasks].sort(compareDue)} showRoom={false} />
                : <Empty>{t('flat.noTasks')}</Empty>}
            </Panel>
            {isAdmin && <ButtonLink to={`/tasks/new?room=${status.room.id}`}>{t('tasks.new')}</ButtonLink>}
          </Page>
        )
      }}
    </QueryView>
  )
}
