import { useMemo, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { api } from '../utils/api'
import { useAsync } from '../utils/useAsync'
import { useAuth } from '../utils/AuthContext'
import { ErrorBox, Loading, TimeAgo } from '../components/ui'
import LikeButton from '../components/LikeButton'
import { EmbeddedPost, RepostButton } from '../components/Repost'
import MediaPicker from '../components/MediaPicker'
import MediaGallery from '../components/MediaGallery'
import ReportButton from '../components/ReportButton'
import Markdown from '../components/Markdown'
import { BookmarkButton } from '../components/ToggleButtons'
import MarkdownEditor from '../components/MarkdownEditor'
import { PostMeta } from './BoardPage'

/** Turns the API's flat comment list into a tree via parent_comment_id. */
export function buildCommentTree(comments) {
  const byId = new Map(comments.map((c) => [c.comment_id, { ...c, replies: [] }]))
  const roots = []
  for (const c of byId.values()) {
    const parent = c.parent_comment_id && byId.get(c.parent_comment_id)
    if (parent) parent.replies.push(c)
    else roots.push(c)
  }
  return roots
}

export default function PostPage() {
  const { id } = useParams()
  const { t } = useTranslation()
  const { user } = useAuth()
  const navigate = useNavigate()
  const post = useAsync(() => api.post(id), [id, user?.user_id])
  const categories = useAsync(() => api.categories(), [])
  const [editing, setEditing] = useState(false)

  const tree = useMemo(() => buildCommentTree(post.data?.comments || []), [post.data])

  if (post.loading && !post.data) return <Loading />
  if (post.error) return <ErrorBox error={post.error} />
  const p = post.data
  const category = categories.data?.find((c) => c.category_id === p.category_id)

  const remove = async () => {
    if (!window.confirm(t('common.confirmDelete'))) return
    await api.deletePost(p.post_id)
    navigate('/board')
  }

  return (
    <div className="mx-auto max-w-3xl">
      <Link to="/board" className="mb-4 inline-block text-sm text-slate-500 hover:text-accent">← {t('board.title')}</Link>

      <article className="card">
        <div className="min-w-0">
          <PostMeta post={p} category={category} />
          {editing ? (
            <EditPostForm post={p} onDone={() => { setEditing(false); post.reload() }} onCancel={() => setEditing(false)} />
          ) : (
            <>
              {p.title && <h1 className="mt-2 text-xl font-semibold text-slate-900">{p.title}</h1>}
              {p.body && <Markdown className="mt-3">{p.body}</Markdown>}
              <MediaGallery media={p.media} />
              {p.repost_of_id && <EmbeddedPost original={p.repost_of} />}
              {p.updated_at !== p.created_at && <p className="mt-2 text-xs text-slate-400">({t('common.edited')})</p>}
              <div className="mt-4 flex flex-wrap items-center gap-2">
                <LikeButton targetType="post" targetId={p.post_id} liked={p.liked} count={p.like_count} key={`like-${p.post_id}`} />
                <RepostButton post={p} key={`rp-${p.post_id}`} />
                {p.is_mine && (
                  <>
                    <button className="btn-ghost" onClick={() => setEditing(true)}>{t('common.edit')}</button>
                    <button className="btn-ghost text-red-600" onClick={remove}>{t('common.delete')}</button>
                  </>
                )}
                <BookmarkButton postId={p.post_id} bookmarked={p.is_bookmarked} key={`bm-${p.post_id}`} />
                {!p.is_mine && <ReportButton targetType="post" targetId={p.post_id} />}
              </div>
            </>
          )}
        </div>
      </article>

      <section className="mt-6">
        <h2 className="mb-3 font-semibold">{t('board.comments', { count: p.comment_count })}</h2>
        {user ? (
          <CommentForm postId={p.post_id} onDone={post.reload} />
        ) : (
          <p className="card text-sm text-slate-500">
            <Link to="/login" className="text-accent hover:underline">{t('nav.login')}</Link> — {t('board.loginToComment')}
          </p>
        )}
        {tree.length === 0 ? (
          <p className="mt-4 text-sm text-slate-500">{t('board.noComments')}</p>
        ) : (
          <ul className="mt-4 space-y-3">
            {tree.map((c) => <CommentNode key={c.comment_id} comment={c} postId={p.post_id} onChange={post.reload} />)}
          </ul>
        )}
      </section>
    </div>
  )
}

function EditPostForm({ post, onDone, onCancel }) {
  const { t } = useTranslation()
  const [title, setTitle] = useState(post.title)
  const [body, setBody] = useState(post.body)
  const [error, setError] = useState(null)

  const submit = async (e) => {
    e.preventDefault()
    try {
      // A repost has no title; only its comment is editable
      await api.updatePost(post.post_id, post.repost_of_id ? { body } : { title, body })
      onDone()
    } catch (err) {
      setError(err)
    }
  }

  return (
    <form onSubmit={submit} className="mt-3 space-y-3">
      <ErrorBox error={error} />
      {!post.repost_of_id && (
        <input className="input" required maxLength={300} value={title} onChange={(e) => setTitle(e.target.value)} aria-label={t('board.postTitle')} />
      )}
      <MarkdownEditor required rows={6} value={body} onChange={setBody} aria-label={t('board.body')} />
      <div className="flex justify-end gap-2">
        <button type="button" className="btn-secondary" onClick={onCancel}>{t('common.cancel')}</button>
        <button type="submit" className="btn-primary">{t('common.save')}</button>
      </div>
    </form>
  )
}

function CommentForm({ postId, parentId, onDone, onCancel, autoFocus }) {
  const { t } = useTranslation()
  const [body, setBody] = useState('')
  const [media, setMedia] = useState([])
  const [uploading, setUploading] = useState(false)
  const [anonymous, setAnonymous] = useState(false)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState(null)

  const submit = async (e) => {
    e.preventDefault()
    setBusy(true)
    setError(null)
    try {
      await api.addComment(postId, {
        body, is_anonymous: anonymous, parent_comment_id: parentId ?? null, media_ids: media.map((m) => m.media_id),
      })
      setBody('')
      setMedia([])
      onDone()
    } catch (err) {
      setError(err)
    } finally {
      setBusy(false)
    }
  }

  return (
    <form onSubmit={submit} className="card space-y-2">
      <ErrorBox error={error} />
      <MarkdownEditor rows={parentId ? 2 : 3} required={media.length === 0} autoFocus={autoFocus}
        placeholder={t('board.writeComment')} value={body} onChange={setBody} aria-label={t('board.writeComment')} />
      <MediaPicker value={media} onChange={setMedia} onUploadingChange={setUploading} max={4} />
      <div className="flex flex-wrap items-center justify-between gap-2">
        <label className="flex items-center gap-2 text-sm text-slate-600">
          <input type="checkbox" checked={anonymous} onChange={(e) => setAnonymous(e.target.checked)} />
          {t('common.postAnonymously')}
        </label>
        <div className="flex gap-2">
          {onCancel && <button type="button" className="btn-secondary" onClick={onCancel}>{t('common.cancel')}</button>}
          <button type="submit" className="btn-primary" disabled={busy || uploading}>{parentId ? t('board.reply') : t('common.submit')}</button>
        </div>
      </div>
    </form>
  )
}

function CommentNode({ comment: c, postId, onChange }) {
  const { t } = useTranslation()
  const { user } = useAuth()
  const [replying, setReplying] = useState(false)
  const [editing, setEditing] = useState(false)
  const [body, setBody] = useState(c.body)

  const save = async (e) => {
    e.preventDefault()
    await api.updateComment(c.comment_id, body)
    setEditing(false)
    onChange()
  }

  const remove = async () => {
    if (!window.confirm(t('common.confirmDelete'))) return
    await api.deleteComment(c.comment_id)
    onChange()
  }

  return (
    <li>
      <div className="card py-3">
        {c.is_deleted ? (
          <p className="text-sm italic text-slate-400">{t('board.deletedComment')}</p>
        ) : (
          <>
            <div className="flex items-center gap-2 text-xs text-slate-500">
              <span className="font-medium text-slate-700">{c.author?.display_name || t('common.anonymous')}</span>
              <span>·</span>
              <TimeAgo date={c.created_at} />
            </div>
            {editing ? (
              <form onSubmit={save} className="mt-2 space-y-2">
                <MarkdownEditor rows={2} required value={body} onChange={setBody} aria-label={t('common.edit')} />
                <div className="flex justify-end gap-2">
                  <button type="button" className="btn-secondary" onClick={() => setEditing(false)}>{t('common.cancel')}</button>
                  <button type="submit" className="btn-primary">{t('common.save')}</button>
                </div>
              </form>
            ) : (
              <>
                {c.body && <Markdown className="mt-1 text-sm">{c.body}</Markdown>}
                <MediaGallery media={c.media} />
              </>
            )}
            <div className="mt-2 flex flex-wrap items-center gap-2">
              <LikeButton small targetType="comment" targetId={c.comment_id} liked={c.liked} count={c.like_count} />
              {user && <button className="btn-ghost px-2 py-1 text-xs" onClick={() => setReplying((r) => !r)}>{t('board.reply')}</button>}
              {c.is_mine && !editing && (
                <>
                  <button className="btn-ghost px-2 py-1 text-xs" onClick={() => setEditing(true)}>{t('common.edit')}</button>
                  <button className="btn-ghost px-2 py-1 text-xs text-red-600" onClick={remove}>{t('common.delete')}</button>
                </>
              )}
              {!c.is_mine && <ReportButton targetType="comment" targetId={c.comment_id} />}
            </div>
          </>
        )}
      </div>

      {replying && (
        <div className="mt-2 ml-6">
          <CommentForm postId={postId} parentId={c.comment_id} autoFocus
            onDone={() => { setReplying(false); onChange() }} onCancel={() => setReplying(false)} />
        </div>
      )}
      {c.replies.length > 0 && (
        <ul className="mt-2 ml-4 space-y-2 border-l-2 border-slate-200 pl-4">
          {c.replies.map((r) => <CommentNode key={r.comment_id} comment={r} postId={postId} onChange={onChange} />)}
        </ul>
      )}
    </li>
  )
}
