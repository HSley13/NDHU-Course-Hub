// Reposting: a 🔁 toggle with an optional comment, and the embedded
// original shown inside a repost.
import { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { api } from '../utils/api'
import { useAuth } from '../utils/AuthContext'
import { markdownExcerpt } from '../utils/markdown'
import { ErrorBox, TimeAgo } from './ui'
import MediaGallery from './MediaGallery'

/** Repost toggle. On a repost it acts on the original, like the backend. */
export function RepostButton({ post, onReposted }) {
  const { t } = useTranslation()
  const { user } = useAuth()
  const navigate = useNavigate()
  const target = post.repost_of || post
  const [reposted, setReposted] = useState(target.reposted)
  const [count, setCount] = useState(target.repost_count)
  const [open, setOpen] = useState(false)
  const [comment, setComment] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState(null)

  // A repost whose original was deleted can't be reposted
  if (post.repost_of_id && !post.repost_of) return null

  const click = async () => {
    if (!user) return navigate('/login')
    if (!reposted) return setOpen((o) => !o)
    setBusy(true)
    try {
      await api.unrepost(target.post_id)
      setReposted(false)
      setCount((c) => c - 1)
    } catch (err) {
      setError(err)
    } finally {
      setBusy(false)
    }
  }

  const submit = async (e) => {
    e.preventDefault()
    setBusy(true)
    setError(null)
    try {
      const created = await api.repost(target.post_id, { body: comment })
      setReposted(true)
      setCount((c) => c + 1)
      setOpen(false)
      setComment('')
      onReposted?.(created)
    } catch (err) {
      setError(err)
    } finally {
      setBusy(false)
    }
  }

  return (
    <span className="relative inline-flex">
      <button type="button" onClick={click} disabled={busy} aria-pressed={reposted}
        aria-label={reposted ? t('reposts.undo') : t('reposts.repost')}
        className={`inline-flex items-center gap-1 rounded-md px-1.5 py-0.5 text-xs transition hover:bg-slate-100 ${
          reposted ? 'font-medium text-emerald-700' : 'text-slate-500'}`}>
        <span aria-hidden="true" className="text-sm">🔁</span>
        <span className="tabular-nums">{count}</span>
      </button>
      {(open || error) && (
        <form onSubmit={submit}
          className="absolute left-0 top-full z-10 mt-1 w-72 space-y-2 rounded-lg border border-slate-200 bg-surface p-3 shadow-lg">
          <ErrorBox error={error} />
          <textarea className="input min-h-16 text-sm" maxLength={20000} placeholder={t('reposts.commentPlaceholder')}
            aria-label={t('reposts.comment')} value={comment} onChange={(e) => setComment(e.target.value)} />
          <div className="flex justify-end gap-2">
            <button type="button" className="btn-ghost px-2 py-1 text-xs" onClick={() => { setOpen(false); setError(null) }}>
              {t('common.cancel')}
            </button>
            <button type="submit" className="btn-primary px-3 py-1 text-xs" disabled={busy}>{t('reposts.repost')}</button>
          </div>
        </form>
      )}
    </span>
  )
}

/** The original post inside a repost, or a note that it was removed. */
export function EmbeddedPost({ original }) {
  const { t } = useTranslation()
  if (!original) {
    return <p className="mt-2 rounded-lg border border-dashed border-slate-300 p-3 text-sm text-slate-500">{t('reposts.removed')}</p>
  }
  return (
    <Link to={`/board/${original.post_id}`}
      className="mt-2 block rounded-lg border border-slate-200 p-3 transition hover:border-slate-300">
      <p className="text-xs text-slate-500">
        <span className="font-medium text-slate-600">{original.author?.display_name || t('common.anonymous')}</span>
        {' · '}<TimeAgo date={original.created_at} />
      </p>
      <p className="mt-1 font-medium text-slate-900">{original.title}</p>
      <p className="mt-0.5 line-clamp-2 text-sm text-slate-600">{markdownExcerpt(original.body)}</p>
      <MediaGallery compact media={original.media} />
    </Link>
  )
}
