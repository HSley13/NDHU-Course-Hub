import { beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import '../i18n'

const auth = { user: { user_id: 1 } }
vi.mock('../utils/AuthContext', () => ({ useAuth: () => auth }))
vi.mock('../utils/api', () => ({ api: { like: vi.fn(), unlike: vi.fn() } }))
const { api } = await import('../utils/api')
const { default: LikeButton } = await import('../components/LikeButton')

const renderButton = (props) =>
  render(
    <MemoryRouter>
      <Routes>
        <Route path="/" element={<LikeButton targetType="post" targetId={5} {...props} />} />
        <Route path="/login" element={<p>login page</p>} />
      </Routes>
    </MemoryRouter>,
  )

beforeEach(() => {
  vi.clearAllMocks()
  auth.user = { user_id: 1 }
})

describe('<LikeButton>', () => {
  it('likes optimistically, then shows the server count', async () => {
    let resolve
    api.like.mockReturnValue(new Promise((r) => { resolve = r }))
    renderButton({ liked: false, count: 4 })
    const button = screen.getByRole('button', { name: 'Like' })
    fireEvent.click(button)
    expect(button).toHaveAttribute('aria-pressed', 'true')
    expect(button).toHaveTextContent('♥5')
    resolve({ liked: true, like_count: 7 }) // others liked it meanwhile
    await waitFor(() => expect(button).toHaveTextContent('♥7'))
    expect(api.like).toHaveBeenCalledWith('post', 5)
  })

  it('rolls back when unliking fails', async () => {
    api.unlike.mockRejectedValue(new Error('offline'))
    renderButton({ liked: true, count: 2 })
    const button = screen.getByRole('button', { name: 'Unlike' })
    fireEvent.click(button)
    await waitFor(() => expect(button).not.toBeDisabled())
    expect(button).toHaveAttribute('aria-pressed', 'true')
    expect(button).toHaveTextContent('♥2')
  })

  it('sends visitors to log in', () => {
    auth.user = null
    renderButton({ liked: false, count: 0 })
    fireEvent.click(screen.getByRole('button'))
    expect(screen.getByText('login page')).toBeInTheDocument()
    expect(api.like).not.toHaveBeenCalled()
  })
})
