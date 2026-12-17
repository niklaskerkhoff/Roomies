import { useChangeEmail, useChangePassword, useDeleteAccount, useDevices, useMe, useRevokeDevice, useUpdateMe, type Device } from '@roomies/core'
import { useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { Button, Dialog, ErrorNote, Field, Input, NewPasswordField, Page, Panel, QueryView } from '../ui'
import { formatDateTime } from '../ui/format'
import { NameForm } from '../ui/NameForm'

const value = (event: FormEvent<HTMLFormElement>, name: string) => String(new FormData(event.currentTarget).get(name))

function CurrentPasswordField() {
  const { t } = useTranslation()
  return (
    <Field label={t('account.currentPassword')}>
      <Input name="currentPassword" type="password" autoComplete="current-password" required />
    </Field>
  )
}

function EmailPanel({ email }: { email: string }) {
  const { t } = useTranslation()
  const change = useChangeEmail()
  const [open, setOpen] = useState(false)
  return (
    <Panel title={t('auth.email')}>
      <p className="grow">{email}</p>
      {change.isSuccess && !open && <p role="status">{t('account.emailChanged')}</p>}
      {!open ? <Button onClick={() => { change.reset(); setOpen(true) }}>{t('account.changeEmail')}</Button> : (
        <form onSubmit={(e) => {
          e.preventDefault()
          change.mutate({ currentPassword: value(e, 'currentPassword'), email: value(e, 'email') }, { onSuccess: () => setOpen(false) })
        }}>
          <Field label={t('account.newEmail')}><Input name="email" type="email" autoComplete="email" required /></Field>
          <CurrentPasswordField />
          <ErrorNote error={change.error} />
          <div className="button-row">
            <Button type="submit" variant="primary" busy={change.isPending}>{t('common.save')}</Button>
            <Button variant="quiet" onClick={() => setOpen(false)}>{t('common.cancel')}</Button>
          </div>
        </form>
      )}
    </Panel>
  )
}

function PasswordPanel({ email }: { email: string }) {
  const { t } = useTranslation()
  const change = useChangePassword()
  const [open, setOpen] = useState(false)
  return (
    <Panel title={t('auth.password')}>
      {change.isSuccess && !open && <p role="status">{t('account.passwordChanged')}</p>}
      {!open ? <Button onClick={() => { change.reset(); setOpen(true) }}>{t('account.changePassword')}</Button> : (
        <form onSubmit={(e) => {
          e.preventDefault()
          change.mutate({ currentPassword: value(e, 'currentPassword'), newPassword: value(e, 'password') }, { onSuccess: () => setOpen(false) })
        }}>
          {/* Tells password managers which account this is about. */}
          <input type="email" name="username" autoComplete="username" value={email} readOnly hidden />
          <CurrentPasswordField />
          <NewPasswordField label={t('reset.newPassword')} />
          <small>{t('account.passwordHint')}</small>
          <ErrorNote error={change.error} />
          <div className="button-row">
            <Button type="submit" variant="primary" busy={change.isPending}>{t('common.save')}</Button>
            <Button variant="quiet" onClick={() => setOpen(false)}>{t('common.cancel')}</Button>
          </div>
        </form>
      )}
    </Panel>
  )
}

function DeviceName({ device: { browser, platform } }: { device: Device }) {
  const { t } = useTranslation()
  if (browser && platform) return <>{t('devices.name', { browser, platform })}</>
  return <>{browser || platform || t('devices.unknown')}</>
}

function DevicesPanel() {
  const { t } = useTranslation()
  const devices = useDevices()
  const revoke = useRevokeDevice()
  return (
    <Panel title={t('devices.title')}>
      <QueryView query={devices}>
        {(list) => (
          <>
            <ul className="list">
              {list.map((device) => (
                <li key={device.id} className="row">
                  <div className="grow">
                    <strong><DeviceName device={device} /></strong>
                    <small>{t('devices.created', { time: formatDateTime(device.createdAt) })}</small>
                    <small>{device.current ? t('devices.current') : t('devices.lastUsed', { time: formatDateTime(device.lastUsedAt) })}</small>
                  </div>
                  {!device.current && (
                    <Button variant="quiet" busy={revoke.isPending} onClick={() => revoke.mutate(device.id)}>{t('auth.logout')}</Button>
                  )}
                </li>
              ))}
            </ul>
            {list.length > 1 && (
              <Button variant="danger" busy={revoke.isPending} onClick={() => revoke.mutate(undefined)}>{t('devices.revokeOthers')}</Button>
            )}
          </>
        )}
      </QueryView>
      <ErrorNote error={revoke.error} />
    </Panel>
  )
}

function DeletePanel() {
  const { t } = useTranslation()
  const remove = useDeleteAccount()
  const [open, setOpen] = useState(false)
  return (
    <Panel title={t('account.delete')}>
      <p>{t('account.deleteHint')}</p>
      <Button variant="danger" onClick={() => { remove.reset(); setOpen(true) }}>{t('account.delete')}</Button>
      {open && (
        <Dialog title={t('account.deleteConfirm')} onClose={() => setOpen(false)}>
          <p>{t('account.deleteDetails')}</p>
          <form onSubmit={(e) => { e.preventDefault(); remove.mutate(value(e, 'currentPassword')) }}>
            <CurrentPasswordField />
            <ErrorNote error={remove.error} />
            <div className="button-row">
              <Button type="submit" variant="danger" busy={remove.isPending}>{t('account.deleteFinal')}</Button>
              <Button variant="quiet" onClick={() => setOpen(false)}>{t('common.cancel')}</Button>
            </div>
          </form>
        </Dialog>
      )}
    </Panel>
  )
}

/** Everything about the own account, independent of the household. */
export function AccountPage({ back = '/settings' }: { back?: string }) {
  const { t } = useTranslation()
  const me = useMe().data
  const updateMe = useUpdateMe()
  if (!me) return null
  const { email, displayName } = me.user
  return (
    <Page title={t('account.title')} back={back}>
      <Panel>
        <NameForm key={displayName} label={t('auth.name')} value={displayName} maxLength={40} mutation={updateMe} />
      </Panel>
      <EmailPanel email={email} />
      <PasswordPanel email={email} />
      <DevicesPanel />
      <Panel title={t('account.export')}>
        <p>{t('account.exportHint')}</p>
        {/* The server answers with a file name, so the browser saves it. */}
        <a className="button button-default" href="/api/v1/me/export" download>{t('account.exportAction')}</a>
      </Panel>
      <DeletePanel />
    </Page>
  )
}
