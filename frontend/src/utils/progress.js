// Mirrors the backend's progress rule: a course's effective status is the
// best status among the student's records for the course itself and its
// equivalents (same course listed in another program).

const RANK = { completed: 0, in_progress: 1, planned: 2 }

/**
 * @param course  course with course_code and equivalent_codes
 * @param byCode  map course_code → completion record
 * @returns {{status: string, viaCode: string|null}} status is '' if untracked;
 *          viaCode is set when the best status comes from an equivalent course.
 */
export function effectiveStatus(course, byCode) {
  let best = { status: byCode[course.course_code]?.status || '', viaCode: null }
  for (const code of course.equivalent_codes || []) {
    const status = byCode[code]?.status
    if (status && (!best.status || RANK[status] < RANK[best.status])) {
      best = { status, viaCode: code }
    }
  }
  return best
}

/** Whether students who entered in `entryYear` (民國) may choose a program. */
export function isOffered(program, entryYear) {
  if (!entryYear) return true
  return (program.offered_from == null || entryYear >= program.offered_from) &&
    (program.offered_until == null || entryYear <= program.offered_until)
}
