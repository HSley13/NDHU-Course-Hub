import { beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import '../i18n'
import { mediaProblem } from '../utils/media'

vi.mock('../utils/api', () => ({ api: { uploadMedia: vi.fn(), deleteUpload: vi.fn(() => Promise.resolve()) } }))
const { api } = await import('../utils/api')
const { default: MediaPicker } = await import('../components/MediaPicker')
const { default: MediaGallery } = await import('../components/MediaGallery')

const MB = 1024 * 1024
const file = (name, type, size = 100) => new File([new Uint8Array(size)], name, { type })
const pick = (files) => fireEvent.change(screen.getByTestId('media-input'), { target: { files } })

describe('mediaProblem', () => {
  it('mirrors the backend limits', () => {
    expect(mediaProblem(file('a.jpg', 'image/jpeg', 10 * MB))).toBeNull()
    expect(mediaProblem(file('a.jpg', 'image/jpeg', 10 * MB + 1))).toBe('media.imageTooLarge')
    expect(mediaProblem(file('v.mp4', 'video/mp4', 50 * MB))).toBeNull()
    expect(mediaProblem(file('v.mov', 'video/quicktime'))).toBe('media.badType')
    expect(mediaProblem(file('x.svg', 'image/svg+xml'))).toBe('media.badType')
  })
})

describe('<MediaPicker>', () => {
  beforeEach(() => vi.clearAllMocks())

  it('uploads picked files and reports them in order', async () => {
    api.uploadMedia
      .mockResolvedValueOnce({ media_id: 1, url: '/api/v1/media/a.png', kind: 'image' })
      .mockResolvedValueOnce({ media_id: 2, url: '/api/v1/media/b.mp4', kind: 'video' })
    const onChange = vi.fn()
    const onUploadingChange = vi.fn()
    render(<MediaPicker value={[]} onChange={onChange} onUploadingChange={onUploadingChange} max={10} />)
    pick([file('a.png', 'image/png'), file('b.mp4', 'video/mp4')])
    await waitFor(() => expect(onUploadingChange).toHaveBeenLastCalledWith(false))
    expect(onUploadingChange).toHaveBeenCalledWith(true)
    expect(onChange).toHaveBeenLastCalledWith([
      expect.objectContaining({ media_id: 1 }), expect.objectContaining({ media_id: 2 }),
    ])
  })

  it('rejects bad files before uploading and respects the limit', async () => {
    const existing = [{ media_id: 1, url: '/x.png', kind: 'image' }]
    render(<MediaPicker value={existing} onChange={vi.fn()} max={2} />)
    pick([file('huge.jpg', 'image/jpeg', 11 * MB), file('a.png', 'image/png'), file('b.png', 'image/png')])
    const alert = await screen.findByRole('alert')
    expect(alert).toHaveTextContent('You can attach up to 2.')
    expect(alert).toHaveTextContent('huge.jpg: images can be up to 10 MB')
    expect(api.uploadMedia).not.toHaveBeenCalled() // the only free slot went to the oversized file
  })

  it('removing an item deletes the pending upload', () => {
    const onChange = vi.fn()
    render(<MediaPicker value={[{ media_id: 7, url: '/x.png', kind: 'image' }]} onChange={onChange} max={4} />)
    fireEvent.click(screen.getByRole('button', { name: 'Remove' }))
    expect(onChange).toHaveBeenCalledWith([])
    expect(api.deleteUpload).toHaveBeenCalledWith(7)
  })
})

describe('<MediaGallery>', () => {
  const media = [
    { media_id: 1, url: '/api/v1/media/a.png', kind: 'image' },
    { media_id: 2, url: '/api/v1/media/b.mp4', kind: 'video' },
  ]

  it('shows images and playable videos', () => {
    const { container } = render(<MediaGallery media={media} />)
    expect(container.querySelector('img')).toHaveAttribute('src', '/api/v1/media/a.png')
    expect(container.querySelector('video')).toHaveAttribute('controls')
  })

  it('compact shows only the first item, without links, and a count', () => {
    const { container } = render(<MediaGallery compact media={media} />)
    expect(container.querySelectorAll('img, video')).toHaveLength(1)
    expect(container.querySelector('a')).toBeNull()
    expect(screen.getByText('+1')).toBeInTheDocument()
  })

  it('renders nothing without media', () => {
    const { container } = render(<MediaGallery media={[]} />)
    expect(container).toBeEmptyDOMElement()
  })
})
