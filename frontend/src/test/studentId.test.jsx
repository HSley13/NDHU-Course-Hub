import { beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import '../i18n'
import { parseStudentEmail, yearOfStudy } from '../utils/studentId'

describe('parseStudentEmail', () => {
  it('reads degree, entry year, and department code', () => {
    expect(parseStudentEmail('411321001@gms.ndhu.edu.tw')).toEqual({ degree: 'bachelor', entryYear: 113, deptCode: '21' })
    expect(parseStudentEmail(' 611236105@GMS.NDHU.EDU.TW ')).toEqual({ degree: 'master', entryYear: 112, deptCode: '36' })
    expect(parseStudentEmail('81133b101@gms.ndhu.edu.tw')).toEqual({ degree: 'phd', entryYear: 113, deptCode: '3B' })
  })

  it('rejects staff and malformed addresses', () => {
    for (const email of ['chen.wei@gms.ndhu.edu.tw', '41132100@gms.ndhu.edu.tw',
      '511321001@gms.ndhu.edu.tw', '411321001@gmail.com', '']) {
      expect(parseStudentEmail(email), email).toBeNull()
    }
  })

  it('computes the year of study from the academic year (starts in August)', () => {
    expect(yearOfStudy(113, new Date(2026, 11, 1))).toBe(3)
    expect(yearOfStudy(115, new Date(2027, 6, 31))).toBe(1)
    expect(yearOfStudy(115, new Date(2027, 7, 1))).toBe(2)
    expect(yearOfStudy(116, new Date(2026, 11, 1))).toBeNull()
  })
})

vi.mock('../utils/AuthContext', () => ({ useAuth: () => ({ register: vi.fn() }) }))
vi.mock('../utils/api', () => ({
  api: {
    departments: vi.fn(),
    programs: vi.fn(() => Promise.resolve([])),
  },
}))
const { api } = await import('../utils/api')
const { default: RegisterPage } = await import('../pages/RegisterPage')

describe('<RegisterPage> email', () => {
  beforeEach(() => {
    api.departments.mockResolvedValue([
      { department_id: 'CSIE', name_en: 'Computer Science', name_zh: '資工', student_id_code: '21' },
      { department_id: 'FIN', name_en: 'Finance', name_zh: '財金', student_id_code: '36' },
    ])
  })

  const renderPage = async () => {
    render(<MemoryRouter><RegisterPage /></MemoryRouter>)
    await waitFor(() => expect(screen.getByRole('option', { name: 'Finance' })).toBeInTheDocument())
  }

  it('explains why a staff address is rejected and blocks submit', async () => {
    await renderPage()
    fireEvent.change(screen.getByLabelText('Student email'), { target: { value: 'prof.lin@gms.ndhu.edu.tw' } })
    expect(screen.getByText(/Staff addresses can’t register/)).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Sign up' })).toBeDisabled()
  })

  it('fills department from the student ID', async () => {
    await renderPage()
    fireEvent.change(screen.getByLabelText('Student email'), { target: { value: '611336105@gms.ndhu.edu.tw' } })
    expect(screen.getByText(/Master’s · entered 113/)).toBeInTheDocument()
    expect(screen.getByLabelText('Department')).toHaveValue('FIN')
  })
})
