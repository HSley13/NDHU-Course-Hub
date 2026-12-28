import { describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen } from '@testing-library/react'
import '../i18n'
import Markdown from '../components/Markdown'
import MarkdownEditor from '../components/MarkdownEditor'
import { markdownExcerpt } from '../utils/markdown'

const renderMd = (md) => render(<Markdown>{md}</Markdown>).container

describe('<Markdown> security', () => {
  it('never renders raw HTML (scripts, event handlers, iframes)', () => {
    const c = renderMd(
      'hi <script>window.pwned = true</script>\n\n<img src=x onerror="window.pwned=true">\n\n<iframe src="https://evil.example"></iframe>',
    )
    expect(c.querySelector('script, img, iframe, [onerror]')).toBeNull()
    expect(window.pwned).toBeUndefined()
    expect(c.textContent).toContain('hi')
  })

  it('strips javascript: and data: link targets', () => {
    const c = renderMd('[click](javascript:alert(1)) [data](data:text/html;base64,PHNjcmlwdD4=)')
    for (const a of c.querySelectorAll('a')) {
      expect(a.getAttribute('href') || '').not.toMatch(/^(javascript|data):/i)
    }
  })

  it('renders images as links instead of loading them', () => {
    const c = renderMd('![campus map](https://example.com/map.png)')
    expect(c.querySelector('img')).toBeNull()
    expect(c.querySelector('a').getAttribute('href')).toBe('https://example.com/map.png')
    expect(c.textContent).toContain('campus map')
  })

  it('opens external links safely and keeps internal links in-app', () => {
    const c = renderMd('[ndhu](https://www.ndhu.edu.tw) [course](/courses/CSIE_202)')
    const [external, internal] = c.querySelectorAll('a')
    expect(external).toHaveAttribute('target', '_blank')
    expect(external.getAttribute('rel')).toContain('noopener')
    expect(internal).not.toHaveAttribute('target')
  })
})

describe('<Markdown> formatting', () => {
  it('supports GFM tables, task lists, and strikethrough', () => {
    const c = renderMd('| a | b |\n|---|---|\n| 1 | 2 |\n\n- [x] done\n- [ ] todo\n\n~~old~~')
    expect(c.querySelector('table td').textContent).toBe('1')
    expect(c.querySelectorAll('input[type="checkbox"]')).toHaveLength(2)
    expect(c.querySelector('del').textContent).toBe('old')
  })

  it('keeps single line breaks like plain-text bodies did', () => {
    const c = renderMd('line one\nline two')
    expect(c.querySelector('br')).not.toBeNull()
  })

  it('renders headings, emphasis, and code', () => {
    const c = renderMd('## Exam tips\n\n**bold** and `code`')
    expect(c.querySelector('h2').textContent).toBe('Exam tips')
    expect(c.querySelector('strong').textContent).toBe('bold')
    expect(c.querySelector('code').textContent).toBe('code')
  })
})

describe('<MarkdownEditor>', () => {
  it('toggles between writing and a rendered preview', () => {
    const onChange = vi.fn()
    render(<MarkdownEditor value="**hello**" onChange={onChange} aria-label="body" />)
    const textarea = screen.getByLabelText('body')
    fireEvent.change(textarea, { target: { value: 'x' } })
    expect(onChange).toHaveBeenCalledWith('x')

    fireEvent.click(screen.getByRole('tab', { name: 'Preview' }))
    expect(textarea).not.toBeVisible()
    expect(screen.getByRole('tabpanel').querySelector('strong').textContent).toBe('hello')

    fireEvent.click(screen.getByRole('tab', { name: 'Write' }))
    expect(textarea).toBeVisible()
  })

  it('returns to Write when the hidden field fails validation', () => {
    render(<MarkdownEditor value="" onChange={() => {}} required aria-label="body" />)
    fireEvent.click(screen.getByRole('tab', { name: 'Preview' }))
    const textarea = screen.getByLabelText('body')
    expect(textarea.checkValidity()).toBe(false) // still validated while hidden
    fireEvent.invalid(textarea)
    expect(screen.getByRole('tab', { name: 'Write' })).toHaveAttribute('aria-selected', 'true')
  })
})

describe('markdownExcerpt', () => {
  it('strips Markdown syntax to plain text', () => {
    expect(markdownExcerpt('## **Exam** tips\n\n- read [notes](http://x) and `ch.3`\n> quoted')).toBe(
      'Exam tips read notes and ch.3 quoted',
    )
  })

  it('drops code blocks and raw HTML', () => {
    expect(markdownExcerpt('before\n```js\nalert(1)\n```\n<b>after</b>')).toBe('before after')
  })

  it('truncates long text with an ellipsis', () => {
    const out = markdownExcerpt('word '.repeat(100), 20)
    expect(out.length).toBeLessThanOrEqual(20)
    expect(out.endsWith('…')).toBe(true)
  })

  it('leaves snake_case identifiers alone', () => {
    expect(markdownExcerpt('see CSIE_202 and MATH_101')).toBe('see CSIE_202 and MATH_101')
  })
})

describe('markdownExcerpt underscore emphasis', () => {
  it('still strips _italic_ and __bold__ words', () => {
    expect(markdownExcerpt('an _italic_ and __bold__ word')).toBe('an italic and bold word')
  })
})
