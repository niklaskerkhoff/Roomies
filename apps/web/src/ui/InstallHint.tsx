import { useTranslation } from 'react-i18next'
import { Button, Panel } from '.'
import { useInstall } from '../install'

/** Suggests to put the app on the home screen, until it is installed or dismissed. */
export function InstallHint() {
  const { t } = useTranslation()
  const { mode, install, dismiss } = useInstall()
  if (!mode) return null
  return (
    <Panel title={t('install.title')}>
      <p>{t(mode === 'ios' ? 'install.ios' : 'install.text')}</p>
      <div className="button-row">
        {mode === 'prompt' && <Button variant="primary" onClick={() => void install()}>{t('install.action')}</Button>}
        <Button variant="quiet" onClick={dismiss}>{t('install.dismiss')}</Button>
      </div>
    </Panel>
  )
}
