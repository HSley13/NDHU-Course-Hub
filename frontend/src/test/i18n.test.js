import { describe, expect, it } from 'vitest'
import en from '../i18n/en.json'
import zh from '../i18n/zh.json'

/** Flattens {"a": {"b": "x"}} to ["a.b"]. */
function keys(obj, prefix = '') {
  return Object.entries(obj).flatMap(([k, v]) =>
    typeof v === 'object' ? keys(v, `${prefix}${k}.`) : [`${prefix}${k}`],
  )
}

describe('translations', () => {
  it('English and Chinese define exactly the same keys', () => {
    expect(keys(zh).sort()).toEqual(keys(en).sort())
  })

  it('no translation is empty', () => {
    for (const [lang, dict] of [['en', en], ['zh', zh]]) {
      const empty = keys(dict).filter((k) => !k.split('.').reduce((o, p) => o[p], dict).trim())
      expect(empty, lang).toEqual([])
    }
  })
})
