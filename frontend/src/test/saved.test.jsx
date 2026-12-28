import { beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import '../i18n'

const auth = { user: { user_id: 1 } }
vi.mock('../utils/AuthContext', () => ({ useAuth: () => auth }))
vi.mock('../utils/api', () => ({
  api: {
    saveBookmark: vi.fn(),
    removeBookmark: vi.fn(),
    follow: vi.fn(),
    unfollow: vi.fn(),
    bookmarks: vi.fn(),
    follows: vi.fn(),
    feed: vi.fn(),
  },
}))

const { api } = await import('../utils/api')
const { BookmarkButton, FollowButton } = await import('../components/ToggleButtons')
const { default: SavedPage } = await import('../pages/SavedPage')

const inRouter = (ui) =>
  render(
    <MemoryRouter initialEntries={['/']}>
      <Routes>
        <Route path="/" element={ui} />
        <Route path="/login" element={<p>login page</p>} />
      </Routes>
    </MemoryRouter>,
  )

beforeEach(() => {
  vi.clearAllMocks()
  auth.user = { user_id: 1 }
})

describe('<BookmarkButton>', () => {
  it('toggles optimistically and calls the API', async () => {
    api.saveBookmark.mockResolvedValue({})
    inRouter(<BookmarkButton postId={7} bookmarked={false} />)
    const button = screen.getByRole('button', { name: /Save/ })
    fireEvent.click(button)
    expect(button).toHaveAttribute('aria-pressed', 'true') // before the request resolves
    await waitFor(() => expect(api.saveBookmark).toHaveBeenCalledWith(7))
    expect(button).toHaveTextContent('Saved')
  })

  it('rolls back when the request fails', async () => {
    api.removeBookmark.mockRejectedValue(new Error('offline'))
    inRouter(<BookmarkButton postId={7} bookmarked />)
    const button = screen.getByRole('button')
    fireEvent.click(button)
    await waitFor(() => expect(button).toHaveAttribute('aria-pressed', 'true'))
    expect(button).not.toBeDisabled()
  })

  it('sends logged-out visitors to log in', () => {
    auth.user = null
    inRouter(<BookmarkButton postId={7} bookmarked={false} />)
    fireEvent.click(screen.getByRole('button'))
    expect(screen.getByText('login page')).toBeInTheDocument()
    expect(api.saveBookmark).not.toHaveBeenCalled()
  })
})

describe('<FollowButton>', () => {
  it('unfollows and reports the new state', async () => {
    api.unfollow.mockResolvedValue({})
    const onChange = vi.fn()
    inRouter(<FollowButton code="CSIE_E204" following onChange={onChange} />)
    fireEvent.click(screen.getByRole('button', { name: /Following/ }))
    await waitFor(() => expect(onChange).toHaveBeenCalledWith(false))
    expect(api.unfollow).toHaveBeenCalledWith('CSIE_E204')
    expect(screen.getByRole('button')).toHaveTextContent('Follow')
  })
})

describe('<SavedPage>', () => {
  it('removes a post from the list when it is un-saved', async () => {
    api.bookmarks.mockResolvedValue([
      { post_id: 1, title: 'Keep me', body: 'a', author: null, created_at: new Date().toISOString() },
      { post_id: 2, title: 'Drop me', body: 'b', author: null, created_at: new Date().toISOString() },
    ])
    api.removeBookmark.mockResolvedValue({})
    inRouter(<SavedPage />)
    await waitFor(() => expect(screen.getByText('Drop me')).toBeInTheDocument())
    fireEvent.click(screen.getAllByRole('button', { name: /Saved/ })[1])
    await waitFor(() => expect(screen.queryByText('Drop me')).toBeNull())
    expect(screen.getByText('Keep me')).toBeInTheDocument()
  })

  it('shows the feed of followed courses', async () => {
    api.follows.mockResolvedValue([{ course_code: 'CSIE_E204', name_en: 'Database Systems', name_zh: '資料庫系統' }])
    api.feed.mockResolvedValue([{
      kind: 'review', id: 3, course_code: 'CSIE_E204', course_name_en: 'Database Systems',
      course_name_zh: '資料庫系統', title: 'Great course', rating: 4, author: null,
      created_at: new Date().toISOString(),
    }])
    inRouter(<SavedPage />)
    fireEvent.click(screen.getByRole('tab', { name: 'Following' }))
    await waitFor(() => expect(screen.getByText(/Great course/)).toBeInTheDocument())
    expect(screen.getByText(/★★★★☆/)).toBeInTheDocument()
    expect(screen.getByText('Courses you follow')).toBeInTheDocument()
  })
})
