// i18next setup: English + Traditional Chinese.
//
// The language is detected from localStorage (last choice) and then the
// browser. When a user logs in, their stored preferred_language wins
// (see AuthContext), and toggling the language saves it back to the server.
import i18n from 'i18next'
import { initReactI18next } from 'react-i18next'
import LanguageDetector from 'i18next-browser-languagedetector'

import en from './en.json'
import zh from './zh.json'

i18n
  .use(LanguageDetector)
  .use(initReactI18next)
  .init({
    resources: { en: { translation: en }, zh: { translation: zh } },
    supportedLngs: ['en', 'zh'],
    nonExplicitSupportedLngs: true, // zh-TW / zh-Hant → zh
    fallbackLng: 'en',
    interpolation: { escapeValue: false }, // React already escapes
    detection: {
      order: ['localStorage', 'navigator'],
      lookupLocalStorage: 'lang',
      caches: ['localStorage'],
    },
  })

// Keep <html lang> in sync for screen readers and CJK font selection
const setHtmlLang = (lng) => {
  document.documentElement.lang = lng === 'zh' ? 'zh-Hant' : 'en'
}
setHtmlLang(i18n.resolvedLanguage)
i18n.on('languageChanged', setHtmlLang)

/** Current UI language, normalized to "en" | "zh". */
export const currentLang = () => (i18n.resolvedLanguage === 'zh' ? 'zh' : 'en')

/** The language not currently shown — used to display bilingual subtitles. */
export const otherLang = () => (currentLang() === 'zh' ? 'en' : 'zh')

/**
 * Picks the localized field from bilingual API data, e.g.
 * localized(course, 'name') → course.name_zh when the UI is in Chinese.
 */
export function localized(obj, field, lang = currentLang()) {
  if (!obj) return ''
  return obj[`${field}_${lang}`] || obj[`${field}_en`] || ''
}

export default i18n
