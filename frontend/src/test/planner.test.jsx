import { describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import '../i18n'
import PlannerCard from '../components/PlannerCard'

vi.mock('../utils/AuthContext', () => ({ useAuth: () => ({ user: { user_id: 1 } }) }))
vi.mock('../utils/api', () => ({
  api: {
    prerequisites: vi.fn().mockResolvedValue({
      course_code: 'CSIE_203',
      prerequisites: [
        { course_code: 'CSIE_202', name_en: 'Data Structures', depth: 1, met: false },
        { course_code: 'CSIE_102', name_en: 'Programming II', depth: 2, met: true },
      ],
      unlocks: [],
      all_met: false,
    }),
  },
}))

const course = (code, name, extra = {}) => ({ course_code: code, name_en: name, name_zh: name, ...extra })
const renderCard = (props) => render(<MemoryRouter><PlannerCard {...props} /></MemoryRouter>)

describe('<PlannerCard>', () => {
  it('separates newly unlocked courses from other available ones', () => {
    renderCard({
      hasEnrollments: true,
      planner: {
        eligible: [
          course('CSIE_102', 'Programming II', { has_prerequisites: true }),
          course('MATH_101', 'Calculus I', { has_prerequisites: false }),
        ],
        blocked: [],
      },
    })
    expect(screen.getByText('Newly unlocked')).toBeInTheDocument()
    expect(screen.getByText('Programming II')).toBeInTheDocument()
    // Other available courses are collapsed until expanded
    expect(screen.queryByText('Calculus I')).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: /Also available \(1\)/ }))
    expect(screen.getByText('Calculus I')).toBeInTheDocument()
  })

  it('warns about planned courses with unmet prerequisites', () => {
    renderCard({
      hasEnrollments: true,
      planner: {
        eligible: [],
        blocked: [course('CSIE_203', 'Algorithms', { status: 'planned', missing: ['CSIE_202'] })],
      },
    })
    expect(screen.getByRole('alert')).toHaveTextContent('CSIE_203 Algorithms is Planned but still needs CSIE_202')
  })

  it('explains the empty states', () => {
    const { unmount } = renderCard({ hasEnrollments: false, planner: { eligible: [], blocked: [] } })
    expect(screen.getByText(/Enroll in a program/)).toBeInTheDocument()
    unmount()
    renderCard({ hasEnrollments: true, planner: { eligible: [], blocked: [] } })
    expect(screen.getByText(/Nothing left to take/)).toBeInTheDocument()
  })
})

describe('<PrerequisitesCard>', () => {
  it('lists direct and deeper prerequisites with met marks', async () => {
    const { default: PrerequisitesCard } = await import('../components/PrerequisitesCard')
    render(<MemoryRouter><PrerequisitesCard code="CSIE_203" /></MemoryRouter>)
    await waitFor(() => expect(screen.getByText('Requires')).toBeInTheDocument())
    expect(screen.getByText('Which in turn require')).toBeInTheDocument()
    expect(screen.getByLabelText('Not completed yet')).toBeInTheDocument() // CSIE_202
    expect(screen.getByLabelText('Completed')).toBeInTheDocument() // CSIE_102
    expect(screen.getByText(/not an official NDHU list/)).toBeInTheDocument()
  })
})
