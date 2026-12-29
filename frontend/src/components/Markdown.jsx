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
//   - #hashtags become links to the board filtered by that tag; links
//     inside the app use the router, so they don't reload the page.
//
// remark-breaks keeps single line breaks (like GitHub comments), so text
// written before Markdown support still reads the same.
import ReactMarkdown from 'react-markdown'
import remarkGfm from 'remark-gfm'
import remarkBreaks from 'remark-breaks'
import { Link, useInRouterContext } from 'react-router-dom'
import { remarkHashtags } from '../utils/hashtags'

function MarkdownLink({ href, children, ...props }) {
  const inRouter = useInRouterContext()
  if (inRouter && href?.startsWith('/') && !href.startsWith('//')) {
    return <Link to={href} {...props}>{children}</Link>
  }
  const external = /^https?:\/\//i.test(href || '')
  return (
    <a href={href} {...props} {...(external ? { target: '_blank', rel: 'noopener noreferrer nofollow' } : {})}>
      {children}
    </a>
  )
}

const components = {
  // eslint-disable-next-line no-unused-vars
  a: ({ node, ...props }) => <MarkdownLink {...props} />,
  img: ({ src, alt }) => (
    <a href={src} target="_blank" rel="noopener noreferrer nofollow">
      🖼 {alt || src}
    </a>
  ),
}

export default function Markdown({ children, className = '' }) {
  return (
    <div className={`markdown ${className}`}>
      <ReactMarkdown remarkPlugins={[remarkGfm, remarkBreaks, remarkHashtags]} skipHtml components={components}>
        {children || ''}
      </ReactMarkdown>
    </div>
  )
}
