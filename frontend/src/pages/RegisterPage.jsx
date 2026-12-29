import { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { api } from '../utils/api'
import { useAuth } from '../utils/AuthContext'
import { useAsync } from '../utils/useAsync'
import { localized } from '../i18n'
import { ErrorBox } from '../components/ui'
import { parseStudentEmail, yearOfStudy } from '../utils/studentId'

export default function RegisterPage() {
  const { t } = useTranslation()
  const { register } = useAuth()
  const navigate = useNavigate()
  const [form, setForm] = useState({
    email: '', username: '', display_name: '', password: '',
    department_id: '', year_of_study: '', program_id: '',
  })
  const [error, setError] = useState(null)
  const [busy, setBusy] = useState(false)

  const departments = useAsync(() => api.departments(), [])
  const programs = useAsync(
    () => (form.department_id ? api.programs(form.department_id) : Promise.resolve([])),
    [form.department_id],
  )

  const set = (field) => (e) => setForm({ ...form, [field]: e.target.value })
  const student = parseStudentEmail(form.email)
  const emailInvalid = Boolean(form.email) && !student

  // A valid student ID fills in department and year (still editable)
  const setEmail = (e) => {
    const email = e.target.value
    const id = parseStudentEmail(email)
    const dept = id && departments.data?.find((d) => d.student_id_code === id.deptCode)
    setForm((f) => ({
      ...f,
      email,
      ...(dept && !f.department_id ? { department_id: dept.department_id, program_id: '' } : {}),
      ...(id && !f.year_of_study ? { year_of_study: String(yearOfStudy(id.entryYear) || '') } : {}),
    }))
  }

  const submit = async (e) => {
    e.preventDefault()
    if (emailInvalid) return
    setBusy(true)
    setError(null)
    try {
      await register({
        email: form.email,
        username: form.username,
        display_name: form.display_name,
        password: form.password,
        department_id: form.department_id || null,
        year_of_study: form.year_of_study ? Number(form.year_of_study) : null,
      })
      // Registration logs the user in, so we can enroll right away
      if (form.program_id) await api.enroll(form.program_id)
      navigate('/progress', { replace: true })
    } catch (err) {
      setError(err)
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="mx-auto max-w-md">
      <h1 className="mb-6 text-center text-2xl font-semibold">{t('auth.registerTitle')}</h1>
      <form onSubmit={submit} className="card space-y-4">
        <ErrorBox error={error} />
        <div>
          <label className="label" htmlFor="email">{t('auth.email')}</label>
          <input id="email" type="email" required autoComplete="email" className="input"
            placeholder="411321001@gms.ndhu.edu.tw" value={form.email} onChange={setEmail}
            aria-invalid={emailInvalid || undefined} aria-describedby="email-hint" />
          <p id="email-hint" className={`mt-1 text-xs ${emailInvalid ? 'text-red-600' : 'text-slate-500'}`}>
            {emailInvalid
              ? t('auth.emailDomainError')
              : student
                ? `✓ ${t('auth.detected', { degree: t(`auth.degrees.${student.degree}`), year: student.entryYear })}`
                : t('auth.emailHint')}
          </p>
        </div>
        <div className="grid gap-4 sm:grid-cols-2">
          <div>
            <label className="label" htmlFor="username">{t('auth.username')}</label>
            <input id="username" required maxLength={50} autoComplete="username" className="input"
              value={form.username} onChange={set('username')} />
          </div>
          <div>
            <label className="label" htmlFor="display_name">
              {t('auth.displayName')} <span className="font-normal text-slate-400">({t('common.optional')})</span>
            </label>
            <input id="display_name" maxLength={100} className="input"
              value={form.display_name} onChange={set('display_name')} />
          </div>
        </div>
        <div>
          <label className="label" htmlFor="password">{t('auth.password')}</label>
          <input id="password" type="password" required minLength={8} maxLength={72}
            autoComplete="new-password" className="input" value={form.password} onChange={set('password')} />
          <p className="mt-1 text-xs text-slate-500">{t('auth.passwordHint')}</p>
        </div>
        <div className="grid gap-4 sm:grid-cols-2">
          <div>
            <label className="label" htmlFor="department">{t('auth.department')}</label>
            <select id="department" className="input" value={form.department_id}
              onChange={(e) => setForm({ ...form, department_id: e.target.value, program_id: '' })}>
              <option value="">{t('common.none')}</option>
              {departments.data?.map((d) => (
                <option key={d.department_id} value={d.department_id}>{localized(d, 'name')}</option>
              ))}
            </select>
          </div>
          <div>
            <label className="label" htmlFor="year">{t('auth.year')}</label>
            <select id="year" className="input" value={form.year_of_study} onChange={set('year_of_study')}>
              <option value="">—</option>
              {[1, 2, 3, 4, 5, 6].map((y) => (
                <option key={y} value={y}>{t('common.yearN', { n: y })}</option>
              ))}
            </select>
          </div>
        </div>
        {form.department_id && (
          <div>
            <label className="label" htmlFor="program">
              {t('auth.program')} <span className="font-normal text-slate-400">({t('common.optional')})</span>
            </label>
            <select id="program" className="input" value={form.program_id} onChange={set('program_id')}>
              <option value="">{t('common.none')}</option>
              {programs.data?.map((p) => (
                <option key={p.program_id} value={p.program_id}>{localized(p, 'name')}</option>
              ))}
            </select>
          </div>
        )}
        <button type="submit" className="btn-primary w-full" disabled={busy || emailInvalid}>
          {busy ? t('common.loading') : t('nav.register')}
        </button>
        <p className="text-center text-sm text-slate-500">
          {t('auth.haveAccount')} <Link to="/login" className="font-medium text-accent hover:underline">{t('nav.login')}</Link>
        </p>
      </form>
    </div>
  )
}
