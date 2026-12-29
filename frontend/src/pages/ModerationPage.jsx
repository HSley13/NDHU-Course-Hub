import { useState } from 'react'
import { Link } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { api } from '../utils/api'
import { useAsync } from '../utils/useAsync'
import { useAuth } from '../utils/AuthContext'
import { Empty, ErrorBox, Loading, LoginPrompt, PageTitle, TimeAgo } from '../components/ui'
import { markdownExcerpt } from '../utils/markdown'

export default function ModerationPage() {
  const { t } = useTranslation()
  const { user, loading } = useAuth()

  if (loading) return <Loading />
  if (!user) return <LoginPrompt />
  if (!user.is_moderator) return <Empty>{t('moderation.forbidden')}</Empty>
  return <Queue />
}

function Queue() {
  const { t } = useTranslation()
  const queue = useAsync(() => api.moderationQueue(), [])

  // A decided item leaves the queue
  const decided = (it) =>
    queue.setData((items) => items.filter((x) => x.target_type !== it.target_type || x.target_id !== it.target_id))

  return (
    <div className="mx-auto max-w-3xl">
      <PageTitle>{t('moderation.title')}</PageTitle>
      {queue.loading ? (
        <Loading />
      ) : queue.error ? (
        <ErrorBox error={queue.error} onRetry={queue.reload} />
      ) : queue.data.length === 0 ? (
        <Empty>{t('moderation.empty')}</Empty>
      ) : (
        <ul className="space-y-3">
          {queue.data.map((it) => (
            <QueueItem key={`${it.target_type}-${it.target_id}`} item={it} onDecided={() => decided(it)} />
          ))}
        </ul>
      )}
    </div>
  )
}

function QueueItem({ item, onDecided }) {
  const { t } = useTranslation()
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState(null)

  const decide = async (action) => {
    if (action === 'remove' && !window.confirm(t('moderation.confirmRemove'))) return
    setBusy(true)
    setError(null)
    try {
      await api.moderate(item.target_type, item.target_id, action)
      onDecided()
    } catch (err) {
      setError(err)
      setBusy(false)
    }
  }

  const link = item.target_type === 'review' ? `/courses/${item.course_code}` : `/board/${item.post_id}`
  const heading =
    item.target_type === 'post' ? item.title
    : item.target_type === 'comment' ? t('moderation.commentOn', { title: item.title })
    : t('moderation.reviewOf', { code: item.course_code })

  return (
    <li className={`card space-y-2 ${item.removed ? 'opacity-70' : ''}`}>
      <div className="flex flex-wrap items-center gap-2 text-xs text-slate-500">
        <span className="chip">{t(`moderation.types.${item.target_type}`)}</span>
        <span className="font-medium text-red-600">{t('moderation.reportCount', { count: item.report_count })}</span>
        {item.reasons.map((r) => (
          <span key={r} className="chip">{t(`board.reasons.${r}`)}</span>
        ))}
        <span>· <TimeAgo date={item.first_reported} /></span>
        {item.removed && <span className="chip">{t('moderation.alreadyRemoved')}</span>}
      </div>

      <Link to={link} className="block font-semibold text-slate-900 hover:text-accent">{heading}</Link>
      {item.body && <p className="line-clamp-3 text-sm text-slate-600">{markdownExcerpt(item.body)}</p>}
      <p className="text-xs text-slate-500">
        {t('moderation.by', { author: item.author || '?' })}
        {item.is_anonymous && ` (${t('moderation.postedAnonymously')})`}
      </p>

      {item.notes.length > 0 && (
        <ul className="space-y-1 border-l-2 border-slate-200 pl-3 text-sm italic text-slate-600">
          {item.notes.map((note, i) => <li key={i}>“{note}”</li>)}
        </ul>
      )}

      {error && <ErrorBox error={error} />}
      <div className="flex gap-2 pt-1">
        {!item.removed && (
          <button className="btn-primary bg-red-600 hover:bg-red-700" disabled={busy} onClick={() => decide('remove')}>
            {t('moderation.remove')}
          </button>
        )}
        <button className="btn-secondary" disabled={busy} onClick={() => decide('dismiss')}>
          {item.removed ? t('moderation.close') : t('moderation.dismiss')}
        </button>
      </div>
    </li>
  )
}
