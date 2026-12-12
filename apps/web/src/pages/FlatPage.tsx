import { cleanliness, useRooms, type RoomStatus } from '@roomies/core'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { Empty, Page, Panel, QueryView } from '../ui'

export function DirtMeter({ dirt, label }: { dirt: number; label: string }) {
  const { t } = useTranslation()
  const percent = cleanliness(dirt)
  return (
    <div className="meter" role="meter" aria-label={label} aria-valuenow={percent} aria-valuemin={0} aria-valuemax={100} title={t('flat.clean', { percent })}>
      <span style={{ width: `${percent}%` }} />
    </div>
  )
}

function RoomRow({ status }: { status: RoomStatus }) {
  const { t } = useTranslation()
  return (
    <li>
      <Link className="room-row" to={`/rooms/${status.room.id}`}>
        <strong>{status.room.name}</strong>
        <small>{t(`dirt.${status.stage}`)}</small>
        <DirtMeter dirt={status.dirt} label={status.room.name} />
      </Link>
    </li>
  )
}

export function FlatPage() {
  const { t } = useTranslation()
  const rooms = useRooms()
  return (
    <Page title={t('nav.flat')}>
      <QueryView query={rooms}>
        {({ rooms: list, dirt }) => (
          <>
            <Panel title={t('flat.score', { percent: cleanliness(dirt) })}><DirtMeter dirt={dirt} label={t('flat.scoreLabel')} /></Panel>
            <Panel title={t('flat.rooms')}>
              {list.length > 0 ? <ul className="list">{list.map((s) => <RoomRow key={s.room.id} status={s} />)}</ul> : <Empty>{t('flat.noRooms')}</Empty>}
            </Panel>
          </>
        )}
      </QueryView>
    </Page>
  )
}
