// NDHU student emails are the student ID: 學號@gms.ndhu.edu.tw.
// The 9-character ID encodes degree (4/6/8), 民國 entry year, and the
// department's 2-character code. Mirrors the backend's check, so the form
// can explain a rejection before submitting.

const STUDENT_EMAIL = /^([468])(\d{3})([0-9a-z]{2})\d{3}@gms\.ndhu\.edu\.tw$/
const DEGREES = { 4: 'bachelor', 6: 'master', 8: 'phd' }

/** Returns {degree, entryYear, deptCode} for a student email, else null. */
export function parseStudentEmail(email) {
  const m = STUDENT_EMAIL.exec((email || '').trim().toLowerCase())
  if (!m) return null
  return { degree: DEGREES[m[1]], entryYear: Number(m[2]), deptCode: m[3].toUpperCase() }
}

/** Current year of study (1-6) for an entry year, or null. Academic years start in August. */
export function yearOfStudy(entryYear, now = new Date()) {
  const academicYear = now.getFullYear() - 1911 - (now.getMonth() < 7 ? 1 : 0)
  const year = academicYear - entryYear + 1
  return year >= 1 && year <= 6 ? year : null
}
