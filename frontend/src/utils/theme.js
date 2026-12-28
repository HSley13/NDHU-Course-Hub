// Theme preference: "system" (follow the OS), "light", or "dark".
//
// The preference is stored per browser in localStorage. The resolved theme
// is applied as a "dark" class on <html>, which the palette in
// styles/index.css keys off. index.html runs the same logic inline before
// the app loads, so the page never flashes the wrong theme.

export const THEMES = ['system', 'light', 'dark']
const STORAGE_KEY = 'theme'
const DARK_QUERY = '(prefers-color-scheme: dark)'

export function getThemePreference() {
  try {
    const stored = localStorage.getItem(STORAGE_KEY)
    return THEMES.includes(stored) ? stored : 'system'
  } catch {
    return 'system' // storage blocked (private mode, etc.)
  }
}

export function systemPrefersDark() {
  return typeof window.matchMedia === 'function' && window.matchMedia(DARK_QUERY).matches
}

/** Resolves a preference to the theme actually shown. */
export function resolveTheme(preference, prefersDark = systemPrefersDark()) {
  if (preference === 'dark' || preference === 'light') return preference
  return prefersDark ? 'dark' : 'light'
}

export function applyTheme(preference) {
  document.documentElement.classList.toggle('dark', resolveTheme(preference) === 'dark')
}

export function setThemePreference(preference) {
  try {
    if (preference === 'system') localStorage.removeItem(STORAGE_KEY)
    else localStorage.setItem(STORAGE_KEY, preference)
  } catch {
    // Not persisted, but still applied for this page view
  }
  applyTheme(preference)
}

/** Calls onChange when the OS theme flips; returns an unsubscribe function. */
export function watchSystemTheme(onChange) {
  if (typeof window.matchMedia !== 'function') return () => {}
  const mql = window.matchMedia(DARK_QUERY)
  mql.addEventListener('change', onChange)
  return () => mql.removeEventListener('change', onChange)
}
