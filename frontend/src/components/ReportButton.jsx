import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { api } from '../utils/api'
import { useAuth } from '../utils/AuthContext'
import { ErrorBox } from './ui'

const REASONS = ['spam', 'harassment', 'inappropriate_content', 'misinformation', 'off_topic', 'other']

/** "Report" link that expands into an inline moderation report form. */
export default function ReportButton({ targetType, targetId }) {
  const { t } = useTranslation()
  const { user } = useAuth()
  const [open, setOpen] = useState(false)
  const [reason, setReason] = useState('spam')
  const [description, setDescription] = useState('')
  const [sent, setSent] = useState(false)
  const [error, setError] = useState(null)

  if (!user) return null
  if (sent) return <span className="text-xs text-slate-500">{t('board.reportSent')}</span>
  if (!open) {
    return (
      <button className="text-xs text-slate-400 hover:text-rose-600" onClick={() => setOpen(true)}>
        {t('board.report')}
      </button>
    )
  }

  const submit = async (e) => {
    e.preventDefault()
    setError(null)
    try {
      await api.report({ target_type: targetType, target_id: targetId, reason, description: description || null })
      setSent(true)
    } catch (err) {
      setError(err)
    }
  }

  return (
    <form onSubmit={submit} className="mt-2 w-full space-y-2 rounded-lg border border-slate-200 bg-slate-50 p-3">
      <p className="text-sm font-medium">{t('board.reportTitle')}</p>
      <ErrorBox error={error} />
      <select className="input" value={reason} onChange={(e) => setReason(e.target.value)} aria-label={t('board.reportTitle')}>
        {REASONS.map((r) => <option key={r} value={r}>{t(`board.reasons.${r}`)}</option>)}
      </select>
      <textarea className="input" rows={2} placeholder={t('board.reportDetails')}
        value={description} onChange={(e) => setDescription(e.target.value)} />
      <div className="flex justify-end gap-2">
        <button type="button" className="btn-secondary" onClick={() => setOpen(false)}>{t('common.cancel')}</button>
        <button type="submit" className="btn-primary">{t('common.submit')}</button>
      </div>
    </form>
  )
}
