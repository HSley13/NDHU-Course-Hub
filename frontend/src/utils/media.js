// Upload rules, mirroring the backend (handler/media.go), so the form can
// reject a file before sending 50 MB over a phone connection.

export const IMAGE_TYPES = ['image/jpeg', 'image/png', 'image/gif', 'image/webp']
export const VIDEO_TYPES = ['video/mp4', 'video/webm']
export const ACCEPT = [...IMAGE_TYPES, ...VIDEO_TYPES].join(',')
const MB = 1024 * 1024

/** Returns an i18n key explaining why a file can't be uploaded, or null. */
export function mediaProblem(file) {
  if (IMAGE_TYPES.includes(file.type)) return file.size > 10 * MB ? 'media.imageTooLarge' : null
  if (VIDEO_TYPES.includes(file.type)) return file.size > 50 * MB ? 'media.videoTooLarge' : null
  return 'media.badType'
}
