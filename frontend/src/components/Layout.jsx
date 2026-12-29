import { Suspense, useState } from 'react'
import { Link, NavLink, Outlet, useNavigate } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { useAuth } from '../utils/AuthContext'
import ThemeToggle from './ThemeToggle'
import { Loading } from './ui'

const navItems = [
  { to: '/courses', key: 'nav.courses' },
  { to: '/progress', key: 'nav.progress' },
  { to: '/board', key: 'nav.board' },
  { to: '/saved', key: 'nav.saved', auth: true }, // only shown when logged in
  { to: '/moderation', key: 'nav.moderation', moderator: true },
]

const visibleTo = (user) => (item) =>
  (!item.auth || user) && (!item.moderator || user?.is_moderator)

export default function Layout() {
  const { t } = useTranslation()
  const { user, logout, toggleLanguage } = useAuth()
  const navigate = useNavigate()
  const [menuOpen, setMenuOpen] = useState(false)

  const navClass = ({ isActive }) =>
    `rounded-lg px-3 py-2 text-sm font-medium transition ${
      isActive ? 'bg-brand-50 text-accent-strong' : 'text-slate-600 hover:bg-slate-100 hover:text-slate-900'
    }`

  const handleLogout = async () => {
    await logout()
    navigate('/')
  }

  return (
    <div className="flex min-h-screen flex-col bg-slate-50 text-slate-800">
      <header className="sticky top-0 z-20 border-b border-slate-200 bg-surface/90 backdrop-blur">
        <div className="mx-auto flex h-14 max-w-6xl items-center gap-4 px-4">
          <Link to="/" className="flex items-center gap-2 font-semibold text-slate-900">
            <img src="/favicon.svg" alt="" className="h-7 w-7" />
            <span className="hidden sm:inline">{t('app.name')}</span>
          </Link>

          <nav className="hidden items-center gap-1 md:flex">
            {navItems.filter(visibleTo(user)).map((item) => (
              <NavLink key={item.to} to={item.to} className={navClass}>
                {t(item.key)}
              </NavLink>
            ))}
          </nav>

          <div className="ml-auto flex items-center gap-2">
            <ThemeToggle />
            <button onClick={toggleLanguage} className="btn-ghost" aria-label="Switch language">
              {t('nav.language')}
            </button>
            {user ? (
              <>
                <NavLink to="/profile" className={navClass}>
                  {user.display_name}
                </NavLink>
                <button onClick={handleLogout} className="btn-secondary hidden sm:inline-flex">
                  {t('nav.logout')}
                </button>
              </>
            ) : (
              <>
                <Link to="/login" className="btn-ghost">{t('nav.login')}</Link>
                <Link to="/register" className="btn-primary hidden sm:inline-flex">{t('nav.register')}</Link>
              </>
            )}
            <button
              className="btn-ghost md:hidden"
              onClick={() => setMenuOpen((o) => !o)}
              aria-label="Menu"
              aria-expanded={menuOpen}
            >
              ☰
            </button>
          </div>
        </div>

        {menuOpen && (
          <nav className="flex flex-col gap-1 border-t border-slate-200 px-4 py-2 md:hidden" onClick={() => setMenuOpen(false)}>
            {navItems.filter(visibleTo(user)).map((item) => (
              <NavLink key={item.to} to={item.to} className={navClass}>
                {t(item.key)}
              </NavLink>
            ))}
            {user && (
              <button onClick={handleLogout} className="btn-ghost justify-start">
                {t('nav.logout')}
              </button>
            )}
          </nav>
        )}
      </header>

      <main className="mx-auto w-full max-w-6xl flex-1 px-4 py-8">
        {/* Pages are loaded on demand; the header stays while one loads */}
        <Suspense fallback={<Loading />}>
          <Outlet />
        </Suspense>
      </main>

      <footer className="border-t border-slate-200 bg-surface py-6 text-center text-xs text-slate-500">
        National Dong Hwa University · 國立東華大學 — Database Systems Term Project
      </footer>
    </div>
  )
}
