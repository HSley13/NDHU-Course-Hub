// Choosing programs on the progress page. A student follows their
// department's required programs right away; the elective track can wait
// (most choose it in year 3) and only tracks offered to their entry year
// are listed. Other programs (e.g. a minor) can be added separately.
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { api } from '../utils/api'
import { useAsync } from '../utils/useAsync'
import { useAuth } from '../utils/AuthContext'
import { localized } from '../i18n'
import { isOffered } from '../utils/progress'
import { ErrorBox } from './ui'

export default function ProgramPicker({ enrolled, onEnrolled }) {
  const { t } = useTranslation()
  const { user } = useAuth()
  const [error, setError] = useState(null)
  const enrolledIds = new Set(enrolled.map((e) => e.program_id))

  const run = async (action) => {
    setError(null)
    try {
      await action()
      onEnrolled()
    } catch (err) {
      setError(err)
    }
  }

  return (
    <div className="card mb-6 space-y-4">
      <ErrorBox error={error} />
      {user.department_id ? (
        <DepartmentPrograms deptId={user.department_id} entryYear={user.entry_year}
          enrolledIds={enrolledIds} run={run} />
      ) : (
        <p className="text-sm text-slate-600">{t('tracks.noDepartment')}</p>
      )}
      <OtherProgram enrolledIds={enrolledIds} entryYear={user.entry_year} run={run} />
    </div>
  )
}

function DepartmentPrograms({ deptId, entryYear, enrolledIds, run }) {
  const { t } = useTranslation()
  const [trackId, setTrackId] = useState('')
  const programs = useAsync(() => api.programs(deptId), [deptId])
  if (!programs.data) return null

  const required = programs.data.filter((p) => p.program_type === 'required')
  const missingCore = required.filter((p) => !enrolledIds.has(p.program_id))
  const tracks = programs.data.filter((p) => p.program_type === 'elective_track')
  const myTrack = tracks.find((p) => enrolledIds.has(p.program_id))
  const offered = tracks.filter((p) => isOffered(p, entryYear))

  return (
    <div className="space-y-4">
      <div>
        <h2 className="font-semibold">{t('tracks.core')}</h2>
        {missingCore.length === 0 ? (
          <p className="mt-1 text-sm text-slate-600">✓ {t('tracks.coreFollowed')}</p>
        ) : (
          <div className="mt-2 flex flex-wrap items-center gap-3">
            <p className="text-sm text-slate-600">
              {missingCore.map((p) => localized(p, 'name')).join(' · ')}
            </p>
            <button type="button" className="btn-primary" onClick={() => run(() => api.enrollCore())}>
              {t('tracks.followCore', { count: missingCore.length })}
            </button>
          </div>
        )}
      </div>

      {tracks.length > 0 && (
        <div>
          <h2 className="font-semibold">{t('tracks.track')}</h2>
          {myTrack ? (
            <p className="mt-1 text-sm text-slate-600">✓ {localized(myTrack, 'name')}</p>
          ) : (
            <>
              <p className="mt-1 text-sm text-slate-600">{t('tracks.later')}</p>
              {offered.length > 0 && (
                <form className="mt-2 flex flex-col gap-3 sm:flex-row"
                  onSubmit={(e) => { e.preventDefault(); run(() => api.enroll(trackId)) }}>
                  <select className="input flex-1" aria-label={t('tracks.track')} value={trackId}
                    onChange={(e) => setTrackId(e.target.value)} required>
                    <option value="">{t('tracks.chooseTrack')}…</option>
                    {offered.map((p) => (
                      <option key={p.program_id} value={p.program_id}>{localized(p, 'name')}</option>
                    ))}
                  </select>
                  <button type="submit" className="btn-secondary" disabled={!trackId}>{t('tracks.choose')}</button>
                </form>
              )}
              {entryYear && offered.length < tracks.length && (
                <p className="mt-2 text-xs text-slate-500">{t('tracks.cohortNote', { year: entryYear })}</p>
              )}
            </>
          )}
        </div>
      )}
    </div>
  )
}

function OtherProgram({ enrolledIds, entryYear, run }) {
  const { t } = useTranslation()
  const [deptId, setDeptId] = useState('')
  const [programId, setProgramId] = useState('')
  const departments = useAsync(() => api.departments(), [])
  const programs = useAsync(() => (deptId ? api.programs(deptId) : Promise.resolve([])), [deptId])
  const available = programs.data?.filter((p) => !enrolledIds.has(p.program_id)) || []

  const submit = (e) => {
    e.preventDefault()
    run(async () => {
      await api.enroll(programId)
      setProgramId('')
    })
  }

  return (
    <details className="border-t border-slate-100 pt-3">
      <summary className="cursor-pointer text-sm font-medium text-slate-600">{t('tracks.other')}</summary>
      <form onSubmit={submit} className="mt-3 flex flex-col gap-3 sm:flex-row">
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
            <option key={p.program_id} value={p.program_id} disabled={!isOffered(p, entryYear)}>
              {localized(p, 'name')}{!isOffered(p, entryYear) ? ` (${t('tracks.notOffered')})` : ''}
            </option>
          ))}
        </select>
        <button type="submit" className="btn-primary" disabled={!programId}>{t('progress.enroll')}</button>
      </form>
    </details>
  )
}
