import { useCreateRoom, useDeleteRoom, useReorderRooms, useUpdateRoom, type Room, type RoomTemplate } from '@roomies/core'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button, Empty, ErrorNote, Field, Input, Panel, Select } from '../ui'

const TEMPLATES: RoomTemplate[] = ['kitchen', 'bathroom', 'living', 'hallway', 'bedroom', 'balcony', 'generic']

function RoomForm({ room, onDone }: { room?: Room; onDone: () => void }) {
  const { t } = useTranslation()
  const create = useCreateRoom()
  const update = useUpdateRoom()
  const remove = useDeleteRoom()
  const [name, setName] = useState(room?.name ?? '')
  const [template, setTemplate] = useState<RoomTemplate>(room?.template ?? 'kitchen')
  const [confirming, setConfirming] = useState(false)
  const save = () => {
    if (room) update.mutate({ id: room.id, name, template }, { onSuccess: onDone })
    else create.mutate({ name: name || t(`templates.${template}`), template }, { onSuccess: onDone })
  }
  return (
    <form onSubmit={(e) => { e.preventDefault(); save() }}>
      <Field label={t('rooms.template')}>
        <Select value={template} onChange={(e) => setTemplate(e.target.value as RoomTemplate)}>
          {TEMPLATES.map((x) => <option key={x} value={x}>{t(`templates.${x}`)}</option>)}
        </Select>
      </Field>
      <Field label={t('rooms.name')}>
        <Input value={name} maxLength={40} required={!!room} placeholder={t(`templates.${template}`)} onChange={(e) => setName(e.target.value)} />
      </Field>
      <ErrorNote error={create.error ?? update.error ?? remove.error} />
      {confirming && <p>{t('rooms.deleteConfirm')}</p>}
      <div className="button-row">
        <Button type="submit" variant="primary" busy={create.isPending || update.isPending}>{t('common.save')}</Button>
        {room && (
          <Button variant="danger" busy={remove.isPending} onClick={() => (confirming ? remove.mutate(room.id, { onSuccess: onDone }) : setConfirming(true))}>
            {t('common.delete')}
          </Button>
        )}
        <Button variant="quiet" onClick={onDone}>{t('common.cancel')}</Button>
      </div>
    </form>
  )
}

/** Room administration in the settings (admin). */
export function RoomsPanel({ rooms }: { rooms: Room[] }) {
  const { t } = useTranslation()
  const reorder = useReorderRooms()
  const [editing, setEditing] = useState<string | null>(null) // room id or 'new'
  const moveUp = (i: number) => reorder.mutate([...rooms.slice(0, i - 1), rooms[i]!, rooms[i - 1]!, ...rooms.slice(i + 1)])
  return (
    <Panel title={t('flat.rooms')}>
      {rooms.length === 0 && <Empty>{t('rooms.empty')}</Empty>}
      <ul className="list">
        {rooms.map((room, i) => (
          <li key={room.id}>
            {editing === room.id ? <RoomForm room={room} onDone={() => setEditing(null)} /> : (
              <div className="row">
                <div className="grow"><strong>{room.name}</strong><small>{t(`templates.${room.template}`)}</small></div>
                {i > 0 && <Button variant="quiet" disabled={reorder.isPending} aria-label={t('rooms.moveUp', { name: room.name })} onClick={() => moveUp(i)}>▲</Button>}
                <Button variant="quiet" aria-label={`${t('common.edit')}: ${room.name}`} onClick={() => setEditing(room.id)}>✎</Button>
              </div>
            )}
          </li>
        ))}
      </ul>
      <ErrorNote error={reorder.error} />
      {editing === 'new' ? <RoomForm onDone={() => setEditing(null)} /> : <Button onClick={() => setEditing('new')}>{t('rooms.add')}</Button>}
    </Panel>
  )
}
