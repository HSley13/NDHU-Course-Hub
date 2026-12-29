// Choose photos/videos for a post or comment. Files upload as soon as they
// are picked; the parent gets the uploaded items (with media_id) and sends
// their IDs when publishing. Removing one deletes the pending upload.
import { useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { api } from '../utils/api'
import { ACCEPT, mediaProblem } from '../utils/media'

export default function MediaPicker({ value, onChange, onUploadingChange, max }) {
  const { t } = useTranslation()
  const input = useRef(null)
  const [uploading, setUploading] = useState(0)
  const [problems, setProblems] = useState([])

  const pick = async (e) => {
    const files = [...e.target.files]
    e.target.value = '' // allow picking the same file again
    const room = max - value.length
    const errors = files.length > room ? [t('media.tooMany', { max })] : []
    const ok = []
    for (const file of files.slice(0, room)) {
      const problem = mediaProblem(file)
      if (problem) errors.push(`${file.name}: ${t(problem)}`)
      else ok.push(file)
    }
    setProblems(errors)
    if (ok.length === 0) return

    setUploading((n) => n + ok.length)
    onUploadingChange?.(true)
    let items = value
    for (const file of ok) {
      try {
        items = [...items, await api.uploadMedia(file)]
        onChange(items)
      } catch (err) {
        setProblems((p) => [...p, `${file.name}: ${err.message}`])
      } finally {
        setUploading((n) => n - 1)
      }
    }
    onUploadingChange?.(false)
  }

  const remove = (item) => {
    onChange(value.filter((m) => m.media_id !== item.media_id))
    api.deleteUpload(item.media_id).catch(() => {}) // best effort; unposted uploads are capped anyway
  }

  return (
    <div className="space-y-2">
      {value.length > 0 && (
        <ul className="flex flex-wrap gap-2">
          {value.map((m) => (
            <li key={m.media_id} className="relative h-20 w-20 overflow-hidden rounded-lg bg-slate-100">
              {m.kind === 'video'
                ? <video src={m.url} muted preload="metadata" className="h-full w-full object-cover" />
                : <img src={m.url} alt="" className="h-full w-full object-cover" />}
              <button type="button" onClick={() => remove(m)} aria-label={t('media.remove')}
                className="absolute right-1 top-1 rounded-full bg-black/60 px-1.5 text-xs text-white">✕</button>
            </li>
          ))}
        </ul>
      )}
      <div className="flex items-center gap-3">
        <button type="button" className="btn-ghost px-2 py-1 text-sm" disabled={value.length >= max}
          onClick={() => input.current.click()}>
          📷 {t('media.add')}
        </button>
        <input ref={input} type="file" accept={ACCEPT} multiple hidden onChange={pick}
          aria-label={t('media.add')} data-testid="media-input" />
        {uploading > 0 && <span className="text-xs text-slate-500" role="status">{t('media.uploading', { count: uploading })}</span>}
        <span className="text-xs text-slate-400">{t('media.limits', { max })}</span>
      </div>
      {problems.length > 0 && (
        <ul className="text-xs text-red-600" role="alert">
          {problems.map((p, i) => <li key={i}>{p}</li>)}
        </ul>
      )}
    </div>
  )
}
