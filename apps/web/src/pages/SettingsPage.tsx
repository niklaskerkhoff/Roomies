import {
  useCreateInvite, useCurrentHousehold, useHousehold, useLogout, useMe, useSelectHousehold, useUpdateHousehold, useUpdateMe,
  useUpdateMember, type Household, type Member,
} from '@roomies/core'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { CharacterSprite } from '../sprites/CharacterSprite'
import { formatDay } from '../ui/format'
import { NotificationsPanel } from './NotificationsPanel'
import { PausedTasksPanel } from './PausedTasksPanel'
import { RoomsPanel } from './RoomsPanel'
import { Button, ButtonLink, ErrorNote, Field, Input, Page, Panel, QueryView, Select } from '../ui'

/** Text field with its own save button. */
function NameForm({ label, value, maxLength, mutation }: {
  label: string
  value: string
  maxLength: number
  mutation: { mutate: (name: string) => void; isPending: boolean; error: unknown }
}) {
  const { t } = useTranslation()
  const [name, setName] = useState(value)
  return (
    <form onSubmit={(e) => { e.preventDefault(); mutation.mutate(name) }}>
      <Field label={label}><Input value={name} maxLength={maxLength} required onChange={(e) => setName(e.target.value)} /></Field>
      <ErrorNote error={mutation.error} />
      {name !== value && <Button type="submit" variant="primary" busy={mutation.isPending}>{t('common.save')}</Button>}
    </form>
  )
}

function InvitePanel() {
  const { t } = useTranslation()
  const create = useCreateInvite()
  const [copied, setCopied] = useState(false)
  const url = create.data?.url
  const share = async () => {
    if (!url) return
    if (navigator.share) await navigator.share({ title: t('app.name'), url }).catch(() => undefined)
    else await navigator.clipboard.writeText(url).then(() => setCopied(true), () => undefined)
  }
  return (
    <Panel title={t('settings.invite')}>
      <p>{t('settings.inviteHint')}</p>
      <ErrorNote error={create.error} />
      {url ? (
        <>
          <Input readOnly value={url} aria-label={t('settings.inviteLink')} onFocus={(e) => e.target.select()} />
          <Button variant="primary" onClick={() => void share()}>{t(copied ? 'settings.copied' : 'settings.share')}</Button>
        </>
      ) : (
        <Button busy={create.isPending} onClick={() => create.mutate()}>{t('settings.createInvite')}</Button>
      )}
    </Panel>
  )
}

function MemberRow({ member, today, editable, isMe }: { member: Member; today: string; editable: boolean; isMe: boolean }) {
  const { t } = useTranslation()
  const update = useUpdateMember()
  const [moveOut, setMoveOut] = useState<string | null>(null)
  return (
    <li className="member">
      <div className="row">
        <CharacterSprite config={member.character} head scale={3} />
        <div className="grow">
          <strong>{member.displayName}{isMe && ` (${t('common.you')})`}</strong>
          <small>
            {t(`roles.${member.role}`)}
            {member.leftAt && ` · ${t(member.active ? 'settings.leavesOn' : 'settings.leftOn', { date: formatDay(member.leftAt) })}`}
          </small>
        </div>
        {editable && member.active && (
          <Select aria-label={t('settings.role')} value={member.role} disabled={update.isPending}
            onChange={(e) => update.mutate({ id: member.id, role: e.target.value as Member['role'] })}>
            <option value="member">{t('roles.member')}</option>
            <option value="admin">{t('roles.admin')}</option>
          </Select>
        )}
      </div>
      {editable && member.active && !member.leftAt && moveOut === null && (
        <Button variant="quiet" onClick={() => setMoveOut(today)}>{t('settings.moveOut')}</Button>
      )}
      {editable && member.leftAt && (
        <Button variant="quiet" busy={update.isPending} onClick={() => update.mutate({ id: member.id, leftAt: null })}>{t('settings.undoMoveOut')}</Button>
      )}
      {moveOut !== null && (
        <form onSubmit={(e) => { e.preventDefault(); update.mutate({ id: member.id, leftAt: moveOut }, { onSuccess: () => setMoveOut(null) }) }}>
          <Field label={t('settings.moveOutDate')} hint={t('settings.moveOutHint')}>
            <Input type="date" required value={moveOut} min={member.joinedAt} onChange={(e) => setMoveOut(e.target.value)} />
          </Field>
          <div className="button-row">
            <Button type="submit" variant="danger" busy={update.isPending}>{t('settings.moveOut')}</Button>
            <Button variant="quiet" onClick={() => setMoveOut(null)}>{t('common.cancel')}</Button>
          </div>
        </form>
      )}
      <ErrorNote error={update.error} />
    </li>
  )
}

function HouseholdPanels({ household }: { household: Household }) {
  const { t } = useTranslation()
  const current = useCurrentHousehold()
  const isAdmin = current?.role === 'admin'
  const update = useUpdateHousehold()
  return (
    <>
      {isAdmin && (
        <Panel title={t('settings.household')}>
          <NameForm key={household.name} label={t('welcome.name')} value={household.name} maxLength={60}
            mutation={{ ...update, mutate: (name) => update.mutate({ name }) }} />
        </Panel>
      )}
      <Panel title={t('settings.members')}>
        <ul className="list">
          {household.members.map((m) => (
            <MemberRow key={m.id} member={m} today={household.today} editable={isAdmin} isMe={m.id === current?.membershipId} />
          ))}
        </ul>
      </Panel>
      {isAdmin && <InvitePanel />}
      {isAdmin && <RoomsPanel rooms={household.rooms} />}
      {isAdmin && <PausedTasksPanel />}
    </>
  )
}

export function SettingsPage() {
  const { t } = useTranslation()
  const me = useMe().data
  const household = useHousehold()
  const current = useCurrentHousehold()
  const select = useSelectHousehold()
  const updateMe = useUpdateMe()
  const logout = useLogout()
  return (
    <Page title={t('settings.title')} back="/more">
      <Panel title={t('settings.profile')}>
        {me && <NameForm key={me.user.displayName} label={t('auth.name')} value={me.user.displayName} maxLength={40} mutation={updateMe} />}
        <ButtonLink to="/character">{t('character.title')}</ButtonLink>
      </Panel>
      <NotificationsPanel />
      {me && me.households.length > 1 && (
        <Panel title={t('settings.switchHousehold')}>
          <Select aria-label={t('settings.switchHousehold')} value={current?.id} onChange={(e) => select(e.target.value)}>
            {me.households.map((h) => <option key={h.id} value={h.id}>{h.name}</option>)}
          </Select>
        </Panel>
      )}
      <QueryView query={household}>{(h) => <HouseholdPanels household={h} />}</QueryView>
      <Panel>
        <ErrorNote error={logout.error} />
        <Button variant="danger" busy={logout.isPending} onClick={() => logout.mutate()}>{t('auth.logout')}</Button>
      </Panel>
    </Page>
  )
}
