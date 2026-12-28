import { describe, expect, it } from 'vitest'
import { render } from '@testing-library/react'
import Highlight, { highlightParts } from '../components/Highlight'

describe('highlightParts', () => {
  it('marks every query word, case-insensitively', () => {
    expect(highlightParts('Data Structures midterm', 'data MIDTERM')).toEqual([
      { text: 'Data', match: true },
      { text: ' Structures ', match: false },
      { text: 'midterm', match: true },
    ])
  })

  it('finds Chinese substrings', () => {
    expect(highlightParts('資料結構期中考準備', '期中考')).toEqual([
      { text: '資料結構', match: false },
      { text: '期中考', match: true },
      { text: '準備', match: false },
    ])
  })

  it('treats regex characters in the query literally', () => {
    expect(highlightParts('C++ (intro) 100%', 'c++ (intro)').filter((p) => p.match).map((p) => p.text))
      .toEqual(['C++', '(intro)'])
  })

  it('returns the text unchanged without a query', () => {
    expect(highlightParts('hello', '  ')).toEqual([{ text: 'hello', match: false }])
  })
})

describe('<Highlight>', () => {
  it('wraps matches in <mark> and never renders HTML from the text', () => {
    const { container } = render(<Highlight text={'<b>exam</b> tips'} query="exam" />)
    expect(container.querySelector('b')).toBeNull()
    expect(container.querySelector('mark').textContent).toBe('exam')
    expect(container.textContent).toBe('<b>exam</b> tips')
  })
})
