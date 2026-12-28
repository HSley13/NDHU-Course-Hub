import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen } from '@testing-library/react'
import '../i18n'
import { applyTheme, getThemePreference, resolveTheme, setThemePreference } from '../utils/theme'
import ThemeToggle from '../components/ThemeToggle'

/** Fakes window.matchMedia with a fixed OS preference. */
function mockSystemTheme(dark) {
  const listeners = new Set()
  window.matchMedia = vi.fn().mockImplementation(() => ({
    matches: dark,
    addEventListener: (_, fn) => listeners.add(fn),
    removeEventListener: (_, fn) => listeners.delete(fn),
  }))
  return listeners
}

const isDark = () => document.documentElement.classList.contains('dark')

beforeEach(() => {
  localStorage.clear()
  document.documentElement.classList.remove('dark')
})
afterEach(() => {
  delete window.matchMedia
})

describe('resolveTheme', () => {
  it('honors an explicit choice regardless of the OS', () => {
    expect(resolveTheme('dark', false)).toBe('dark')
    expect(resolveTheme('light', true)).toBe('light')
  })
  it('follows the OS for "system"', () => {
    expect(resolveTheme('system', true)).toBe('dark')
    expect(resolveTheme('system', false)).toBe('light')
  })
})

describe('theme preference storage', () => {
  it('defaults to system and ignores junk values', () => {
    expect(getThemePreference()).toBe('system')
    localStorage.setItem('theme', 'purple')
    expect(getThemePreference()).toBe('system')
  })

  it('persists and applies the choice', () => {
    mockSystemTheme(false)
    setThemePreference('dark')
    expect(localStorage.getItem('theme')).toBe('dark')
    expect(isDark()).toBe(true)

    setThemePreference('system') // OS is light
    expect(localStorage.getItem('theme')).toBeNull()
    expect(isDark()).toBe(false)
  })

  it('applies the OS theme for "system"', () => {
    mockSystemTheme(true)
    applyTheme('system')
    expect(isDark()).toBe(true)
  })
})

describe('<ThemeToggle>', () => {
  it('cycles system → light → dark → system', () => {
    mockSystemTheme(true)
    render(<ThemeToggle />)
    const button = screen.getByRole('button')

    expect(button).toHaveAccessibleName(/System/)
    fireEvent.click(button)
    expect(button).toHaveAccessibleName(/Light/)
    expect(isDark()).toBe(false)
    fireEvent.click(button)
    expect(button).toHaveAccessibleName(/Dark/)
    expect(isDark()).toBe(true)
    fireEvent.click(button)
    expect(button).toHaveAccessibleName(/System/)
    expect(isDark()).toBe(true) // OS is dark
  })

  it('reacts to OS changes while on system', () => {
    const listeners = mockSystemTheme(false)
    render(<ThemeToggle />)
    expect(listeners.size).toBe(1)
    window.matchMedia = vi.fn().mockReturnValue({ matches: true, addEventListener() {}, removeEventListener() {} })
    listeners.forEach((fn) => fn())
    expect(isDark()).toBe(true)
  })
})
