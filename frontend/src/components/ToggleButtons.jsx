// Save-post and follow-course toggles. Both update optimistically and roll
// back if the request fails; logged-out visitors are sent to log in.
import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { api } from '../utils/api'
import { useAuth } from '../utils/AuthContext'

function useToggle(initial, turnOn, turnOff, onChange) {
  const { user } = useAuth()
  const navigate = useNavigate()
  const [on, setOn] = useState(initial)
  const [busy, setBusy] = useState(false)

  const toggle = async () => {
    if (!user) return navigate('/login')
    const next = !on
    setOn(next)
    setBusy(true)
    try {
      await (next ? turnOn() : turnOff())
      onChange?.(next)
    } catch {
      setOn(!next) // roll back
    } finally {
      setBusy(false)
    }
  }
  return { on, busy, toggle }
}

export function BookmarkButton({ postId, bookmarked, onChange }) {
  const { t } = useTranslation()
  const { on, busy, toggle } = useToggle(
    bookmarked, () => api.saveBookmark(postId), () => api.removeBookmark(postId), onChange,
  )
  return (
    <button type="button" onClick={toggle} disabled={busy} aria-pressed={on}
      className={`btn-ghost px-2 py-1 text-xs ${on ? 'text-amber-700' : ''}`}>
      <span aria-hidden="true">{on ? '★' : '☆'}</span> {on ? t('saved.saved') : t('saved.save')}
    </button>
  )
}

export function FollowButton({ code, following, onChange }) {
  const { t } = useTranslation()
  const { on, busy, toggle } = useToggle(
    following, () => api.follow(code), () => api.unfollow(code), onChange,
  )
  return (
    <button type="button" onClick={toggle} disabled={busy} aria-pressed={on}
      className={on ? 'btn-secondary' : 'btn-primary'}>
      {on ? `✓ ${t('saved.following')}` : `+ ${t('saved.follow')}`}
    </button>
  )
}
