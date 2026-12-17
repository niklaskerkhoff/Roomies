import { urgency, useMyTasks, useOnline, usePushSync, useRealtime, useToday } from '@roomies/core'
import { useEffect } from 'react'
import { useTranslation } from 'react-i18next'
import { NavLink, Outlet } from 'react-router'
import { showBadge } from '../badge'
import { ToastHost } from './Toast'

const ITEMS = [
  { to: '/', icon: '⌂', key: 'nav.home' },
  { to: '/flat', icon: '▦', key: 'nav.flat' },
  { to: '/shopping', icon: '☑', key: 'nav.shopping' },
  { to: '/shop', icon: '★', key: 'nav.shop' },
  { to: '/more', icon: '≡', key: 'nav.more' },
] as const

/** Keeps the number on the app icon up to date while the app is open. */
function useAppBadge() {
  const { data } = useMyTasks()
  const today = useToday()
  const count = data?.mine.filter((task) => ['overdue', 'today'].includes(urgency(task, today))).length
  useEffect(() => {
    if (count !== undefined) void showBadge(count)
  }, [count])
  useEffect(() => () => void showBadge(0), []) // signed out
}

/** Bottom navigation, reachable with one thumb. */
export function Layout() {
  const { t } = useTranslation()
  useRealtime()
  usePushSync()
  useAppBadge()
  const online = useOnline()
  return (
    <>
      {!online && <p className="banner" role="status">{t('offline.banner')}</p>}
      <Outlet />
      <ToastHost />
      <nav className="bottom-nav" aria-label={t('nav.label')}>
        {ITEMS.map(({ to, icon, key }) => (
          <NavLink key={to} to={to} end={to === '/'}>
            <span aria-hidden="true">{icon}</span>
            {t(key)}
          </NavLink>
        ))}
      </nav>
    </>
  )
}
