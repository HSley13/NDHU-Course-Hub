import { describe, expect, it } from 'vitest'
import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import '../i18n'
import Markdown from '../components/Markdown'
import { splitHashtags, tagUrl } from '../utils/hashtags'

describe('splitHashtags', () => {
  it('finds tags in any script, like the backend', () => {
    expect(splitHashtags('Good luck #期中考! #CSIE')).toEqual([
      { text: 'Good luck ' }, { tag: '期中考' }, { text: '! ' }, { tag: 'CSIE' },
    ])
  })

  it('skips non-tags', () => {
    for (const text of ['email#x', 'example.com/page#top', '&#39;', '#2026', '##double']) {
      expect(splitHashtags(text).some((p) => p.tag), text).toBe(false)
    }
  })

  it('builds lowercase, encoded board URLs', () => {
    expect(tagUrl('CSIE')).toBe('/board?tag=csie')
    expect(tagUrl('期中考')).toBe('/board?tag=%E6%9C%9F%E4%B8%AD%E8%80%83')
  })
})

describe('<Markdown> hashtags', () => {
  const renderMd = (md) => render(<MemoryRouter><Markdown>{md}</Markdown></MemoryRouter>)

  it('links tags to the board', () => {
    renderMd('See **#Hualien** tips and #期中考')
    expect(screen.getByRole('link', { name: '#Hualien' })).toHaveAttribute('href', '/board?tag=hualien')
    expect(screen.getByRole('link', { name: '#期中考' })).toHaveAttribute('href', tagUrl('期中考'))
  })

  it('leaves code, headings, and existing links alone', () => {
    const { container } = renderMd('# Heading\n\n`#include` and [#notatag](https://example.com)')
    expect(screen.getByRole('heading', { name: 'Heading' })).toBeInTheDocument()
    expect(container.querySelector('code')).toHaveTextContent('#include')
    expect(screen.getAllByRole('link')).toHaveLength(1)
    expect(screen.getByRole('link')).toHaveAttribute('href', 'https://example.com')
  })

  it('still renders outside a router', () => {
    render(<Markdown>{'plain #tag'}</Markdown>)
    expect(screen.getByRole('link', { name: '#tag' })).toHaveAttribute('href', '/board?tag=tag')
  })
})
