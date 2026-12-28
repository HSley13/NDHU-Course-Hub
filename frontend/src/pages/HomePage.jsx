import { Link } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { api } from '../utils/api'
import { useAsync } from '../utils/useAsync'
import { TimeAgo } from '../components/ui'

export default function HomePage() {
  const { t } = useTranslation()
  const latest = useAsync(() => api.posts({ limit: 5 }), [])

  const features = [
    { to: '/courses', title: 'home.featureCoursesTitle', text: 'home.featureCoursesText', icon: '📚' },
    { to: '/progress', title: 'home.featureProgressTitle', text: 'home.featureProgressText', icon: '📊' },
    { to: '/board', title: 'home.featureBoardTitle', text: 'home.featureBoardText', icon: '💬' },
  ]

  return (
    <div className="space-y-10">
      <section className="rounded-2xl bg-gradient-to-br from-brand-700 to-brand-800 px-6 py-12 text-white sm:px-10">
        <h1 className="text-3xl font-semibold tracking-tight sm:text-4xl">{t('app.name')}</h1>
        <p className="mt-3 max-w-xl text-brand-100">{t('app.tagline')}</p>
        <div className="mt-6 flex flex-wrap gap-3">
          <Link to="/courses" className="btn bg-white text-brand-800 hover:bg-brand-50">{t('home.browseCourses')}</Link>
          <Link to="/board" className="btn border border-white/40 text-white hover:bg-white/10">{t('home.joinCommunity')}</Link>
        </div>
      </section>

      <section className="grid gap-4 md:grid-cols-3">
        {features.map((f) => (
          <Link key={f.to} to={f.to} className="card transition hover:-translate-y-0.5 hover:shadow-md">
            <div className="mb-2 text-2xl" aria-hidden="true">{f.icon}</div>
            <h2 className="font-semibold text-slate-900">{t(f.title)}</h2>
            <p className="mt-1 text-sm text-slate-600">{t(f.text)}</p>
          </Link>
        ))}
      </section>

      {latest.data?.posts.length > 0 && (
        <section>
          <h2 className="mb-3 text-lg font-semibold">{t('home.latestPosts')}</h2>
          <ul className="card divide-y divide-slate-100 p-0">
            {latest.data.posts.map((p) => (
              <li key={p.post_id}>
                <Link to={`/board/${p.post_id}`} className="flex items-center gap-3 px-4 py-3 hover:bg-slate-50">
                  <span className="min-w-0 flex-1 truncate text-sm font-medium text-slate-800">{p.title}</span>
                  <span className="shrink-0 text-xs text-slate-500"><TimeAgo date={p.created_at} /></span>
                </Link>
              </li>
            ))}
          </ul>
        </section>
      )}
    </div>
  )
}
