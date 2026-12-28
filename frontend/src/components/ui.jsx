// Small shared UI building blocks: loading/error/empty states, etc.
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router-dom'

export function Loading() {
  const { t } = useTranslation()
  return (
    <div className="flex items-center gap-2 py-10 text-sm text-slate-500" role="status">
      <span className="h-4 w-4 animate-spin rounded-full border-2 border-slate-300 border-t-brand-600" />
      {t('common.loading')}
    </div>
  )
}

export function ErrorBox({ error, onRetry }) {
  const { t } = useTranslation()
  if (!error) return null
  return (
    <div className="flex items-center justify-between gap-3 rounded-lg border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700" role="alert">
      <span>{error.status === 404 ? t('common.notFound') : error.message || t('common.error')}</span>
      {onRetry && (
        <button className="btn-ghost text-red-700" onClick={onRetry}>
          {t('common.retry')}
        </button>
      )}
    </div>
  )
}

export function Empty({ children }) {
  return <p className="rounded-xl border border-dashed border-slate-300 py-10 text-center text-sm text-slate-500">{children}</p>
}

/** Prompt shown in place of auth-only content for logged-out visitors. */
export function LoginPrompt({ message }) {
  const { t } = useTranslation()
  return (
    <div className="card flex flex-col items-center gap-3 py-10 text-center">
      <p className="text-slate-600">{message || t('common.loginToContinue')}</p>
      <div className="flex gap-2">
        <Link to="/login" className="btn-primary">{t('nav.login')}</Link>
        <Link to="/register" className="btn-secondary">{t('nav.register')}</Link>
      </div>
    </div>
  )
}

export function PageTitle({ children, actions }) {
  return (
    <div className="mb-6 flex flex-wrap items-center justify-between gap-3">
      <h1 className="text-2xl font-semibold tracking-tight text-slate-900">{children}</h1>
      {actions}
    </div>
  )
}

/** "3 hours ago" style timestamp in the current UI language. */
export function TimeAgo({ date }) {
  const { i18n } = useTranslation()
  const d = new Date(date)
  const seconds = Math.round((d - Date.now()) / 1000)
  const units = [
    ['year', 31536000], ['month', 2592000], ['day', 86400],
    ['hour', 3600], ['minute', 60], ['second', 1],
  ]
  const [unit, size] = units.find(([, s]) => Math.abs(seconds) >= s) || ['second', 1]
  const rtf = new Intl.RelativeTimeFormat(i18n.resolvedLanguage === 'zh' ? 'zh-TW' : 'en', { numeric: 'auto' })
  return <time dateTime={d.toISOString()} title={d.toLocaleString()}>{rtf.format(Math.round(seconds / size), unit)}</time>
}
