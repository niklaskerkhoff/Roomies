import { useOnline, usePushSync, useRealtime } from '@roomies/core'
import { useTranslation } from 'react-i18next'
import { NavLink, Outlet } from 'react-router'
import { ToastHost } from './Toast'

const ITEMS = [
  { to: '/', icon: '⌂', key: 'nav.home' },
  { to: '/flat', icon: '▦', key: 'nav.flat' },
  { to: '/shopping', icon: '☑', key: 'nav.shopping' },
  { to: '/shop', icon: '★', key: 'nav.shop' },
  { to: '/more', icon: '≡', key: 'nav.more' },
] as const

/** Bottom navigation, reachable with one thumb. */
export function Layout() {
  const { t } = useTranslation()
  useRealtime()
  usePushSync()
  const online = useOnline()
  return (
    <>
      {!online && <p className="offline" role="status">{t('offline.banner')}</p>}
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
