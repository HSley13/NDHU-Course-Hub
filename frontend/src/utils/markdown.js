/**
 * Turns Markdown into a short plain-text excerpt for list previews, so the
 * board shows "Exam tips" instead of "## **Exam** tips".
 *
 * It is a cheap regex pass, not a parser: good enough for one-line previews,
 * and the full post is always rendered with the real Markdown component.
 */
export function markdownExcerpt(md, maxLength = 200) {
  const text = (md || '')
    .replace(/```[\s\S]*?```/g, ' ') // fenced code blocks
    .replace(/`([^`]*)`/g, '$1') // inline code
    .replace(/!\[([^\]]*)\]\([^)]*\)/g, '$1') // images → alt text
    .replace(/\[([^\]]*)\]\([^)]*\)/g, '$1') // links → link text
    .replace(/<[^>]+>/g, ' ') // raw HTML tags
    .replace(/^\s{0,3}(#{1,6}|>|[-*+]|\d+\.)\s+/gm, '') // headings, quotes, list markers
    .replace(/^\s*\[[ xX]\]\s+/gm, '') // task list boxes
    .replace(/^\s*\|?(\s*:?-+:?\s*\|)+\s*$/gm, ' ') // table separator rows
    .replace(/\|/g, ' ') // table cell pipes
    .replace(/(\*\*|~~|\*)(\S(?:.*?\S)?)\1/g, '$2') // * / ** / ~~ emphasis
    // _ / __ emphasis only at word boundaries, so CSIE_202 or snake_case survive
    .replace(/(^|[^\w])(__|_)(\S(?:.*?\S)?)\2(?!\w)/g, '$1$3')
    .replace(/\s+/g, ' ')
    .trim()

  return text.length > maxLength ? text.slice(0, maxLength - 1).trimEnd() + '…' : text
}
