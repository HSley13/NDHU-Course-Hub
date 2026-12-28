// Safe Markdown rendering for user content (posts and comments).
//
// Security model:
//   - Raw HTML in the source is dropped (skipHtml), so <script>, <iframe>,
//     onerror=… etc. can never reach the DOM. react-markdown builds React
//     elements, never innerHTML.
//   - react-markdown's default urlTransform strips javascript:/data: URLs.
//   - Images are rendered as links: arbitrary remote images would let a post
//     track readers (or embed huge files).
//   - External links open in a new tab without leaking window.opener.
import ReactMarkdown from 'react-markdown'
import remarkGfm from 'remark-gfm'

const components = {
  a: ({ node, href, children, ...props }) => {
    const external = /^https?:\/\//i.test(href || '')
    return (
      <a href={href} {...props} {...(external ? { target: '_blank', rel: 'noopener noreferrer nofollow' } : {})}>
        {children}
      </a>
    )
  },
  img: ({ src, alt }) => (
    <a href={src} target="_blank" rel="noopener noreferrer nofollow">
      🖼 {alt || src}
    </a>
  ),
}

export default function Markdown({ children, className = '' }) {
  return (
    <div className={`markdown ${className}`}>
      <ReactMarkdown remarkPlugins={[remarkGfm]} skipHtml components={components}>
        {children || ''}
      </ReactMarkdown>
    </div>
  )
}
