import { useCurrentHousehold, useMe } from '@roomies/core'
import { useTranslation } from 'react-i18next'
import { Navigate, Route, Routes } from 'react-router'
import { JoinPage, LoginPage, RegisterPage } from './pages/AuthPages'
import { CharacterPage } from './pages/CharacterPage'
import { HomePage } from './pages/HomePage'
import { MorePage } from './pages/MorePage'
import { SettingsPage } from './pages/SettingsPage'
import { WelcomePage } from './pages/WelcomePage'
import { Button, ErrorNote } from './ui'
import { Layout } from './ui/Navigation'

export function App() {
  const { t } = useTranslation()
  const me = useMe()
  const household = useCurrentHousehold()

  if (me.isPending || me.data === undefined) {
    return (
      <main className="splash">
        <img src="/icons/icon-192.png" alt="" width={96} height={96} />
        <h1>{t('app.name')}</h1>
        <p>{t('app.tagline')}</p>
        <ErrorNote error={me.error} />
        {me.error && <Button onClick={() => void me.refetch()}>{t('common.retry')}</Button>}
      </main>
    )
  }
  const join = <Route path="/join/:token" element={<JoinPage />} />
  if (!me.data) {
    return (
      <Routes>
        {join}
        <Route path="/register" element={<RegisterPage />} />
        <Route path="*" element={<LoginPage />} />
      </Routes>
    )
  }
  if (!household) return <Routes>{join}<Route path="*" element={<WelcomePage />} /></Routes>
  if (!household.hasCharacter) return <Routes>{join}<Route path="*" element={<CharacterPage firstTime />} /></Routes>

  return (
    // Remount everything when another household is selected.
    <Routes key={household.id}>
      {join}
      <Route path="/character" element={<CharacterPage />} />
      <Route element={<Layout />}>
        <Route path="/" element={<HomePage />} />
        <Route path="/more" element={<MorePage />} />
        <Route path="/settings" element={<SettingsPage />} />
        <Route path="*" element={<Navigate to="/" replace />} />
      </Route>
    </Routes>
  )
}
