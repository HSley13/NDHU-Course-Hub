import { beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import '../i18n'
import { isOffered } from '../utils/progress'

const auth = { user: null }
vi.mock('../utils/AuthContext', () => ({ useAuth: () => auth }))
vi.mock('../utils/api', () => ({
  api: { programs: vi.fn(), departments: vi.fn(), enroll: vi.fn(), enrollCore: vi.fn() },
}))
const { api } = await import('../utils/api')
const { default: ProgramPicker } = await import('../components/ProgramPicker')

const csie = [
  { program_id: 'CSIE_FUND', program_type: 'required', name_en: 'Fundamental Program', name_zh: '基礎學程' },
  { program_id: 'CSIE_CORE1', program_type: 'required', name_en: 'Core Program (I)', name_zh: '核心(一)' },
  { program_id: 'CSIE_ELEC_MIC', program_type: 'elective_track', name_en: 'Multimedia', name_zh: '多媒體', offered_until: 113 },
  { program_id: 'CSIE_ELEC_NS', program_type: 'elective_track', name_en: 'Network', name_zh: '網路', offered_until: 113 },
  { program_id: 'CSIE_ELEC_ITIS', program_type: 'elective_track', name_en: 'IT and Intelligent Systems', name_zh: '資訊科技', offered_from: 114 },
]

describe('isOffered', () => {
  it('compares the entry year with the offered range', () => {
    expect(isOffered(csie[2], 113)).toBe(true)
    expect(isOffered(csie[2], 114)).toBe(false)
    expect(isOffered(csie[4], 114)).toBe(true)
    expect(isOffered(csie[4], 113)).toBe(false)
    expect(isOffered(csie[0], 99)).toBe(true) // no bounds
  })
})

describe('<ProgramPicker>', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    api.programs.mockResolvedValue(csie)
    api.departments.mockResolvedValue([])
  })

  const trackOptions = () =>
    screen.getAllByRole('option').filter((o) => o.closest('select')?.getAttribute('aria-label') === 'Elective track')

  it('lets a first-year student follow core programs and leave the track for later', async () => {
    auth.user = { department_id: 'CSIE', entry_year: 115 }
    api.enrollCore.mockResolvedValue({ added: ['CSIE_FUND', 'CSIE_CORE1'] })
    const onEnrolled = vi.fn()
    render(<ProgramPicker enrolled={[]} onEnrolled={onEnrolled} />)

    fireEvent.click(await screen.findByRole('button', { name: 'Follow my 2 core programs' }))
    await waitFor(() => expect(onEnrolled).toHaveBeenCalled())
    expect(api.enrollCore).toHaveBeenCalled()
    expect(screen.getByText(/you can decide later/)).toBeInTheDocument()
    // Only the 114+ track is offered to the 115 cohort
    expect(trackOptions().map((o) => o.textContent)).toEqual(['Choose a track…', 'IT and Intelligent Systems'])
    expect(screen.getByText('Only the tracks offered to students who entered in 115 are listed.')).toBeInTheDocument()
  })

  it('offers the two older tracks to the 113 cohort', async () => {
    auth.user = { department_id: 'CSIE', entry_year: 113 }
    render(<ProgramPicker enrolled={[{ program_id: 'CSIE_FUND' }, { program_id: 'CSIE_CORE1' }]} onEnrolled={vi.fn()} />)
    expect(await screen.findByText(/following all of your department’s required programs/)).toBeInTheDocument()
    expect(trackOptions().map((o) => o.textContent)).toEqual(['Choose a track…', 'Multimedia', 'Network'])
  })

  it('shows the chosen track instead of the picker', async () => {
    auth.user = { department_id: 'CSIE', entry_year: 113 }
    render(<ProgramPicker enrolled={[{ program_id: 'CSIE_ELEC_NS' }]} onEnrolled={vi.fn()} />)
    expect(await screen.findByText('✓ Network')).toBeInTheDocument()
    expect(screen.queryByText(/you can decide later/)).toBeNull()
  })

  it('shows the server’s reason when a track is refused', async () => {
    auth.user = { department_id: 'CSIE', entry_year: 113 }
    api.enroll.mockRejectedValue(new Error('already following the CSIE_ELEC_MIC track; leave it before choosing another'))
    render(<ProgramPicker enrolled={[]} onEnrolled={vi.fn()} />)
    fireEvent.change(await screen.findByLabelText('Elective track'), { target: { value: 'CSIE_ELEC_NS' } })
    fireEvent.click(screen.getByRole('button', { name: 'Choose' }))
    expect(await screen.findByRole('alert')).toHaveTextContent('already following')
    expect(api.enroll).toHaveBeenCalledWith('CSIE_ELEC_NS')
  })
})
