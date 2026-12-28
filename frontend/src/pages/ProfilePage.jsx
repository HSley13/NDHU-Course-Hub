import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { api } from '../utils/api'
import { useAsync } from '../utils/useAsync'
import { useAuth } from '../utils/AuthContext'
import { localized } from '../i18n'
import { ErrorBox, Loading, LoginPrompt, PageTitle } from '../components/ui'

export default function ProfilePage() {
  const { t, i18n } = useTranslation()
  const { user, setUser, loading } = useAuth()
  const navigate = useNavigate()
  const departments = useAsync(() => api.departments(), [])
  const [form, setForm] = useState(null)
  const [status, setStatus] = useState({ busy: false, error: null, saved: false })

  if (loading) return <Loading />
  if (!user) return <LoginPrompt />

  // Initialize the form lazily from the loaded user
  const f = form || {
    display_name: user.display_name,
    department_id: user.department_id || '',
    year_of_study: user.year_of_study || '',
  }
  const set = (field) => (e) => setForm({ ...f, [field]: e.target.value })

  const submit = async (e) => {
    e.preventDefault()
    setStatus({ busy: true, error: null, saved: false })
    try {
      const updated = await api.updateMe({
        display_name: f.display_name,
        department_id: f.department_id || null,
        year_of_study: f.year_of_study ? Number(f.year_of_study) : null,
      })
      setUser(updated)
      setStatus({ busy: false, error: null, saved: true })
    } catch (err) {
      setStatus({ busy: false, error: err, saved: false })
    }
  }

  const deactivate = async () => {
    if (!window.confirm(t('profile.confirmDeactivate'))) return
    await api.deactivate()
    setUser(null)
    navigate('/')
  }

  return (
    <div className="mx-auto max-w-lg">
      <PageTitle>{t('profile.title')}</PageTitle>
      <form onSubmit={submit} className="card space-y-4">
        <div className="text-sm text-slate-500">
          <p className="font-medium text-slate-800">@{user.username} · {user.email}</p>
          <p>{t('profile.memberSince', { date: new Date(user.created_at).toLocaleDateString(i18n.resolvedLanguage === 'zh' ? 'zh-TW' : 'en') })}</p>
        </div>
        <ErrorBox error={status.error} />
        {status.saved && <p className="rounded-lg bg-brand-50 px-3 py-2 text-sm text-accent-strong" role="status">{t('profile.saved')}</p>}
        <div>
          <label className="label" htmlFor="display_name">{t('auth.displayName')}</label>
          <input id="display_name" required maxLength={100} className="input" value={f.display_name} onChange={set('display_name')} />
        </div>
        <div className="grid gap-4 sm:grid-cols-2">
          <div>
            <label className="label" htmlFor="department">{t('auth.department')}</label>
            <select id="department" className="input" value={f.department_id} onChange={set('department_id')}>
              <option value="">{t('common.none')}</option>
              {departments.data?.map((d) => (
                <option key={d.department_id} value={d.department_id}>{localized(d, 'name')}</option>
              ))}
            </select>
          </div>
          <div>
            <label className="label" htmlFor="year">{t('auth.year')}</label>
            <select id="year" className="input" value={f.year_of_study} onChange={set('year_of_study')}>
              <option value="">—</option>
              {[1, 2, 3, 4, 5, 6].map((y) => <option key={y} value={y}>{t('common.yearN', { n: y })}</option>)}
            </select>
          </div>
        </div>
        <div className="flex justify-end">
          <button type="submit" className="btn-primary" disabled={status.busy}>{status.busy ? t('common.saving') : t('common.save')}</button>
        </div>
      </form>

      <div className="mt-8 text-center">
        <button className="text-sm text-red-600 hover:underline" onClick={deactivate}>{t('profile.deactivate')}</button>
      </div>
    </div>
  )
}
