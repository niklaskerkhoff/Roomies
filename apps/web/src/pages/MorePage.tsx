import { useTranslation } from 'react-i18next'
import { ButtonLink, Page } from '../ui'

export function MorePage() {
  const { t } = useTranslation()
  return (
    <Page title={t('nav.more')}>
      <nav className="menu">
        <ButtonLink to="/absences">{t('absences.title')}</ButtonLink>
        <ButtonLink to="/stats">{t('stats.title')}</ButtonLink>
        <ButtonLink to="/settings">{t('settings.title')}</ButtonLink>
      </nav>
    </Page>
  )
}
