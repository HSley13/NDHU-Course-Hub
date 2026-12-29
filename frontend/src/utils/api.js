// API client for the Go backend (/api/v1).
//
// The JWT lives in an HTTP-only cookie, so there's no token handling here:
// the browser sends the cookie automatically because the API is same-origin
// (Vite proxy in dev, nginx in Docker).

const BASE = '/api/v1'

/** Error thrown for non-2xx responses; `status` is the HTTP status code. */
export class ApiError extends Error {
  constructor(status, message) {
    super(message)
    this.status = status
  }
}

async function request(method, path, body) {
  const res = await fetch(BASE + path, {
    method,
    credentials: 'same-origin',
    headers: body !== undefined ? { 'Content-Type': 'application/json' } : undefined,
    body: body !== undefined ? JSON.stringify(body) : undefined,
  })

  const text = await res.text()
  const data = text ? JSON.parse(text) : null
  if (!res.ok) {
    throw new ApiError(res.status, data?.error || res.statusText)
  }
  return data
}

/** Builds "?a=1&b=2", skipping empty values. */
function qs(params = {}) {
  const entries = Object.entries(params).filter(([, v]) => v !== undefined && v !== null && v !== '')
  return entries.length ? '?' + new URLSearchParams(entries).toString() : ''
}

/** Uploads one file as multipart form data (the browser sets the boundary). */
async function upload(file) {
  const form = new FormData()
  form.append('file', file)
  const res = await fetch(BASE + '/uploads', { method: 'POST', credentials: 'same-origin', body: form })
  const text = await res.text()
  const data = text ? JSON.parse(text) : null
  if (!res.ok) throw new ApiError(res.status, data?.error || res.statusText)
  return data
}

const get = (path, params) => request('GET', path + qs(params))
const post = (path, body = {}) => request('POST', path, body)
const put = (path, body = {}) => request('PUT', path, body)
const del = (path) => request('DELETE', path)

export const api = {
  // Auth
  register: (data) => post('/auth/register', data),
  login: (email, password) => post('/auth/login', { email, password }),
  logout: () => post('/auth/logout'),
  me: () => get('/auth/me'),

  // Users
  updateMe: (data) => put('/users/me', data),
  setLanguage: (language) => put('/users/me/language', { language }),
  deactivate: () => del('/users/me'),

  // Catalog
  departments: () => get('/departments'),
  programs: (deptId) => get(`/departments/${deptId}/programs`),
  program: (id) => get(`/programs/${id}`),
  courses: (filters) => get('/courses', filters),
  course: (code) => get(`/courses/${code}`),
  prerequisites: (code) => get(`/courses/${code}/prerequisites`),
  planner: () => get('/planner'),
  audit: () => get('/audit'),

  // Academic progress
  enrollments: () => get('/enrollments'),
  enroll: (programId) => post('/enrollments', { program_id: programId }),
  enrollCore: () => post('/enrollments/core'),
  unenroll: (id) => del(`/enrollments/${id}`),
  completions: () => get('/completions'),
  addCompletion: (data) => post('/completions', data),
  updateCompletion: (id, data) => put(`/completions/${id}`, data),
  removeCompletion: (id) => del(`/completions/${id}`),

  // Community board
  categories: () => get('/categories'),
  createCategory: (data) => post('/categories', data),
  deleteCategory: (id, moveTo) => del(`/categories/${id}${qs({ move_to: moveTo })}`),
  posts: (filters) => get('/posts', filters),
  trendingTags: (limit) => get('/hashtags/trending', { limit }),
  post: (id) => get(`/posts/${id}`),
  createPost: (data) => post('/posts', data),
  updatePost: (id, data) => put(`/posts/${id}`, data),
  deletePost: (id) => del(`/posts/${id}`),
  uploadMedia: upload,
  deleteUpload: (id) => del(`/uploads/${id}`),
  repost: (id, data) => post(`/posts/${id}/repost`, data),
  unrepost: (id) => del(`/posts/${id}/repost`),
  addComment: (postId, data) => post(`/posts/${postId}/comments`, data),
  updateComment: (id, body) => put(`/comments/${id}`, { body }),
  deleteComment: (id) => del(`/comments/${id}`),

  // Reviews
  reviews: (code) => get(`/courses/${code}/reviews`),
  addReview: (code, data) => post(`/courses/${code}/reviews`, data),
  updateReview: (id, data) => put(`/reviews/${id}`, data),
  deleteReview: (id) => del(`/reviews/${id}`),

  // Likes & reports
  like: (targetType, targetId) => put(`/likes/${targetType}/${targetId}`),
  unlike: (targetType, targetId) => del(`/likes/${targetType}/${targetId}`),
  report: (data) => post('/reports', data),

  // Saved posts & followed courses
  bookmarks: () => get('/bookmarks'),
  saveBookmark: (postId) => put(`/bookmarks/${postId}`),
  removeBookmark: (postId) => del(`/bookmarks/${postId}`),
  follows: () => get('/follows'),
  follow: (code) => put(`/courses/${code}/follow`),
  unfollow: (code) => del(`/courses/${code}/follow`),
  feed: (limit) => get('/feed', { limit }),

  // Moderation (moderators only)
  moderationQueue: () => get('/moderation/reports'),
  moderate: (targetType, targetId, action) =>
    post('/moderation/decisions', { target_type: targetType, target_id: targetId, action }),
}
