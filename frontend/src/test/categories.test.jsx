import { beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import '../i18n'

vi.mock('../utils/api', () => ({ api: { createCategory: vi.fn(), deleteCategory: vi.fn() } }))
const { api } = await import('../utils/api')
const { NewCategoryForm, DeleteCategory } = await import('../components/CategoryTools')

const cats = [
  { category_id: 1, name_en: 'Campus Life', name_zh: '校園生活' },
  { category_id: 9, name_en: 'Basketball', name_zh: '籃球' },
]

beforeEach(() => vi.clearAllMocks())

describe('<NewCategoryForm>', () => {
  it('creates a category from a single name', async () => {
    api.createCategory.mockResolvedValue({ category_id: 9 })
    const onCreated = vi.fn()
    render(<NewCategoryForm onCreated={onCreated} />)
    fireEvent.click(screen.getByRole('button', { name: '+ New category' }))
    const create = screen.getByRole('button', { name: 'Create' })
    expect(create).toBeDisabled()
    fireEvent.change(screen.getByLabelText('Name (中文)'), { target: { value: '籃球' } })
    fireEvent.click(create)
    await waitFor(() => expect(onCreated).toHaveBeenCalledWith({ category_id: 9 }))
    expect(api.createCategory).toHaveBeenCalledWith({ name_en: '', name_zh: '籃球', description: '' })
  })

  it('shows a duplicate-name error', async () => {
    api.createCategory.mockRejectedValue(new Error('a category with this name already exists'))
    render(<NewCategoryForm onCreated={vi.fn()} />)
    fireEvent.click(screen.getByRole('button', { name: '+ New category' }))
    fireEvent.change(screen.getByLabelText('Name (English)'), { target: { value: 'campus life' } })
    fireEvent.click(screen.getByRole('button', { name: 'Create' }))
    expect(await screen.findByRole('alert')).toHaveTextContent('already exists')
  })
})

describe('<DeleteCategory>', () => {
  it('moves posts to the chosen category before deleting', async () => {
    api.deleteCategory.mockResolvedValue({ moved_posts: 2 })
    vi.spyOn(window, 'confirm').mockReturnValue(true)
    const onDeleted = vi.fn()
    render(<DeleteCategory category={cats[1]} categories={cats} onDeleted={onDeleted} />)
    // The category itself is not a move target
    expect(screen.queryByRole('option', { name: 'Basketball' })).toBeNull()
    fireEvent.change(screen.getByLabelText('Move its posts to'), { target: { value: '1' } })
    fireEvent.click(screen.getByRole('button', { name: 'Delete category' }))
    await waitFor(() => expect(onDeleted).toHaveBeenCalled())
    expect(api.deleteCategory).toHaveBeenCalledWith(9, '1')
  })
})
