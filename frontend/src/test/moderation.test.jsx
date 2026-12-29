import { beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import '../i18n'

const auth = { user: null, loading: false }
vi.mock('../utils/AuthContext', () => ({ useAuth: () => auth }))
vi.mock('../utils/api', () => ({
  ApiError: class extends Error {},
  api: { moderationQueue: vi.fn(), moderate: vi.fn() },
}))

const { api } = await import('../utils/api')
const { default: ModerationPage } = await import('../pages/ModerationPage')
const { default: Layout } = await import('../components/Layout')

const now = new Date().toISOString()
const postItem = {
  target_type: 'post', target_id: 7, report_count: 3, reasons: ['harassment', 'spam'],
  notes: ['selling essays'], first_reported: now, last_reported: now,
  title: 'Buy cheap essays', body: '**spammy** body', post_id: 7, course_code: null,
  author: 'spammer', is_anonymous: true, removed: false,
}
const goneComment = {
  target_type: 'comment', target_id: 9, report_count: 1, reasons: ['off_topic'], notes: [],
  first_reported: now, last_reported: now, title: 'Some thread', body: 'old', post_id: 2,
  course_code: null, author: 'someone', is_anonymous: false, removed: true,
}

const renderPage = () =>
  render(
    <MemoryRouter>
      <ModerationPage />
    </MemoryRouter>,
  )

beforeEach(() => {
  vi.clearAllMocks()
  auth.user = { user_id: 1, display_name: 'Mod', is_moderator: true }
})

describe('<ModerationPage>', () => {
  it('is closed to students who are not moderators', () => {
    auth.user = { user_id: 2, display_name: 'Student', is_moderator: false }
    renderPage()
    expect(screen.getByText('Only moderators can see this page.')).toBeInTheDocument()
    expect(api.moderationQueue).not.toHaveBeenCalled()
  })

  it('shows each reported item with its reasons, notes, and real author', async () => {
    api.moderationQueue.mockResolvedValue([postItem, goneComment])
    renderPage()
    const card = (await screen.findByText('Buy cheap essays')).closest('li')
    const c = within(card)
    expect(c.getByText('3 reports')).toBeInTheDocument()
    expect(c.getByText('Harassment')).toBeInTheDocument()
    expect(c.getByText('Spam')).toBeInTheDocument()
    expect(c.getByText('spammy body')).toBeInTheDocument() // markdown stripped
    expect(c.getByText('“selling essays”')).toBeInTheDocument()
    expect(c.getByText(/by @spammer \(posted anonymously\)/)).toBeInTheDocument()

    // Content that is already gone can only be closed
    const gone = within(screen.getByText('Comment on “Some thread”').closest('li'))
    expect(gone.getByText('Already removed')).toBeInTheDocument()
    expect(gone.queryByRole('button', { name: 'Remove' })).toBeNull()
    expect(gone.getByRole('button', { name: 'Close reports' })).toBeInTheDocument()
  })

  it('removes after confirmation and drops the item from the queue', async () => {
    api.moderationQueue.mockResolvedValue([postItem])
    api.moderate.mockResolvedValue({ status: 'resolved', reports_closed: 3 })
    const confirm = vi.spyOn(window, 'confirm')

    renderPage()
    const remove = await screen.findByRole('button', { name: 'Remove' })
    confirm.mockReturnValueOnce(false)
    fireEvent.click(remove)
    expect(api.moderate).not.toHaveBeenCalled()

    confirm.mockReturnValueOnce(true)
    fireEvent.click(remove)
    await waitFor(() => expect(screen.getByText('No reports waiting. 🎉')).toBeInTheDocument())
    expect(api.moderate).toHaveBeenCalledWith('post', 7, 'remove')
    confirm.mockRestore()
  })

  it('keeps the item and shows the error when a decision fails', async () => {
    api.moderationQueue.mockResolvedValue([postItem])
    api.moderate.mockRejectedValue(Object.assign(new Error('no pending reports for this content'), { status: 404 }))
    renderPage()
    fireEvent.click(await screen.findByRole('button', { name: 'Dismiss' }))
    await waitFor(() => expect(screen.getByRole('alert')).toBeInTheDocument())
    expect(api.moderate).toHaveBeenCalledWith('post', 7, 'dismiss')
    expect(screen.getByText('Buy cheap essays')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Dismiss' })).not.toBeDisabled()
  })
})

describe('moderation nav link', () => {
  const renderLayout = () =>
    render(
      <MemoryRouter>
        <Routes>
          <Route element={<Layout />}>
            <Route index element={<p>home</p>} />
          </Route>
        </Routes>
      </MemoryRouter>,
    )

  it('is shown to moderators', () => {
    renderLayout()
    expect(screen.getByRole('link', { name: 'Moderation' })).toHaveAttribute('href', '/moderation')
  })

  it('is hidden from students and visitors', () => {
    auth.user = { user_id: 2, display_name: 'Student', is_moderator: false }
    renderLayout()
    expect(screen.queryByRole('link', { name: 'Moderation' })).toBeNull()
    auth.user = null
    renderLayout()
    expect(screen.queryByRole('link', { name: 'Moderation' })).toBeNull()
  })
})
