// Hashtags in post text, matching the backend's rule (handler/hashtag.go):
// # + letters/digits/underscores in any script, not right after a word
// character, #, & or /; at least one letter; at most 50 characters.

const TAG = /(^|[^\p{L}\p{N}_#&/])#([\p{L}\p{N}_]+)/gu
const MAX_TAG_LENGTH = 50

const isTag = (name) => /\p{L}/u.test(name) && [...name].length <= MAX_TAG_LENGTH

/** URL of the board filtered by a tag. */
export const tagUrl = (name) => `/board?tag=${encodeURIComponent(name.toLowerCase())}`

/** Splits text into [{text}] and [{tag}] parts. */
export function splitHashtags(text) {
  const parts = []
  let last = 0
  for (const m of text.matchAll(TAG)) {
    const [, before, name] = m
    if (!isTag(name)) continue
    const start = m.index + before.length
    if (start > last) parts.push({ text: text.slice(last, start) })
    parts.push({ tag: name })
    last = start + 1 + name.length
  }
  if (last < text.length) parts.push({ text: text.slice(last) })
  return parts
}

// Nodes whose text must stay as-is: code, and text that is already a link
const SKIP = new Set(['code', 'inlineCode', 'link', 'linkReference'])

/** remark plugin: turns #tags in text nodes into links to the tag's posts. */
export function remarkHashtags() {
  const visit = (node) => {
    if (!node.children || SKIP.has(node.type)) return
    node.children = node.children.flatMap((child) => {
      if (child.type !== 'text') {
        visit(child)
        return [child]
      }
      const parts = splitHashtags(child.value)
      if (!parts.some((p) => p.tag)) return [child]
      return parts.map((p) =>
        p.tag
          ? { type: 'link', url: tagUrl(p.tag), children: [{ type: 'text', value: `#${p.tag}` }] }
          : { type: 'text', value: p.text },
      )
    })
  }
  return visit
}
