import { useCreateHousehold, useLogout } from '@roomies/core'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button, ButtonLink, ErrorNote, Field, Input, Page, Panel } from '../ui'

/** Shown to users without a household. */
export function WelcomePage() {
  const { t } = useTranslation()
  const create = useCreateHousehold()
  const logout = useLogout()
  const [name, setName] = useState('')
  return (
    <Page title={t('welcome.title')}>
      <Panel title={t('welcome.create')}>
        <form onSubmit={(e) => { e.preventDefault(); create.mutate(name) }}>
          <Field label={t('welcome.name')}>
            <Input value={name} onChange={(e) => setName(e.target.value)} maxLength={60} required placeholder={t('welcome.namePlaceholder')} />
          </Field>
          <ErrorNote error={create.error} />
          <Button type="submit" variant="primary" busy={create.isPending}>{t('welcome.submit')}</Button>
        </form>
      </Panel>
      <Panel title={t('welcome.join')}><p>{t('welcome.joinHint')}</p></Panel>
      <ButtonLink to="/account">{t('account.title')}</ButtonLink>
      <Button variant="quiet" onClick={() => logout.mutate()}>{t('auth.logout')}</Button>
    </Page>
  )
}
