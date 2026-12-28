import { useEffect, useMemo, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { api } from '../utils/api'
import { useAsync } from '../utils/useAsync'
import { localized, otherLang } from '../i18n'
import { Empty, ErrorBox, Loading, PageTitle } from '../components/ui'
import Highlight from '../components/Highlight'

const FILTERS = ['department_id', 'program_id', 'year', 'semester', 'required', 'q']

/** Loads departments with their programs (3 depts → 4 small requests). */
async function loadCatalog() {
  const departments = await api.departments()
  const programLists = await Promise.all(departments.map((d) => api.programs(d.department_id)))
  return departments.map((d, i) => ({ ...d, programs: programLists[i] }))
}

export default function CoursesPage() {
  const { t } = useTranslation()
  // Filters live in the URL so a filtered view can be shared or bookmarked
  const [params, setParams] = useSearchParams()
  const filters = Object.fromEntries(FILTERS.map((f) => [f, params.get(f) || '']))

  const [search, setSearch] = useState(filters.q)
  // Debounce typing into the q param
  useEffect(() => {
    const id = setTimeout(() => {
      if (search !== filters.q) update({ q: search })
    }, 250)
    return () => clearTimeout(id)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [search])

  const update = (patch) => {
    const next = { ...filters, ...patch }
    setParams(Object.fromEntries(Object.entries(next).filter(([, v]) => v)), { replace: true })
  }

  const catalog = useAsync(loadCatalog, [])
  const courses = useAsync(() => api.courses(filters), [params.toString()])

  const programsById = useMemo(() => {
    const map = {}
    catalog.data?.forEach((d) => d.programs.forEach((p) => (map[p.program_id] = p)))
    return map
  }, [catalog.data])

  const visiblePrograms = catalog.data
    ?.filter((d) => !filters.department_id || d.department_id === filters.department_id)
    .flatMap((d) => d.programs)

  // Group the flat course list by program, preserving API order
  const groups = useMemo(() => {
    const out = []
    for (const c of courses.data || []) {
      let g = out[out.length - 1]
      if (!g || g.programId !== c.program_id) out.push((g = { programId: c.program_id, courses: [] }))
      g.courses.push(c)
    }
    return out
  }, [courses.data])

  const tabClass = (active) =>
    `rounded-full px-3.5 py-1.5 text-sm font-medium transition ${
      active ? 'bg-brand-700 text-white' : 'bg-surface text-slate-600 ring-1 ring-slate-200 hover:bg-slate-50'
    }`

  return (
    <div>
      <PageTitle>{t('courses.title')}</PageTitle>

      <div className="mb-4 flex flex-wrap gap-2" role="tablist" aria-label={t('courses.department')}>
        <button className={tabClass(!filters.department_id)} onClick={() => update({ department_id: '', program_id: '' })}>
          {t('common.all')}
        </button>
        {catalog.data?.map((d) => (
          <button key={d.department_id} className={tabClass(filters.department_id === d.department_id)}
            onClick={() => update({ department_id: d.department_id, program_id: '' })}>
            {localized(d, 'name')}
          </button>
        ))}
      </div>

      <div className="card mb-6 grid gap-3 sm:grid-cols-2 lg:grid-cols-5">
        <input type="search" className="input lg:col-span-2" placeholder={t('courses.searchPlaceholder')}
          aria-label={t('common.search')} value={search} onChange={(e) => setSearch(e.target.value)} />
        <select className="input" aria-label={t('courses.program')} value={filters.program_id}
          onChange={(e) => update({ program_id: e.target.value })}>
          <option value="">{t('courses.program')}: {t('common.all')}</option>
          {visiblePrograms?.map((p) => (
            <option key={p.program_id} value={p.program_id}>{localized(p, 'name')}</option>
          ))}
        </select>
        <div className="grid grid-cols-2 gap-3">
          <select className="input" aria-label={t('courses.year')} value={filters.year}
            onChange={(e) => update({ year: e.target.value })}>
            <option value="">{t('courses.year')}</option>
            {[1, 2, 3, 4].map((y) => <option key={y} value={y}>{t('common.yearN', { n: y })}</option>)}
          </select>
          <select className="input" aria-label={t('courses.semester')} value={filters.semester}
            onChange={(e) => update({ semester: e.target.value })}>
            <option value="">{t('courses.semester')}</option>
            {[1, 2].map((s) => <option key={s} value={s}>{t('common.semesterN', { n: s })}</option>)}
          </select>
        </div>
        <select className="input" aria-label={t('courses.type')} value={filters.required}
          onChange={(e) => update({ required: e.target.value })}>
          <option value="">{t('courses.type')}: {t('common.all')}</option>
          <option value="true">{t('courses.required')}</option>
          <option value="false">{t('courses.elective')}</option>
        </select>
      </div>

      <ErrorBox error={courses.error || catalog.error} onRetry={courses.reload} />
      {courses.loading && !courses.data ? (
        <Loading />
      ) : courses.data?.length === 0 ? (
        <Empty>{t('courses.empty')}</Empty>
      ) : (
        <>
          <p className="mb-3 text-sm text-slate-500">{t('courses.count', { count: courses.data?.length || 0 })}</p>
          <div className={`space-y-6 transition-opacity ${courses.loading ? 'opacity-60' : ''}`}>
            {groups.map((g) => (
              <ProgramGroup key={g.programId} program={programsById[g.programId]} programId={g.programId}
                courses={g.courses} query={filters.q} />
            ))}
          </div>
        </>
      )}
    </div>
  )
}

function ProgramGroup({ program, programId, courses, query }) {
  const { t } = useTranslation()
  const isElective = program?.program_type === 'elective_track'
  return (
    <section className="card p-0">
      <header className="flex flex-wrap items-center gap-2 border-b border-slate-100 px-4 py-3">
        <h2 className="font-semibold text-slate-900">{program ? localized(program, 'name') : programId}</h2>
        <span className={`chip ${isElective ? 'bg-amber-50 text-amber-700' : 'bg-brand-50 text-accent'}`}>
          {isElective ? t('courses.electiveTrack') : t('courses.requiredTrack')}
        </span>
        {program?.required_credits > 0 && (
          <span className="text-xs text-slate-500">{t('courses.requiredCredits', { count: program.required_credits })}</span>
        )}
      </header>
      <ul className="divide-y divide-slate-100">
        {courses.map((c) => (
          <li key={c.course_code}>
            <Link to={`/courses/${c.course_code}`} className="flex items-center gap-3 px-4 py-2.5 hover:bg-slate-50">
              <span className="w-24 shrink-0 font-mono text-xs text-slate-500"><Highlight text={c.course_code} query={query} /></span>
              <span className="min-w-0 flex-1">
                <span className="block truncate text-sm font-medium text-slate-800"><Highlight text={localized(c, 'name')} query={query} /></span>
                <span className="block truncate text-xs text-slate-500">
                  <Highlight text={localized(c, 'name', otherLang())} query={query} />
                </span>
              </span>
              <span className="hidden text-xs text-slate-500 sm:block">
                {c.typical_year ? `${t('common.yearN', { n: c.typical_year })} · ${t('common.semesterN', { n: c.typical_semester })}` : ''}
              </span>
              {!c.required_in_track && <span className="chip bg-slate-100 text-slate-600">{t('courses.elective')}</span>}
              <span className="w-16 shrink-0 text-right text-xs font-medium text-slate-600">{t('common.credits', { count: c.credits })}</span>
            </Link>
          </li>
        ))}
      </ul>
    </section>
  )
}
