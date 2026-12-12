import { HouseholdScope, useCurrentHousehold, useMe, useOnline } from '@roomies/core'
import { useTranslation } from 'react-i18next'
import { Navigate, Route, Routes } from 'react-router'
import { HouseholdLink } from './pages/HouseholdLink'
import { ForgotPasswordPage, JoinPage, LoginPage, RegisterPage, ResetPasswordPage } from './pages/AuthPages'
import { AbsencesPage } from './pages/AbsencesPage'
import { AccountPage } from './pages/AccountPage'
import { CharacterPage } from './pages/CharacterPage'
import { FlatPage } from './pages/FlatPage'
import { HomePage } from './pages/HomePage'
import { MorePage } from './pages/MorePage'
import { RoomPage } from './pages/RoomPage'
import { SettingsPage } from './pages/SettingsPage'
import { ShopPage } from './pages/ShopPage'
import { ShoppingPage } from './pages/ShoppingPage'
import { StatsPage } from './pages/StatsPage'
import { TaskEditorPage } from './pages/TaskEditorPage'
import { TaskPage } from './pages/TaskPage'
import { WelcomePage } from './pages/WelcomePage'
import { Button, ErrorNote } from './ui'
import { Layout } from './ui/Navigation'

export function App() {
  const { t } = useTranslation()
  const me = useMe()
  const household = useCurrentHousehold()
  const online = useOnline()

  if (me.isPending || me.data === undefined) {
    return (
      <main className="splash">
        <img src="/icons/icon-192.png" alt="" width={96} height={96} />
        <h1>{t('app.name')}</h1>
        <p>{t('app.tagline')}</p>
        {!online && <p role="status">{t('offline.start')}</p>}
        <ErrorNote error={me.error} />
        {me.error && <Button onClick={() => void me.refetch()}>{t('common.retry')}</Button>}
      </main>
    )
  }
  // Targets of links that work with and without a session.
  const links = (
    <>
      <Route path="/join/:token" element={<JoinPage />} />
      <Route path="/reset/:token" element={<ResetPasswordPage />} />
    </>
  )
  if (!me.data) {
    return (
      <Routes>
        {links}
        <Route path="/register" element={<RegisterPage />} />
        <Route path="/forgot" element={<ForgotPasswordPage />} />
        <Route path="*" element={<LoginPage />} />
      </Routes>
    )
  }
  if (!household) {
    return (
      <Routes>
        {links}
        <Route path="/account" element={<AccountPage back="/" />} />
        <Route path="*" element={<WelcomePage />} />
      </Routes>
    )
  }
  if (!household.hasCharacter) {
    return (
      <HouseholdScope id={household.id}>
        <Routes>{links}<Route path="*" element={<CharacterPage firstTime />} /></Routes>
      </HouseholdScope>
    )
  }

  return (
    // Remount everything when another household is selected.
    <HouseholdScope key={household.id} id={household.id}>
      <Routes>
        {links}
        <Route path="/h/:hid/*" element={<HouseholdLink />} />
        <Route path="/character" element={<CharacterPage />} />
        <Route element={<Layout />}>
          <Route path="/" element={<HomePage />} />
          <Route path="/tasks/new" element={<TaskEditorPage />} />
          <Route path="/tasks/:id" element={<TaskPage />} />
          <Route path="/tasks/:id/edit" element={<TaskEditorPage />} />
          <Route path="/flat" element={<FlatPage />} />
          <Route path="/rooms/:id" element={<RoomPage />} />
          <Route path="/shop" element={<ShopPage />} />
          <Route path="/shopping" element={<ShoppingPage />} />
          <Route path="/absences" element={<AbsencesPage />} />
          <Route path="/stats" element={<StatsPage />} />
          <Route path="/more" element={<MorePage />} />
          <Route path="/settings" element={<SettingsPage />} />
          <Route path="/account" element={<AccountPage />} />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Route>
      </Routes>
    </HouseholdScope>
  )
}
