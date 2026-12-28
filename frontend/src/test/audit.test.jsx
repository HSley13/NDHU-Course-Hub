import { describe, expect, it } from 'vitest'
import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import '../i18n'
import AuditPanel from '../components/AuditPanel'

const course = (code, name, credits = 3) => ({ course_code: code, name_en: name, name_zh: name, credits })
const program = (overrides) => ({
  enrollment_id: 1,
  program_id: 'CSIE_CORE2',
  program_name_en: 'Core Program (II)',
  program_name_zh: '核心學程(二)',
  earned_credits: 15,
  target_credits: 20,
  remaining_credits: 5,
  status: 'incomplete',
  missing_required: [course('CSIE_401', 'Undergraduate Project I', 1)],
  in_progress: [course('CSIE_305', 'Operating Systems')],
  ...overrides,
})
const renderPanel = (audit) => render(<MemoryRouter><AuditPanel audit={audit} /></MemoryRouter>)

describe('<AuditPanel>', () => {
  it('shows what is missing in an incomplete program', () => {
    renderPanel({
      programs: [program()],
      shared_courses: [],
      summary: { programs: 1, complete: 0, distinct_credits_earned: 15 },
    })
    expect(screen.getByText('0 of 1 programs complete · 15 distinct credits earned')).toBeInTheDocument()
    expect(screen.getByText('Incomplete')).toBeInTheDocument()
    expect(screen.getByText(/5 more credits needed/)).toBeInTheDocument()
    expect(screen.getByText('Undergraduate Project I')).toBeInTheDocument()
    expect(screen.getByText('In progress now')).toBeInTheDocument()
  })

  it('celebrates a complete program', () => {
    renderPanel({
      programs: [program({ status: 'complete', remaining_credits: 0, missing_required: [], in_progress: [] })],
      shared_courses: [],
      summary: { programs: 1, complete: 1, distinct_credits_earned: 20 },
    })
    expect(screen.getByText('Complete')).toBeInTheDocument()
    expect(screen.getByText(/Credit requirement met/)).toBeInTheDocument()
    expect(screen.getByText(/All required courses done/)).toBeInTheDocument()
    expect(screen.queryByText('In progress now')).toBeNull()
  })

  it('lists courses shared between programs', () => {
    renderPanel({
      programs: [program()],
      shared_courses: [{
        course_codes: ['BM_E111', 'BM_E201'], program_ids: ['BM_TRACK_SCD', 'BM_TRACK_SM'],
        name_en: 'Statistics II', name_zh: '統計學(二)', credits: 3, completed: true,
      }],
      summary: { programs: 1, complete: 0, distinct_credits_earned: 15 },
    })
    expect(screen.getByText('Statistics II')).toBeInTheDocument()
    expect(screen.getByText('BM_E111 / BM_E201 · counts for BM_TRACK_SCD, BM_TRACK_SM')).toBeInTheDocument()
  })

  it('prompts to enroll when there are no programs', () => {
    renderPanel({ programs: [], shared_courses: [], summary: { programs: 0, complete: 0, distinct_credits_earned: 0 } })
    expect(screen.getByText(/Enroll in a program to see/)).toBeInTheDocument()
  })
})
