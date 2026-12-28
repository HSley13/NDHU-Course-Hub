import { useMemo, useState } from 'react'
import { Link } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { api } from '../utils/api'
import { useAsync } from '../utils/useAsync'
import { useAuth } from '../utils/AuthContext'
import { localized } from '../i18n'
import { effectiveStatus } from '../utils/progress'
import PlannerCard from '../components/PlannerCard'
import AuditPanel from '../components/AuditPanel'
import { Empty, ErrorBox, Loading, LoginPrompt, PageTitle } from '../components/ui'

const STATUSES = ['completed', 'in_progress', 'planned']

const statusStyle = {
  completed: 'bg-brand-50 text-accent-strong border-brand-200',
  in_progress: 'bg-sky-50 text-sky-800 border-sky-200',
  planned: 'bg-amber-50 text-amber-800 border-amber-200',
}

export default function ProgressPage() {
  const { t } = useTranslation()
  const { user, loading } = useAuth()

  if (loading) return <Loading />
  if (!user) {
    return (
      <div>
        <PageTitle>{t('progress.title')}</PageTitle>
        <LoginPrompt message={t('progress.loginPrompt')} />
      </div>
    )
  }
  return <Dashboard />
}

function Dashboard() {
  const { t } = useTranslation()
  const enrollments = useAsync(() => api.enrollments(), [])
  const completions = useAsync(() => api.completions(), [])
  const planner = useAsync(() => api.planner(), [])
  const [tab, setTab] = useState('overview')
  // Fetched each time the audit tab is opened, so it reflects recent edits
  const audit = useAsync(() => (tab === 'audit' ? api.audit() : Promise.resolve(null)), [tab])

  // course_code → completion record, shared by every program card
  const byCode = useMemo(
    () => Object.fromEntries((completions.data || []).map((c) => [c.course_code, c])),
    [completions.data],
  )

  // After any status change, refresh both the records and computed progress
  const refresh = () => {
    completions.reload()
    enrollments.reload()
    planner.reload()
  }

  return (
    <div>
      <PageTitle
        actions={
          <div className="flex gap-1 rounded-lg bg-surface p-1 ring-1 ring-slate-200" role="tablist">
            {[['overview', t('audit.overviewTab')], ['audit', t('audit.tab')]].map(([id, label]) => (
              <button key={id} role="tab" aria-selected={tab === id} onClick={() => setTab(id)}
                className={`rounded-md px-3 py-1.5 text-sm ${tab === id ? 'bg-brand-700 text-white' : 'text-slate-600'}`}>
                {label}
              </button>
            ))}
          </div>
        }
      >
        {t('progress.title')}
      </PageTitle>
      <ErrorBox
        error={enrollments.error || completions.error || audit.error}
        onRetry={tab === 'audit' ? audit.reload : refresh}
      />

      {tab === 'audit' ? (
        audit.loading ? <Loading /> : <AuditPanel audit={audit.data} />
      ) : (
        <>
          <EnrollForm enrolled={enrollments.data || []} onEnrolled={refresh} />

          <PlannerCard planner={planner.data} hasEnrollments={(enrollments.data?.length || 0) > 0} />

          {enrollments.loading && !enrollments.data ? (
            <Loading />
          ) : enrollments.data?.length === 0 ? (
            <Empty>{t('progress.noEnrollments')}</Empty>
          ) : (
            <div className="space-y-4">
              {enrollments.data?.map((e) => (
                <EnrollmentCard key={e.enrollment_id} enrollment={e} byCode={byCode} onChange={refresh} />
              ))}
            </div>
          )}
        </>
      )}
    </div>
  )
}

function EnrollForm({ enrolled, onEnrolled }) {
  const { t } = useTranslation()
  const { user } = useAuth()
  const [deptId, setDeptId] = useState(user.department_id || '')
  const [programId, setProgramId] = useState('')
  const [error, setError] = useState(null)
  const departments = useAsync(() => api.departments(), [])
  const programs = useAsync(() => (deptId ? api.programs(deptId) : Promise.resolve([])), [deptId])

  const enrolledIds = new Set(enrolled.map((e) => e.program_id))
  const available = programs.data?.filter((p) => !enrolledIds.has(p.program_id)) || []

  const submit = async (e) => {
    e.preventDefault()
    setError(null)
    try {
      await api.enroll(programId)
      setProgramId('')
      onEnrolled()
    } catch (err) {
      setError(err)
    }
  }

  return (
    <form onSubmit={submit} className="card mb-6">
      <h2 className="mb-3 font-semibold">{t('progress.enrollIn')}</h2>
      <ErrorBox error={error} />
      <div className="flex flex-col gap-3 sm:flex-row">
        <select className="input sm:w-56" aria-label={t('courses.department')} value={deptId}
          onChange={(e) => { setDeptId(e.target.value); setProgramId('') }}>
          <option value="">{t('courses.department')}…</option>
          {departments.data?.map((d) => (
            <option key={d.department_id} value={d.department_id}>{localized(d, 'name')}</option>
          ))}
        </select>
        <select className="input flex-1" aria-label={t('courses.program')} value={programId}
          disabled={!deptId} onChange={(e) => setProgramId(e.target.value)} required>
          <option value="">{t('courses.program')}…</option>
          {available.map((p) => (
            <option key={p.program_id} value={p.program_id}>{localized(p, 'name')}</option>
          ))}
        </select>
        <button type="submit" className="btn-primary" disabled={!programId}>{t('progress.enroll')}</button>
      </div>
    </form>
  )
}

