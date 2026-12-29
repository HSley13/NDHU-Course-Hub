// Category management on the board: any student can add a category; a
// moderator can delete the selected one, moving its posts elsewhere.
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { api } from '../utils/api'
import { localized } from '../i18n'
import { ErrorBox } from './ui'

export function NewCategoryForm({ onCreated }) {
  const { t } = useTranslation()
  const [open, setOpen] = useState(false)
  const [form, setForm] = useState({ name_en: '', name_zh: '', description: '' })
  const [error, setError] = useState(null)
  const [busy, setBusy] = useState(false)
  const set = (field) => (e) => setForm({ ...form, [field]: e.target.value })

  if (!open) {
    return (
      <button type="button" className="btn-ghost w-full justify-start text-sm" onClick={() => setOpen(true)}>
        + {t('categories.new')}
      </button>
    )
  }

  const submit = async (e) => {
    e.preventDefault()
    setBusy(true)
    setError(null)
    try {
      const created = await api.createCategory(form)
      setForm({ name_en: '', name_zh: '', description: '' })
      setOpen(false)
      onCreated(created)
    } catch (err) {
      setError(err)
    } finally {
      setBusy(false)
    }
  }

  return (
    <form onSubmit={submit} className="space-y-2 border-t border-slate-100 p-2 pt-3">
      <ErrorBox error={error} />
      <input className="input" maxLength={40} placeholder={t('categories.nameEn')} aria-label={t('categories.nameEn')}
        value={form.name_en} onChange={set('name_en')} />
      <input className="input" maxLength={40} placeholder={t('categories.nameZh')} aria-label={t('categories.nameZh')}
        value={form.name_zh} onChange={set('name_zh')} />
      <input className="input" maxLength={300} placeholder={t('categories.description')}
        aria-label={t('categories.description')} value={form.description} onChange={set('description')} />
      <p className="text-xs text-slate-500">{t('categories.hint')}</p>
      <div className="flex gap-2">
        <button type="submit" className="btn-primary" disabled={busy || !(form.name_en.trim() || form.name_zh.trim())}>
          {t('categories.create')}
        </button>
        <button type="button" className="btn-ghost" onClick={() => setOpen(false)}>{t('common.cancel')}</button>
      </div>
    </form>
  )
}

export function DeleteCategory({ category, categories, onDeleted }) {
  const { t } = useTranslation()
  const [moveTo, setMoveTo] = useState('')
  const [error, setError] = useState(null)
  const others = categories.filter((c) => c.category_id !== category.category_id)

  const remove = async () => {
    if (!window.confirm(t('categories.confirmDelete', { name: localized(category, 'name') }))) return
    setError(null)
    try {
      await api.deleteCategory(category.category_id, moveTo || undefined)
      onDeleted()
    } catch (err) {
      setError(err)
    }
  }

  return (
    <div className="mb-4 space-y-2 rounded-lg border border-red-200 p-3 text-sm">
      <ErrorBox error={error} />
      <div className="flex flex-col gap-2 sm:flex-row sm:items-center">
        <label htmlFor="move-to" className="text-slate-600">{t('categories.moveTo')}</label>
        <select id="move-to" className="input sm:w-56" value={moveTo} onChange={(e) => setMoveTo(e.target.value)}>
          <option value="">{t('categories.noMove')}</option>
          {others.map((c) => (
            <option key={c.category_id} value={c.category_id}>{localized(c, 'name')}</option>
          ))}
        </select>
        <button type="button" className="btn-ghost text-red-600" onClick={remove}>{t('categories.delete')}</button>
      </div>
    </div>
  )
}
