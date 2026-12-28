import { useState } from 'react'
import { Link } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { localized } from '../i18n'

function CourseChip({ course }) {
  return (
    <Link to={`/courses/${course.course_code}`}
      className="inline-flex items-center gap-1.5 rounded-lg border border-slate-200 bg-surface px-2.5 py-1.5 text-sm hover:border-brand-600">
      <span className="font-mono text-xs text-slate-500">{course.course_code}</span>
      <span className="text-slate-800">{localized(course, 'name')}</span>
    </Link>
  )
}

/**
 * "What can I take next?" panel for the progress page.
 * `planner` is the GET /planner response; `hasEnrollments` picks the empty text.
 */
export default function PlannerCard({ planner, hasEnrollments }) {
  const { t } = useTranslation()
  const [showAll, setShowAll] = useState(false)
  if (!planner) return null

  const unlocked = planner.eligible.filter((c) => c.has_prerequisites)
  const others = planner.eligible.filter((c) => !c.has_prerequisites)

  return (
    <section className="card mb-6 space-y-4" aria-labelledby="planner-title">
      <h2 id="planner-title" className="font-semibold">{t('planner.title')}</h2>

      {planner.blocked.length > 0 && (
        <div className="rounded-lg border border-amber-200 bg-amber-50 p-3" role="alert">
          <p className="mb-1 text-sm font-medium text-amber-800">⚠ {t('planner.blocked')}</p>
          <ul className="space-y-1 text-sm text-amber-800">
            {planner.blocked.map((b) => (
              <li key={b.course_code}>
                {t('planner.blockedItem', {
                  course: `${b.course_code} ${localized(b, 'name')}`,
                  status: t(`progress.status.${b.status}`),
                  missing: b.missing.join(', '),
                })}
              </li>
            ))}
          </ul>
        </div>
      )}

      {!hasEnrollments ? (
        <p className="text-sm text-slate-500">{t('planner.empty')}</p>
      ) : planner.eligible.length === 0 ? (
        <p className="text-sm text-slate-500">{t('planner.nothingLeft')}</p>
      ) : (
        <>
          {unlocked.length > 0 && (
            <div>
              <p className="mb-2 text-xs uppercase tracking-wide text-slate-400">{t('planner.unlocked')}</p>
              <div className="flex flex-wrap gap-2">
                {unlocked.map((c) => <CourseChip key={c.course_code} course={c} />)}
              </div>
            </div>
          )}
          {others.length > 0 && (
            <div>
              <button type="button" className="text-xs uppercase tracking-wide text-slate-400 hover:text-slate-600"
                aria-expanded={showAll} onClick={() => setShowAll((s) => !s)}>
                {t('planner.available', { count: others.length })} · {showAll ? t('planner.hideAll') : t('planner.showAll')}
              </button>
              {showAll && (
                <div className="mt-2 flex flex-wrap gap-2">
                  {others.map((c) => <CourseChip key={c.course_code} course={c} />)}
                </div>
              )}
            </div>
          )}
        </>
      )}
    </section>
  )
}
