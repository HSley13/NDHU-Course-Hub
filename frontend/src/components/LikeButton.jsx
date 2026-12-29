// ♥ like toggle for a post or comment. Updates optimistically, then takes
// the like count from the server's answer; rolls back if the request fails.
// Logged-out visitors are sent to log in.
import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { api } from '../utils/api'
import { useAuth } from '../utils/AuthContext'

export default function LikeButton({ targetType, targetId, liked: initialLiked, count: initialCount, small }) {
  const { t } = useTranslation()
  const { user } = useAuth()
  const navigate = useNavigate()
  const [liked, setLiked] = useState(initialLiked)
  const [count, setCount] = useState(initialCount)
  const [busy, setBusy] = useState(false)

  const toggle = async () => {
    if (!user) return navigate('/login')
    const next = !liked
    setLiked(next)
    setCount((c) => c + (next ? 1 : -1))
    setBusy(true)
    try {
      const res = await (next ? api.like(targetType, targetId) : api.unlike(targetType, targetId))
      setCount(res.like_count)
    } catch {
      setLiked(!next)
      setCount((c) => c + (next ? -1 : 1))
    } finally {
      setBusy(false)
    }
  }

  return (
    <button type="button" onClick={toggle} disabled={busy} aria-pressed={liked}
      aria-label={liked ? t('likes.unlike') : t('likes.like')}
      className={`inline-flex items-center gap-1 rounded-md px-1.5 py-0.5 transition hover:bg-slate-100 ${
        small ? 'text-xs' : 'text-sm'} ${liked ? 'text-rose-600' : 'text-slate-500'}`}>
      <span aria-hidden="true" className={small ? 'text-sm' : 'text-lg'}>{liked ? '♥' : '♡'}</span>
      <span className="tabular-nums">{count}</span>
    </button>
  )
}
