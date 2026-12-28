// Highlights the words of a search query inside a piece of text.
//
// Matching is case-insensitive and by substring, so it also works for
// Chinese (no spaces between words). It builds React elements, never HTML
// strings, so user text can't inject markup.

const escapeRegExp = (s) => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')

/** Splits text into [{text, match}] parts for the given query. */
export function highlightParts(text, query) {
  const terms = (query || '').trim().split(/\s+/).filter(Boolean)
  if (!text || terms.length === 0) return [{ text: text || '', match: false }]

  // Longest terms first so "data structures" beats "data" in alternation
  terms.sort((a, b) => b.length - a.length)
  const re = new RegExp(`(${terms.map(escapeRegExp).join('|')})`, 'gi')
  return text
    .split(re)
    .filter((part) => part !== '')
    .map((part) => ({ text: part, match: terms.some((t) => t.toLowerCase() === part.toLowerCase()) }))
}

export default function Highlight({ text, query }) {
  return highlightParts(text, query).map((part, i) =>
    part.match ? (
      <mark key={i} className="rounded bg-amber-200 px-0.5 text-inherit">{part.text}</mark>
    ) : (
      <span key={i}>{part.text}</span>
    ),
  )
}
