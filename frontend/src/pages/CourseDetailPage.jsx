import { useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { api } from '../utils/api'
import { useAsync } from '../utils/useAsync'
import { useAuth } from '../utils/AuthContext'
import { localized, otherLang } from '../i18n'
import { Empty, ErrorBox, Loading, TimeAgo } from '../components/ui'
import { RatingInput, RatingMeter } from '../components/Ratings'
import { effectiveStatus } from '../utils/progress'
import PrerequisitesCard from '../components/PrerequisitesCard'
import { FollowButton } from '../components/ToggleButtons'

export default function CourseDetailPage() {
  const { code } = useParams()
  const { t } = useTranslation()
  const course = useAsync(() => api.course(code), [code])
  const reviews = useAsync(() => api.reviews(code), [code])
  // Bumped when my completion status changes so prerequisite marks refresh
  const [statusVersion, setStatusVersion] = useState(0)

  if (course.loading) return <Loading />
  if (course.error) return <ErrorBox error={course.error} />
  const c = course.data

  return (
    <div className="grid gap-6 lg:grid-cols-3">
      <div className="space-y-6 lg:col-span-2">
        <section className="card">
          <div className="flex flex-wrap items-start justify-between gap-3">
            <div>
              <p className="mb-1 font-mono text-xs text-slate-500">{c.course_code}</p>
              <h1 className="text-2xl font-semibold text-slate-900">{localized(c, 'name')}</h1>
              <p className="text-slate-500">{localized(c, 'name', otherLang())}</p>
            </div>
            <FollowControl code={c.course_code} />
          </div>
          <dl className="mt-4 grid grid-cols-2 gap-3 text-sm sm:grid-cols-4">
            <Fact label={t('courses.department')}>{localized(c.department, 'name')}</Fact>
            <Fact label={t('courses.program')}>
              <Link className="text-accent hover:underline" to={`/courses?program_id=${c.program_id}`}>
                {localized(c.program, 'name')}
              </Link>
            </Fact>
            <Fact label={t('courses.type')}>{c.required_in_track ? t('courses.required') : t('courses.elective')}</Fact>
            <Fact label={t('courses.creditsLabel')}>
              {t('common.credits', { count: c.credits })}
              {c.typical_year && (
                <span className="block text-xs text-slate-500">
                  {t('common.yearN', { n: c.typical_year })} · {t('common.semesterN', { n: c.typical_semester })}
                </span>
              )}
            </Fact>
          </dl>
          {c.equivalent_codes.length > 0 && (
            <p className="mt-4 text-sm text-slate-500">
              {t('courses.sameAs')}:{' '}
              {c.equivalent_codes.map((eq) => (
                <Link key={eq} to={`/courses/${eq}`} className="mr-2 font-mono text-accent hover:underline">{eq}</Link>
              ))}
            </p>
          )}
        </section>

        <ReviewsSection code={code} reviews={reviews} />
      </div>

      <aside className="space-y-6">
        <MyStatus course={c} onChange={() => setStatusVersion((v) => v + 1)} />
        <PrerequisitesCard code={c.course_code} refreshKey={statusVersion} />
        <section className="card">
          <h2 className="mb-3 font-semibold">{t('courses.reviews')}</h2>
          <RatingSummary summary={reviews.data?.summary || c.review_summary} />
        </section>
        <Discussions code={code} />
      </aside>
    </div>
  )
}

/** Follow button; shown only once we know whether the student follows it. */
function FollowControl({ code }) {
  const { user } = useAuth()
  const follows = useAsync(() => (user ? api.follows() : Promise.resolve([])), [user?.user_id])
  if (user && follows.loading) return null
  const following = (follows.data || []).some((f) => f.course_code === code)
  return <FollowButton key={`${code}-${following}`} code={code} following={following} />
}

function Fact({ label, children }) {
  return (
    <div>
      <dt className="text-xs uppercase tracking-wide text-slate-400">{label}</dt>
      <dd className="font-medium text-slate-700">{children}</dd>
    </div>
  )
}

function RatingSummary({ summary }) {
  const { t } = useTranslation()
  if (!summary?.review_count) return <p className="text-sm text-slate-500">{t('courses.noReviews')}</p>
  return (
    <div className="space-y-2">
      <RatingMeter label={t('courses.avgRating')} value={summary.avg_rating} />
      <RatingMeter label={t('courses.avgDifficulty')} value={summary.avg_difficulty} />
      <RatingMeter label={t('courses.avgWorkload')} value={summary.avg_workload} />
      <p className="pt-1 text-xs text-slate-500">{t('courses.reviewCount', { count: summary.review_count })}</p>
    </div>
  )
}

/** Lets a logged-in student set this course's completion status. */
function MyStatus({ course, onChange }) {
  const code = course.course_code
  const { t } = useTranslation()
  const { user } = useAuth()
  const completions = useAsync(() => (user ? api.completions() : Promise.resolve([])), [user?.user_id])
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState(null)
  if (!user) return null

  const byCode = Object.fromEntries((completions.data || []).map((c) => [c.course_code, c]))
  const mine = byCode[code]
  const effective = effectiveStatus(course, byCode)

  const change = async (status) => {
    setBusy(true)
    setError(null)
    try {
      if (!status) await api.removeCompletion(mine.completion_id)
      else if (mine) await api.updateCompletion(mine.completion_id, { status })
      else await api.addCompletion({ course_code: code, status })
      completions.reload()
      onChange?.()
    } catch (err) {
      setError(err)
    } finally {
      setBusy(false)
    }
  }

  return (
    <section className="card">
      <label className="label" htmlFor="my-status">{t('courses.myStatus')}</label>
      <select id="my-status" className="input" disabled={busy || completions.loading}
        value={mine?.status || ''} onChange={(e) => change(e.target.value)}>
        <option value="">{t('courses.notTracked')}</option>
        {['completed', 'in_progress', 'planned'].map((s) => (
          <option key={s} value={s}>{t(`progress.status.${s}`)}</option>
        ))}
      </select>
      {effective.viaCode && (
        <p className="mt-2 text-xs text-accent-strong">
          {t(`progress.status.${effective.status}`)} · {t('progress.viaEquivalent', { code: effective.viaCode })}
        </p>
      )}
      <div className="mt-2"><ErrorBox error={error} /></div>
    </section>
  )
}

function ReviewsSection({ code, reviews }) {
  const { t } = useTranslation()
  const { user } = useAuth()
  const [editing, setEditing] = useState(false)

  const mine = reviews.data?.reviews.find((r) => r.is_mine)
  const others = reviews.data?.reviews.filter((r) => !r.is_mine) || []

  const remove = async () => {
    if (!window.confirm(t('common.confirmDelete'))) return
    await api.deleteReview(mine.review_id)
    reviews.reload()
  }

  return (
    <section>
      <h2 className="mb-3 text-lg font-semibold">{t('courses.reviews')}</h2>
      <ErrorBox error={reviews.error} onRetry={reviews.reload} />

      {user && (!mine || editing) && (
        <ReviewForm code={code} existing={editing ? mine : null}
          onDone={() => { setEditing(false); reviews.reload() }}
          onCancel={editing ? () => setEditing(false) : null} />
      )}
      {mine && !editing && (
        <ReviewCard review={mine} highlight
          actions={
            <>
              <button className="btn-ghost" onClick={() => setEditing(true)}>{t('common.edit')}</button>
              <button className="btn-ghost text-red-600" onClick={remove}>{t('common.delete')}</button>
            </>
          } />
      )}

      {reviews.loading ? (
        <Loading />
      ) : others.length === 0 && !mine ? (
        <div className="mt-4"><Empty>{t('courses.noReviews')}</Empty></div>
      ) : (
        <div className="mt-4 space-y-3">
          {others.map((r) => <ReviewCard key={r.review_id} review={r} />)}
        </div>
      )}
    </section>
  )
}

function ReviewCard({ review, actions, highlight }) {
  const { t } = useTranslation()
  return (
    <article className={`card ${highlight ? 'ring-2 ring-brand-100' : ''}`}>
      <header className="mb-2 flex flex-wrap items-center gap-2 text-sm">
        <span className="font-medium text-slate-800">
          {highlight ? t('courses.yourReview') : review.author?.display_name || t('common.anonymous')}
        </span>
        {review.semester_taken && <span className="chip bg-slate-100 text-slate-600">{review.semester_taken}</span>}
        {review.grade_received && <span className="chip bg-slate-100 text-slate-600">{review.grade_received}</span>}
        <span className="text-xs text-slate-400"><TimeAgo date={review.created_at} /></span>
        <span className="ml-auto flex gap-1">{actions}</span>
      </header>
      <div className="mb-2 flex flex-wrap gap-x-6 gap-y-1 text-xs text-slate-600">
        <span>{t('courses.avgRating')}: <b>{review.rating}</b>/5</span>
        <span>{t('courses.avgDifficulty')}: <b>{review.difficulty}</b>/5</span>
        <span>{t('courses.avgWorkload')}: <b>{review.workload}</b>/5</span>
      </div>
      {review.body && <p className="whitespace-pre-line text-sm text-slate-700">{review.body}</p>}
    </article>
  )
}

function ReviewForm({ code, existing, onDone, onCancel }) {
  const { t } = useTranslation()
  const [form, setForm] = useState({
    rating: existing?.rating ?? null,
    difficulty: existing?.difficulty ?? null,
    workload: existing?.workload ?? null,
    body: existing?.body ?? '',
    semester_taken: existing?.semester_taken ?? '',
    grade_received: existing?.grade_received ?? '',
    is_anonymous: existing?.is_anonymous ?? false,
  })
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState(null)
  const set = (field) => (value) => setForm((f) => ({ ...f, [field]: value }))

  const submit = async (e) => {
    e.preventDefault()
    setBusy(true)
    setError(null)
    // Optional fields: when editing, '' clears a value that was set before
    const empty = existing ? '' : null
    const data = {
      ...form,
      body: form.body || empty,
      semester_taken: form.semester_taken || empty,
      grade_received: form.grade_received || empty,
    }
    try {
      if (existing) await api.updateReview(existing.review_id, data)
      else await api.addReview(code, data)
      onDone()
    } catch (err) {
      setError(err)
    } finally {
      setBusy(false)
    }
  }

  return (
    <form onSubmit={submit} className="card space-y-4">
      <h3 className="font-semibold">{existing ? t('courses.editReview') : t('courses.writeReview')}</h3>
      <ErrorBox error={error} />
      <div className="flex flex-wrap gap-6">
        <RatingInput name="rating" label={t('courses.avgRating')} value={form.rating} onChange={set('rating')} />
        <RatingInput name="difficulty" label={t('courses.avgDifficulty')} value={form.difficulty} onChange={set('difficulty')} />
        <RatingInput name="workload" label={t('courses.avgWorkload')} value={form.workload} onChange={set('workload')} />
      </div>
      <div>
        <label className="label" htmlFor="review-body">{t('courses.reviewBody')}</label>
        <textarea id="review-body" rows={4} className="input" value={form.body} onChange={(e) => set('body')(e.target.value)} />
      </div>
      <div className="grid gap-3 sm:grid-cols-2">
        <div>
          <label className="label" htmlFor="semester">
            {t('courses.semesterTaken')} <span className="font-normal text-slate-400">({t('common.optional')})</span>
          </label>
          <input id="semester" className="input" maxLength={20} placeholder="113-1"
            value={form.semester_taken} onChange={(e) => set('semester_taken')(e.target.value)} />
        </div>
        <div>
          <label className="label" htmlFor="grade">
            {t('courses.gradeReceived')} <span className="font-normal text-slate-400">({t('common.optional')})</span>
          </label>
          <input id="grade" className="input" maxLength={5} placeholder="A"
            value={form.grade_received} onChange={(e) => set('grade_received')(e.target.value)} />
        </div>
      </div>
      <div className="flex flex-wrap items-center justify-between gap-3">
        <label className="flex items-center gap-2 text-sm text-slate-600">
          <input type="checkbox" checked={form.is_anonymous} onChange={(e) => set('is_anonymous')(e.target.checked)} />
          {t('common.postAnonymously')}
        </label>
        <div className="flex gap-2">
          {onCancel && <button type="button" className="btn-secondary" onClick={onCancel}>{t('common.cancel')}</button>}
          <button type="submit" className="btn-primary" disabled={busy}>{busy ? t('common.saving') : t('common.submit')}</button>
        </div>
      </div>
    </form>
  )
}

function Discussions({ code }) {
  const { t } = useTranslation()
  const { user } = useAuth()
  const posts = useAsync(() => api.posts({ course_code: code, limit: 5 }), [code])
  return (
    <section className="card">
      <h2 className="mb-3 font-semibold">{t('courses.discussions')}</h2>
      {posts.data?.posts.length ? (
        <ul className="space-y-2 text-sm">
          {posts.data.posts.map((p) => (
            <li key={p.post_id}>
              <Link to={`/board/${p.post_id}`} className="text-accent hover:underline">{p.title}</Link>
            </li>
          ))}
        </ul>
      ) : (
        <p className="text-sm text-slate-500">{t('courses.noDiscussions')}</p>
      )}
      {user && (
        <Link to={`/board/new?course_code=${code}`} className="btn-secondary mt-3 w-full">{t('courses.startDiscussion')}</Link>
      )}
    </section>
  )
}
