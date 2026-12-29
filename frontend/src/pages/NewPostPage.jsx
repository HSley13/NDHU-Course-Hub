import { useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { api } from '../utils/api'
import { useAsync } from '../utils/useAsync'
import { useAuth } from '../utils/AuthContext'
import { currentLang, localized } from '../i18n'
import { ErrorBox, Loading, LoginPrompt, PageTitle } from '../components/ui'
import MarkdownEditor from '../components/MarkdownEditor'
import MediaPicker from '../components/MediaPicker'

const ACADEMICS_CATEGORY = 5 // "Academics" — default when posting about a course

export default function NewPostPage() {
  const { t } = useTranslation()
  const { user, loading } = useAuth()
  const navigate = useNavigate()
  const [params] = useSearchParams()
  const courseCode = params.get('course_code') || ''

  const categories = useAsync(() => api.categories(), [])
  const [form, setForm] = useState({
    category_id: courseCode ? ACADEMICS_CATEGORY : '',
    title: '',
    body: '',
    course_code: courseCode,
    is_anonymous: false,
  })
  const [media, setMedia] = useState([])
  const [uploading, setUploading] = useState(false)
  const [error, setError] = useState(null)
  const [busy, setBusy] = useState(false)

  if (loading) return <Loading />
  if (!user) return <LoginPrompt />

  const set = (field) => (e) =>
    setForm({ ...form, [field]: e.target.type === 'checkbox' ? e.target.checked : e.target.value })

  const submit = async (e) => {
    e.preventDefault()
    setBusy(true)
    setError(null)
    try {
      const post = await api.createPost({
        ...form,
        category_id: Number(form.category_id),
        course_code: form.course_code || null,
        language: currentLang(),
        media_ids: media.map((m) => m.media_id),
      })
      navigate(`/board/${post.post_id}`)
    } catch (err) {
      setError(err)
      setBusy(false)
    }
  }

  return (
    <div className="mx-auto max-w-2xl">
      <PageTitle>{t('board.newPost')}</PageTitle>
      <form onSubmit={submit} className="card space-y-4">
        <ErrorBox error={error} />
        <div className="grid gap-4 sm:grid-cols-2">
          <div>
            <label className="label" htmlFor="category">{t('board.category')}</label>
            <select id="category" required className="input" value={form.category_id} onChange={set('category_id')}>
              <option value="">—</option>
              {categories.data?.map((c) => (
                <option key={c.category_id} value={c.category_id}>{localized(c, 'name')}</option>
              ))}
            </select>
          </div>
          <div>
            <label className="label" htmlFor="course_code">
              {t('board.linkCourse')} <span className="font-normal text-slate-400">({t('common.optional')})</span>
            </label>
            <input id="course_code" className="input font-mono uppercase" placeholder={t('board.linkCourseHint')}
              value={form.course_code} onChange={set('course_code')} />
          </div>
        </div>
        <div>
          <label className="label" htmlFor="title">{t('board.postTitle')}</label>
          <input id="title" required maxLength={300} className="input" value={form.title} onChange={set('title')} />
        </div>
        <div>
          <label className="label" htmlFor="body">{t('board.body')}</label>
          <MarkdownEditor id="body" required={media.length === 0} rows={8} value={form.body}
            onChange={(body) => setForm({ ...form, body })} />
          {media.length > 0 && <p className="mt-1 text-xs text-slate-500">{t('media.bodyOptional')}</p>}
        </div>
        <MediaPicker value={media} onChange={setMedia} onUploadingChange={setUploading} max={10} />
        <div className="flex flex-wrap items-center justify-between gap-3">
          <label className="flex items-center gap-2 text-sm text-slate-600">
            <input type="checkbox" checked={form.is_anonymous} onChange={set('is_anonymous')} />
            {t('common.postAnonymously')}
          </label>
          <button type="submit" className="btn-primary" disabled={busy || uploading}>{busy ? t('common.saving') : t('board.publish')}</button>
        </div>
      </form>
    </div>
  )
}
