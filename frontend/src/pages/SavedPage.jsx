import { useState } from 'react'
import { Link } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { api } from '../utils/api'
import { useAsync } from '../utils/useAsync'
import { useAuth } from '../utils/AuthContext'
import { localized } from '../i18n'
import { Empty, ErrorBox, Loading, LoginPrompt, PageTitle, TimeAgo } from '../components/ui'
import { BookmarkButton, FollowButton } from '../components/ToggleButtons'
import { markdownExcerpt } from '../utils/markdown'

export default function SavedPage() {
  const { t } = useTranslation()
  const { user, loading } = useAuth()
  const [tab, setTab] = useState('posts')

  if (loading) return <Loading />
  if (!user) return <LoginPrompt />

  return (
    <div className="mx-auto max-w-3xl">
      <PageTitle
        actions={
          <div className="flex gap-1 rounded-lg bg-surface p-1 ring-1 ring-slate-200" role="tablist">
            {[['posts', t('saved.postsTab')], ['following', t('saved.followingTab')]].map(([id, label]) => (
              <button key={id} role="tab" aria-selected={tab === id} onClick={() => setTab(id)}
                className={`rounded-md px-3 py-1.5 text-sm ${tab === id ? 'bg-brand-700 text-white' : 'text-slate-600'}`}>
                {label}
              </button>
            ))}
          </div>
        }
      >
        {t('saved.title')}
      </PageTitle>
      {tab === 'posts' ? <SavedPosts /> : <Following />}
    </div>
  )
}

function SavedPosts() {
  const { t } = useTranslation()
  const saved = useAsync(() => api.bookmarks(), [])
  if (saved.loading) return <Loading />
  if (saved.error) return <ErrorBox error={saved.error} onRetry={saved.reload} />
  if (saved.data.length === 0) return <Empty>{t('saved.noPosts')}</Empty>

  // Un-saving here removes the post from the list
  const removed = (postId) => saved.setData((list) => list.filter((p) => p.post_id !== postId))

  return (
    <ul className="space-y-3">
      {saved.data.map((p) => (
        <li key={p.post_id} className="card">
          <Link to={`/board/${p.post_id}`} className="block">
            <h2 className="font-semibold text-slate-900 hover:text-accent">{p.title}</h2>
            <p className="mt-1 line-clamp-2 text-sm text-slate-600">{markdownExcerpt(p.body)}</p>
          </Link>
          <div className="mt-2 flex items-center gap-3 text-xs text-slate-500">
            <span>{p.author?.display_name || t('common.anonymous')}</span>
            <TimeAgo date={p.created_at} />
            <BookmarkButton postId={p.post_id} bookmarked onChange={(on) => !on && removed(p.post_id)} />
          </div>
        </li>
      ))}
    </ul>
  )
}

function Following() {
  const { t } = useTranslation()
  const follows = useAsync(() => api.follows(), [])
  const feed = useAsync(() => api.feed(30), [])

  if (follows.loading || feed.loading) return <Loading />
  const error = follows.error || feed.error
  if (error) return <ErrorBox error={error} onRetry={() => { follows.reload(); feed.reload() }} />
  if (follows.data.length === 0) return <Empty>{t('saved.noFollows')}</Empty>

  const unfollowed = (code) => {
    follows.setData((list) => list.filter((c) => c.course_code !== code))
    feed.setData((items) => items.filter((it) => it.course_code !== code))
  }

  return (
    <div className="space-y-6">
      <section>
        <h2 className="mb-3 font-semibold">{t('saved.feed')}</h2>
        {feed.data.length === 0 ? (
          <p className="card text-sm text-slate-500">{t('saved.noFeed')}</p>
        ) : (
          <ul className="card divide-y divide-slate-100 p-0">
            {feed.data.map((it) => (
              <li key={`${it.kind}-${it.id}`} className="px-4 py-3">
                <p className="text-xs text-slate-500">
                  <span className="font-medium text-slate-700">{it.author || t('common.anonymous')}</span>{' '}
                  {it.kind === 'review' ? t('saved.review') : t('saved.post')} ·{' '}
                  <Link to={`/courses/${it.course_code}`} className="font-mono text-accent hover:underline">{it.course_code}</Link>{' '}
                  {localized(it, 'course_name')} · <TimeAgo date={it.created_at} />
                </p>
                {it.kind === 'post' ? (
                  <Link to={`/board/${it.id}`} className="mt-1 block font-medium text-slate-900 hover:text-accent">{it.title}</Link>
                ) : (
                  <Link to={`/courses/${it.course_code}`} className="mt-1 block text-sm text-slate-700 hover:text-accent">
                    {'★'.repeat(it.rating)}{'☆'.repeat(5 - it.rating)} {it.title}
                  </Link>
                )}
              </li>
            ))}
          </ul>
        )}
      </section>

      <section>
        <h2 className="mb-3 font-semibold">{t('saved.courses')}</h2>
        <ul className="space-y-2">
          {follows.data.map((c) => (
            <li key={c.course_code} className="card flex items-center gap-3 py-3">
              <Link to={`/courses/${c.course_code}`} className="min-w-0 flex-1">
                <span className="mr-2 font-mono text-xs text-slate-500">{c.course_code}</span>
                <span className="text-sm font-medium text-slate-800">{localized(c, 'name')}</span>
              </Link>
              <FollowButton code={c.course_code} following onChange={(on) => !on && unfollowed(c.course_code)} />
            </li>
          ))}
        </ul>
      </section>
    </div>
  )
}
