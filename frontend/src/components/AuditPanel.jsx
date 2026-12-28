import { Link } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { localized } from '../i18n'

function CourseList({ title, courses, empty }) {
  return (
    <div>
      <p className="mb-1 text-xs uppercase tracking-wide text-slate-400">{title}</p>
      {courses.length === 0 ? (
        <p className="text-sm text-accent">✓ {empty}</p>
      ) : (
        <ul className="space-y-1 text-sm">
          {courses.map((c) => (
            <li key={c.course_code} className="flex gap-2">
              <Link to={`/courses/${c.course_code}`} className="font-mono text-xs text-accent hover:underline">{c.course_code}</Link>
              <span className="min-w-0 truncate text-slate-700">{localized(c, 'name')}</span>
              <span className="ml-auto shrink-0 text-xs text-slate-400">{c.credits}</span>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}

function ProgramAudit({ program: p }) {
  const { t } = useTranslation()
  const done = p.status === 'complete'
  return (
    <section className="card space-y-3">
      <div className="flex flex-wrap items-center gap-2">
        <h3 className="font-semibold text-slate-900">{localized(p, 'program_name')}</h3>
        <span className={`chip ${done ? 'bg-brand-50 text-accent-strong' : 'bg-amber-50 text-amber-800'}`}>
          {done ? t('audit.complete') : t('audit.incomplete')}
        </span>
        <span className="ml-auto text-sm text-slate-600">
          {p.remaining_credits > 0
            ? t('audit.creditsShort', { count: p.remaining_credits })
            : t('audit.creditsDone')}
          {' · '}
          {t('progress.earned', { earned: p.earned_credits, target: p.target_credits })}
        </span>
      </div>
      <div className="grid gap-4 sm:grid-cols-2">
        <CourseList title={t('audit.missingRequired')} courses={p.missing_required} empty={t('audit.noMissing')} />
        {p.in_progress.length > 0 && <CourseList title={t('audit.inProgress')} courses={p.in_progress} />}
      </div>
    </section>
  )
}

/** Renders a GET /audit response. */
export default function AuditPanel({ audit }) {
  const { t } = useTranslation()
  if (!audit) return null
  if (audit.programs.length === 0) return <p className="card text-sm text-slate-500">{t('audit.empty')}</p>

  return (
    <div className="space-y-4">
      <p className="text-sm text-slate-600">
        {t('audit.summary', {
          complete: audit.summary.complete,
          programs: audit.summary.programs,
          credits: audit.summary.distinct_credits_earned,
        })}
      </p>
      {audit.programs.map((p) => <ProgramAudit key={p.enrollment_id} program={p} />)}
      {audit.shared_courses.length > 0 && (
        <section className="card">
          <h3 className="font-semibold">{t('audit.shared')}</h3>
          <p className="mb-2 text-xs text-slate-500">{t('audit.sharedHint')}</p>
          <ul className="space-y-1 text-sm">
            {audit.shared_courses.map((s) => (
              <li key={s.course_codes.join()} className="flex gap-2">
                <span className={s.completed ? 'text-accent' : 'text-slate-300'} aria-hidden="true">{s.completed ? '✓' : '○'}</span>
                <span className="text-slate-700">{localized(s, 'name')}</span>
                <span className="text-xs text-slate-500">
                  {t('audit.sharedItem', { codes: s.course_codes.join(' / '), programs: s.program_ids.join(', ') })}
                </span>
              </li>
            ))}
          </ul>
        </section>
      )}
    </div>
  )
}
