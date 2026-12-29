import { afterEach, describe, expect, it, vi } from 'vitest'
import { buildCommentTree } from '../pages/PostPage'
import i18n, { localized } from '../i18n'
import { api, ApiError } from '../utils/api'

describe('buildCommentTree', () => {
  it('nests replies under their parent and keeps order', () => {
    const tree = buildCommentTree([
      { comment_id: 1, parent_comment_id: null },
      { comment_id: 2, parent_comment_id: 1 },
      { comment_id: 3, parent_comment_id: null },
      { comment_id: 4, parent_comment_id: 2 },
    ])
    expect(tree.map((c) => c.comment_id)).toEqual([1, 3])
    expect(tree[0].replies[0].comment_id).toBe(2)
    expect(tree[0].replies[0].replies[0].comment_id).toBe(4)
  })

  it('treats replies to a missing parent as top-level', () => {
    const tree = buildCommentTree([{ comment_id: 5, parent_comment_id: 99 }])
    expect(tree).toHaveLength(1)
  })
})

describe('localized', () => {
  const course = { name_en: 'Data Structures', name_zh: '資料結構' }

  it('follows the UI language', async () => {
    await i18n.changeLanguage('zh')
    expect(localized(course, 'name')).toBe('資料結構')
    await i18n.changeLanguage('en')
    expect(localized(course, 'name')).toBe('Data Structures')
  })

  it('falls back to English when the Chinese field is missing', () => {
    expect(localized({ name_en: 'Only EN' }, 'name', 'zh')).toBe('Only EN')
  })
})

describe('api client', () => {
  afterEach(() => vi.unstubAllGlobals())

  it('throws ApiError with the server message on non-2xx', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(
      new Response(JSON.stringify({ error: 'email must be your student ID address, e.g. 411321001@gms.ndhu.edu.tw' }), { status: 400 }),
    ))
    const err = await api.register({}).catch((e) => e)
    expect(err).toBeInstanceOf(ApiError)
    expect(err.status).toBe(400)
    expect(err.message).toMatch(/gms\.ndhu/)
  })

  it('builds query strings without empty filters', async () => {
    const fetch = vi.fn().mockResolvedValue(new Response('[]', { status: 200 }))
    vi.stubGlobal('fetch', fetch)
    await api.courses({ department_id: 'CSIE', year: '', q: 'data' })
    expect(fetch.mock.calls[0][0]).toBe('/api/v1/courses?department_id=CSIE&q=data')
  })
})
