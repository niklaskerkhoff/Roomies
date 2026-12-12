import { useTranslation } from 'react-i18next'

export function App() {
  const { t } = useTranslation()
  return (
    <main className="splash">
      <img src="/icons/icon-192.png" alt="" width={96} height={96} />
      <h1>{t('app.name')}</h1>
      <p>{t('app.tagline')}</p>
    </main>
  )
}
