import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import Markdown from './Markdown'

/**
 * Textarea with a Write / Preview toggle for Markdown content.
 * Accepts the usual textarea props (id, rows, required, placeholder, …);
 * `onChange` receives the new string.
 */
export default function MarkdownEditor({ value, onChange, rows = 4, className = '', ...textareaProps }) {
  const { t } = useTranslation()
  const [preview, setPreview] = useState(false)

  const tab = (active) =>
    `rounded-md px-2.5 py-1 text-xs font-medium transition ${
      active ? 'bg-slate-100 text-slate-900' : 'text-slate-500 hover:text-slate-800'
    }`

  return (
    <div className={className}>
      <div className="mb-1.5 flex items-center gap-1" role="tablist">
        <button type="button" role="tab" aria-selected={!preview} className={tab(!preview)} onClick={() => setPreview(false)}>
          {t('markdown.write')}
        </button>
        <button type="button" role="tab" aria-selected={preview} className={tab(preview)} onClick={() => setPreview(true)}>
          {t('markdown.preview')}
        </button>
        <span className="ml-auto text-xs text-slate-400">{t('markdown.hint')}</span>
      </div>
      {preview && (
        <div className="input overflow-auto" style={{ minHeight: `${rows * 1.5 + 1}rem` }} role="tabpanel">
          {value.trim() ? <Markdown>{value}</Markdown> : <p className="text-slate-400">{t('markdown.nothing')}</p>}
        </div>
      )}
      {/* Kept mounted while previewing so `required` still validates; if it
          fails, jump back to Write so the browser can point at the field. */}
      <textarea
        className="input"
        rows={rows}
        value={value}
        hidden={preview}
        onChange={(e) => onChange(e.target.value)}
        onInvalid={() => setPreview(false)}
        {...textareaProps}
      />
    </div>
  )
}
