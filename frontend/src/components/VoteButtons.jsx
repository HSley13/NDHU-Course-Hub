import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { api } from '../utils/api'
import { useAuth } from '../utils/AuthContext'

/**
 * Up/down vote control for a post or comment.
 *
 * Clicking the active arrow again removes the vote. The API returns 409 for
 * a repeated same-direction vote, so removal goes through DELETE /votes/{id}
 * (the id comes from the vote summary endpoint).
 */
export default function VoteButtons({ targetType, targetId, score: initialScore, userVote: initialVote, vertical }) {
  const { user } = useAuth()
  const navigate = useNavigate()
  const [score, setScore] = useState(initialScore)
  const [userVote, setUserVote] = useState(initialVote)
  const [busy, setBusy] = useState(false)

  const cast = async (value) => {
    if (!user) return navigate('/login')
    setBusy(true)
    try {
      if (userVote === value) {
        const summary = await api.voteSummary(targetType, targetId)
        if (summary.user_vote_id) await api.removeVote(summary.user_vote_id)
        setScore((s) => s - value)
        setUserVote(0)
      } else {
        await api.vote(targetType, targetId, value)
        setScore((s) => s - userVote + value) // undo the old vote, apply the new one
        setUserVote(value)
      }
    } finally {
      setBusy(false)
    }
  }

  const arrow = (value, label, symbol) => (
    <button
      type="button"
      aria-label={label}
      aria-pressed={userVote === value}
      disabled={busy}
      onClick={() => cast(value)}
      className={`rounded-md px-1.5 text-base leading-none transition hover:bg-slate-100 ${
        userVote === value ? (value > 0 ? 'text-brand-700' : 'text-rose-600') : 'text-slate-400'
      }`}
    >
      {symbol}
    </button>
  )

  return (
    <div className={`flex items-center gap-1 ${vertical ? 'flex-col' : ''}`}>
      {arrow(1, 'Upvote', '▲')}
      <span className="min-w-6 text-center text-sm font-semibold tabular-nums text-slate-700">{score}</span>
      {arrow(-1, 'Downvote', '▼')}
    </div>
  )
}
