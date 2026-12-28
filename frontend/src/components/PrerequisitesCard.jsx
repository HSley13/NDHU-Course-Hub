import { Link } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { api } from '../utils/api'
import { useAsync } from '../utils/useAsync'
import { useAuth } from '../utils/AuthContext'
import { localized } from '../i18n'

/** One course in the chain, with a met / not-met mark for logged-in viewers. */
function PrereqItem({ course }) {
  const { t } = useTranslation()
  return (
    <li className="flex items-center gap-2 text-sm">
      {course.met !== null && course.met !== undefined && (
        <span
          aria-label={course.met ? t('prerequisites.met') : t('prerequisites.notMet')}
          title={course.met ? t('prerequisites.met') : t('prerequisites.notMet')}
          className={course.met ? 'text-accent' : 'text-slate-400'}
        >
          {course.met ? '✓' : '○'}
        </span>
      )}
      <Link to={`/courses/${course.course_code}`} className="font-mono text-xs text-accent hover:underline">
        {course.course_code}
      </Link>
      <span className="min-w-0 truncate text-slate-700">{localized(course, 'name')}</span>
    </li>
  )
}

/**
 * Prerequisite chain (direct first, then deeper levels) and the courses this
 * one unlocks. `refreshKey` reloads it when the viewer's records change.
 */
export default function PrerequisitesCard({ code, refreshKey }) {
  const { t } = useTranslation()
  const { user } = useAuth()
  const data = useAsync(() => api.prerequisites(code), [code, user?.user_id, refreshKey])
  if (!data.data) return null

  const direct = data.data.prerequisites.filter((p) => p.depth === 1)
  const indirect = data.data.prerequisites.filter((p) => p.depth > 1)
  const { unlocks } = data.data

  return (
    <section className="card space-y-3">
      <h2 className="font-semibold">{t('prerequisites.title')}</h2>
      {direct.length === 0 ? (
        <p className="text-sm text-slate-500">{t('prerequisites.none')}</p>
      ) : (
        <div>
          <p className="mb-1 text-xs uppercase tracking-wide text-slate-400">{t('prerequisites.direct')}</p>
          <ul className="space-y-1">{direct.map((p) => <PrereqItem key={p.course_code} course={p} />)}</ul>
          {indirect.length > 0 && (
            <>
              <p className="mt-2 mb-1 text-xs uppercase tracking-wide text-slate-400">{t('prerequisites.indirect')}</p>
              <ul className="space-y-1 pl-3">{indirect.map((p) => <PrereqItem key={p.course_code} course={p} />)}</ul>
            </>
          )}
        </div>
      )}
      {unlocks.length > 0 && (
        <div>
          <p className="mb-1 text-xs uppercase tracking-wide text-slate-400">{t('prerequisites.unlocks')}</p>
          <ul className="space-y-1">{unlocks.map((u) => <PrereqItem key={u.course_code} course={u} />)}</ul>
        </div>
      )}
      {(direct.length > 0 || unlocks.length > 0) && (
        <p className="text-xs text-slate-400">{t('prerequisites.curatedNote')}</p>
      )}
    </section>
  )
}
