import { useTranslation } from 'react-i18next'
import { NavLink, Outlet } from 'react-router'

const ITEMS = [
  { to: '/', icon: '⌂', key: 'nav.home' },
  { to: '/more', icon: '≡', key: 'nav.more' },
] as const

/** Bottom navigation, reachable with one thumb. */
export function Layout() {
  const { t } = useTranslation()
  return (
    <>
      <Outlet />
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
