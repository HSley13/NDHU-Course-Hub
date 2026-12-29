import { beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import '../i18n'

const auth = { user: { user_id: 1 } }
vi.mock('../utils/AuthContext', () => ({ useAuth: () => auth }))
vi.mock('../utils/api', () => ({ api: { repost: vi.fn(), unrepost: vi.fn() } }))
const { api } = await import('../utils/api')
const { RepostButton, EmbeddedPost } = await import('../components/Repost')

const original = {
  post_id: 7, title: 'Best noodles', body: '**A** list', author: null, created_at: new Date().toISOString(),
  repost_count: 2, reposted: false,
}
const inRouter = (ui) => render(<MemoryRouter>{ui}</MemoryRouter>)

beforeEach(() => vi.clearAllMocks())

describe('<RepostButton>', () => {
  it('reposts with an optional comment', async () => {
    api.repost.mockResolvedValue({ post_id: 99 })
    inRouter(<RepostButton post={original} />)
    fireEvent.click(screen.getByRole('button', { name: 'Repost' }))
    fireEvent.change(screen.getByLabelText('Add a comment'), { target: { value: 'so good' } })
    fireEvent.click(screen.getAllByRole('button', { name: 'Repost' })[1])
    await waitFor(() => expect(screen.getByRole('button', { name: 'Undo repost' })).toHaveTextContent('3'))
    expect(api.repost).toHaveBeenCalledWith(7, { body: 'so good' })
  })

  it('acts on the original when shown on a repost', async () => {
    api.unrepost.mockResolvedValue({})
    const repost = { post_id: 50, repost_of_id: 7, repost_of: { ...original, reposted: true } }
    inRouter(<RepostButton post={repost} />)
    fireEvent.click(screen.getByRole('button', { name: 'Undo repost' }))
    await waitFor(() => expect(screen.getByRole('button', { name: 'Repost' })).toHaveTextContent('1'))
    expect(api.unrepost).toHaveBeenCalledWith(7)
  })

  it('is hidden when the original was deleted', () => {
    const { container } = inRouter(<RepostButton post={{ post_id: 50, repost_of_id: 7, repost_of: null }} />)
    expect(container).toBeEmptyDOMElement()
  })
})

describe('<EmbeddedPost>', () => {
  it('shows the original with a plain-text excerpt', () => {
    inRouter(<EmbeddedPost original={original} />)
    expect(screen.getByRole('link')).toHaveAttribute('href', '/board/7')
    expect(screen.getByText('A list')).toBeInTheDocument()
    expect(screen.getByText('Anonymous')).toBeInTheDocument()
  })

  it('says when the original was removed', () => {
    inRouter(<EmbeddedPost original={null} />)
    expect(screen.getByText('The original post was removed.')).toBeInTheDocument()
  })
})
