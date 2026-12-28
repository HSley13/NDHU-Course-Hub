// Rating display and input for the 1–5 review scales.

/** Read-only meter: a 1–5 value as filled dots, plus the number. */
export function RatingMeter({ label, value }) {
  const filled = value ? Math.round(value) : 0
  return (
    <div className="flex items-center gap-2 text-sm">
      <span className="w-20 shrink-0 text-slate-500">{label}</span>
      <span className="flex gap-0.5" aria-hidden="true">
        {[1, 2, 3, 4, 5].map((n) => (
          <span key={n} className={`h-2.5 w-5 rounded-full ${n <= filled ? 'bg-brand-600' : 'bg-slate-200'}`} />
        ))}
      </span>
      <span className="w-8 font-medium tabular-nums text-slate-700">{value ? value.toFixed(1) : '—'}</span>
    </div>
  )
}

/** 1–5 segmented input; `value` is a number or null. */
export function RatingInput({ label, value, onChange, name }) {
  return (
    <fieldset>
      <legend className="label">{label}</legend>
      <div className="flex gap-1">
        {[1, 2, 3, 4, 5].map((n) => (
          <label key={n}
            className={`flex h-9 w-9 cursor-pointer items-center justify-center rounded-lg border text-sm font-medium transition ${
              value === n ? 'border-brand-700 bg-brand-700 text-white' : 'border-slate-300 bg-surface text-slate-600 hover:bg-slate-50'
            }`}>
            <input type="radio" name={name} value={n} checked={value === n} onChange={() => onChange(n)} className="sr-only" required />
            {n}
          </label>
        ))}
      </div>
    </fieldset>
  )
}
