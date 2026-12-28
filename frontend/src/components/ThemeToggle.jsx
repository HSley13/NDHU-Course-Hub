import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { THEMES, applyTheme, getThemePreference, setThemePreference, watchSystemTheme } from '../utils/theme'

const ICONS = { system: '◐', light: '☀', dark: '☾' }

/** Header button cycling the theme preference: system → light → dark. */
export default function ThemeToggle() {
  const { t } = useTranslation()
  const [preference, setPreference] = useState(getThemePreference)

  // While following the OS, re-apply when the OS theme changes
  useEffect(() => {
    if (preference !== 'system') return undefined
    return watchSystemTheme(() => applyTheme('system'))
  }, [preference])

  const next = () => {
    const value = THEMES[(THEMES.indexOf(preference) + 1) % THEMES.length]
    setThemePreference(value)
    setPreference(value)
  }

  const label = t('theme.label', { theme: t(`theme.${preference}`) })
  return (
    <button type="button" onClick={next} className="btn-ghost px-2.5" title={label} aria-label={label}>
      <span aria-hidden="true" className="text-base leading-none">{ICONS[preference]}</span>
    </button>
  )
}