function ProgressBar({ percent }) {
  return (
    <div className="h-2.5 w-full overflow-hidden rounded-full bg-slate-100" role="progressbar"
      aria-valuenow={Math.round(percent)} aria-valuemin={0} aria-valuemax={100}>
      <div className="h-full rounded-full bg-brand-600 transition-all" style={{ width: `${percent}%` }} />
    </div>
  )
}

function EnrollmentCard({ enrollment, byCode, onChange }) {
  const { t } = useTranslation()
  const [open, setOpen] = useState(false)
  const p = enrollment.progress

  const drop = async () => {
    if (!window.confirm(t('progress.confirmUnenroll'))) return
    await api.unenroll(enrollment.enrollment_id)
    onChange()
  }

  return (
    <section className="card">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h2 className="font-semibold text-slate-900">{localized(enrollment, 'program_name')}</h2>
          <p className="text-xs text-slate-500">
            {enrollment.department_id} ·{' '}
            {enrollment.program_type === 'elective_track' ? t('courses.electiveTrack') : t('courses.requiredTrack')}
          </p>
        </div>
        <div className="text-right">
          <p className="text-2xl font-semibold tabular-nums text-accent">{Math.round(p.progress_percent)}%</p>
          <p className="text-xs text-slate-500">{t('progress.earned', { earned: p.earned_credits, target: p.target_credits })}</p>
        </div>
      </div>

      <div className="my-3"><ProgressBar percent={p.progress_percent} /></div>

      <div className="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-slate-600">
        <span>{t('progress.completedCourses', { done: p.completed_courses, total: p.total_courses })}</span>
        {p.in_progress_courses > 0 && <span>{t('progress.inProgressCount', { count: p.in_progress_courses })}</span>}
        {p.planned_courses > 0 && <span>{t('progress.plannedCount', { count: p.planned_courses })}</span>}
        <span className="font-medium">{t('progress.remaining', { count: p.remaining_credits })}</span>
        <span className="ml-auto flex gap-1">
          <button className="btn-ghost" onClick={() => setOpen((o) => !o)} aria-expanded={open}>
            {open ? t('progress.hideCourses') : t('progress.showCourses')}
          </button>
          <button className="btn-ghost text-red-600" onClick={drop}>{t('progress.unenroll')}</button>
        </span>
      </div>

      {open && <CourseChecklist programId={enrollment.program_id} byCode={byCode} onChange={onChange} />}
    </section>
  )
}

function CourseChecklist({ programId, byCode, onChange }) {
  const { t } = useTranslation()
  const courses = useAsync(() => api.program(programId).then((p) => p.courses), [programId])
  const [busyCode, setBusyCode] = useState(null)
  const [error, setError] = useState(null)

  const setStatus = async (course, status) => {
    const existing = byCode[course.course_code]
    setBusyCode(course.course_code)
    setError(null)
    try {
      if (!status) await api.removeCompletion(existing.completion_id)
      else if (existing) await api.updateCompletion(existing.completion_id, { status })
      else await api.addCompletion({ course_code: course.course_code, status })
      onChange()
    } catch (err) {
      setError(err)
    } finally {
      setBusyCode(null)
    }
  }

  if (courses.loading) return <Loading />
  return (
    <div className="mt-4 border-t border-slate-100 pt-3">
      <ErrorBox error={error || courses.error} />
      <ul className="divide-y divide-slate-100">
        {courses.data?.map((c) => {
          const status = byCode[c.course_code]?.status || ''
          // Color by the status that counts (may come from an equivalent course)
          const effective = effectiveStatus(c, byCode)
          return (
            <li key={c.course_code} className="flex items-center gap-3 py-2">
              <span className="w-24 shrink-0 font-mono text-xs text-slate-500">{c.course_code}</span>
              <Link to={`/courses/${c.course_code}`} className="min-w-0 flex-1 truncate text-sm hover:text-accent">
                {localized(c, 'name')}
              </Link>
              {effective.viaCode && (
                <Link to={`/courses/${effective.viaCode}`} className="chip bg-brand-50 text-accent-strong">
                  {t('progress.viaEquivalent', { code: effective.viaCode })}
                </Link>
              )}
              <span className="hidden text-xs text-slate-500 sm:block">{t('common.credits', { count: c.credits })}</span>
              <select
                aria-label={`${c.course_code} ${t('courses.myStatus')}`}
                className={`rounded-lg border px-2 py-1 text-xs font-medium ${statusStyle[effective.status] || 'border-slate-200 bg-surface text-slate-500'}`}
                value={status}
                disabled={busyCode === c.course_code}
                onChange={(e) => setStatus(c, e.target.value)}
              >
                <option value="">{t('progress.status.none')}</option>
                {STATUSES.map((s) => <option key={s} value={s}>{t(`progress.status.${s}`)}</option>)}
              </select>
            </li>
          )
        })}
      </ul>
    </div>
  )
}
