import { useTranslation } from 'react-i18next'
import { Button } from '.'
import { useUpdate } from '../update'

/** Offers to load a new version of the app. */
export function UpdatePrompt() {
  const { t } = useTranslation()
  const apply = useUpdate((s) => s.apply)
  if (!apply) return null
  return (
    <div className="banner" role="status">
      <span>{t('update.available')}</span>
      <Button onClick={apply}>{t('update.reload')}</Button>
    </div>
  )
}
