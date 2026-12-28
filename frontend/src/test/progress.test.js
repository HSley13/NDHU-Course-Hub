import { describe, expect, it } from 'vitest'
import { effectiveStatus } from '../utils/progress'

const course = { course_code: 'BM_E201', equivalent_codes: ['BM_E111'] }

describe('effectiveStatus', () => {
  it('uses the course own record when there is no better equivalent', () => {
    expect(effectiveStatus(course, { BM_E201: { status: 'completed' }, BM_E111: { status: 'planned' } }))
      .toEqual({ status: 'completed', viaCode: null })
  })

  it('takes a better status from an equivalent course', () => {
    expect(effectiveStatus(course, { BM_E201: { status: 'planned' }, BM_E111: { status: 'completed' } }))
      .toEqual({ status: 'completed', viaCode: 'BM_E111' })
  })

  it('counts an equivalent when the course itself is untracked', () => {
    expect(effectiveStatus(course, { BM_E111: { status: 'in_progress' } }))
      .toEqual({ status: 'in_progress', viaCode: 'BM_E111' })
  })

  it('is untracked when nothing matches', () => {
    expect(effectiveStatus({ course_code: 'CSIE_202', equivalent_codes: [] }, {}))
      .toEqual({ status: '', viaCode: null })
  })
})
