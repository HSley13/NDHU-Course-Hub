// Auth state shared across the app.
//
// On startup we ask the backend who we are (GET /auth/me); the JWT cookie
// is HTTP-only, so this is the only way the client can know. A logged-in
// user's preferred_language is applied to the UI, and language changes are
// saved back to their profile.
import { createContext, useCallback, useContext, useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { api } from './api'

const AuthContext = createContext(null)

export function AuthProvider({ children }) {
  const { i18n } = useTranslation()
  const [user, setUser] = useState(null)
  const [loading, setLoading] = useState(true)

  // Adopt a freshly loaded user and their language preference
  const adopt = useCallback(
    (u) => {
      setUser(u)
      if (u?.preferred_language && u.preferred_language !== i18n.resolvedLanguage) {
        i18n.changeLanguage(u.preferred_language)
      }
      return u
    },
    [i18n],
  )

  useEffect(() => {
    api
      .me()
      .then(adopt)
      .catch(() => setUser(null)) // 401 = not logged in
      .finally(() => setLoading(false))
  }, [adopt])

  const value = {
    user,
    loading,
    setUser,
    login: async (email, password) => adopt(await api.login(email, password)),
    register: async (data) => {
      // New accounts start with the language the visitor is already using
      const u = await api.register(data)
      const lang = i18n.resolvedLanguage === 'zh' ? 'zh' : 'en'
      return adopt(lang !== u.preferred_language ? await api.setLanguage(lang) : u)
    },
    logout: async () => {
      await api.logout()
      setUser(null)
    },
    toggleLanguage: async () => {
      const next = i18n.resolvedLanguage === 'zh' ? 'en' : 'zh'
      await i18n.changeLanguage(next)
      if (user) {
        api.setLanguage(next).then(setUser).catch(() => {})
      }
    },
  }

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}

export function useAuth() {
  return useContext(AuthContext)
}
