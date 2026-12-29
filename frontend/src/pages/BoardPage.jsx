import { useEffect, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { api } from '../utils/api'
import { useAsync } from '../utils/useAsync'
import { useAuth } from '../utils/AuthContext'
import { localized } from '../i18n'
import { Empty, ErrorBox, Loading, PageTitle, TimeAgo } from '../components/ui'
import LikeButton from '../components/LikeButton'
import { markdownExcerpt } from '../utils/markdown'
import Highlight from '../components/Highlight'
import { BookmarkButton } from '../components/ToggleButtons'
import { DeleteCategory, NewCategoryForm } from '../components/CategoryTools'
import { tagUrl } from '../utils/hashtags'
import { EmbeddedPost, RepostButton } from '../components/Repost'
import MediaGallery from '../components/MediaGallery'

export default function BoardPage() {
  const { t } = useTranslation()
  const { user } = useAuth()
  const [params, setParams] = useSearchParams()
  const category = params.get('category_id') || ''
  const sortParam = params.get('sort') || ''
  const q = params.get('q') || ''
  const tag = params.get('tag') || ''

  const categories = useAsync(() => api.categories(), [])
  const trending = useAsync(() => api.trendingTags(), [])
  const [search, setSearch] = useState(q)
  const [page, setPage] = useState(1)
  const [posts, setPosts] = useState([])
  const [hasMore, setHasMore] = useState(false)

  // While searching, relevance is the default and an extra option
  const sortOptions = q ? ['relevance', 'new', 'top'] : ['new', 'top']
  const sort = sortOptions.includes(sortParam) ? sortParam : sortOptions[0]
  const sortLabels = { relevance: t('board.sortRelevance'), new: t('board.sortNew'), top: t('board.sortTop') }

  // Only an explicitly chosen sort is kept in the URL
  const update = (patch) => {
    const next = { category_id: category, tag, sort: sortParam, q, ...patch }
    setParams(Object.fromEntries(Object.entries(next).filter(([, v]) => v)), { replace: true })
  }

  // Debounce the search box into the URL
  useEffect(() => {
    const id = setTimeout(() => search !== q && update({ q: search }), 300)
    return () => clearTimeout(id)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [search])

  // Filters changed → back to page 1
  useEffect(() => setPage(1), [category, tag, sort, q])

  const result = useAsync(
    () => api.posts({ category_id: category, tag, sort, q, page }),
    [category, tag, sort, q, page],
  )

  // Accumulate pages for "load more"
  useEffect(() => {
    if (!result.data) return
    setPosts((prev) => (page === 1 ? result.data.posts : [...prev, ...result.data.posts]))
    setHasMore(result.data.has_more)
  }, [result.data, page])

  const categoryById = Object.fromEntries((categories.data || []).map((c) => [c.category_id, c]))

  const chip = (active) =>
    `w-full rounded-lg px-3 py-2 text-left text-sm transition ${
      active ? 'bg-brand-50 font-medium text-accent-strong' : 'text-slate-600 hover:bg-slate-100'
    }`

  return (
    <div>
      <PageTitle actions={user && <Link to="/board/new" className="btn-primary">+ {t('board.newPost')}</Link>}>
        {t('board.title')}
      </PageTitle>

      <div className="grid gap-6 md:grid-cols-[220px_1fr]">
        <aside>
          <nav className="card flex gap-1 overflow-x-auto p-2 md:flex-col" aria-label={t('board.category')}>
            <button className={chip(!category)} onClick={() => update({ category_id: '' })}>{t('board.allCategories')}</button>
            {categories.data?.map((c) => (
              <button key={c.category_id} className={chip(category === String(c.category_id))}
                title={localized(c, 'description')} onClick={() => update({ category_id: String(c.category_id) })}>
                {localized(c, 'name')}
              </button>
            ))}
            {user && (
              <NewCategoryForm onCreated={(c) => { categories.reload(); update({ category_id: String(c.category_id) }) }} />
            )}
          </nav>
          {trending.data?.length > 0 && (
            <div className="card mt-4 p-3">
              <h2 className="mb-2 text-sm font-semibold text-slate-700">{t('hashtags.trending')}</h2>
              <ul className="flex flex-wrap gap-1.5">
                {trending.data.map((h) => (
                  <li key={h.name}>
                    <button className={`chip ${tag === h.name ? 'bg-brand-700 text-white' : 'bg-brand-50 text-accent'}`}
                      onClick={() => update({ tag: tag === h.name ? '' : h.name })}>
                      #{h.name}<span className="ml-1 opacity-70">{h.post_count}</span>
                    </button>
                  </li>
                ))}
              </ul>
            </div>
          )}
        </aside>

        <section>
          <div className="mb-4 flex flex-col gap-3 sm:flex-row">
            <input type="search" className="input flex-1" placeholder={t('board.searchPlaceholder')}
              aria-label={t('common.search')} value={search} onChange={(e) => setSearch(e.target.value)} />
            <div className="flex gap-1 rounded-lg bg-surface p-1 ring-1 ring-slate-200">
              {sortOptions.map((s) => (
                <button key={s} onClick={() => update({ sort: s })}
                  className={`rounded-md px-3 py-1.5 text-sm ${sort === s ? 'bg-brand-700 text-white' : 'text-slate-600'}`}>
                  {sortLabels[s]}
                </button>
              ))}
            </div>
          </div>

          {tag && (
            <p className="mb-4 flex items-center gap-2 text-sm text-slate-600">
              {t('hashtags.showing')} <span className="chip bg-brand-50 font-medium text-accent">#{tag}</span>
              <button className="btn-ghost px-2 py-1 text-xs" onClick={() => update({ tag: '' })}>✕ {t('hashtags.clear')}</button>
            </p>
          )}
          {user?.is_moderator && categoryById[category] && (
            <DeleteCategory key={category} category={categoryById[category]} categories={categories.data}
              onDeleted={() => { categories.reload(); update({ category_id: '' }) }} />
          )}
          <ErrorBox error={result.error} onRetry={result.reload} />
          {result.loading && page === 1 ? (
            <Loading />
          ) : posts.length === 0 ? (
            <Empty>{t('board.empty')}</Empty>
          ) : (
            <ul className="space-y-3">
              {posts.map((p) => (
                <li key={p.post_id}>
                  <PostCard post={p} category={categoryById[p.category_id]} query={q} />
                </li>
              ))}
            </ul>
          )}
          {hasMore && (
            <div className="mt-4 text-center">
              <button className="btn-secondary" disabled={result.loading} onClick={() => setPage((n) => n + 1)}>
                {result.loading ? t('common.loading') : t('common.loadMore')}
              </button>
            </div>
          )}
        </section>
      </div>
    </div>
  )
}

export function PostMeta({ post, category }) {
  const { t } = useTranslation()
  return (
    <div className="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-slate-500">
      {category && <span className="chip bg-brand-50 text-accent">{localized(category, 'name')}</span>}
      {post.course_code && (
        <Link to={`/courses/${post.course_code}`} className="chip bg-slate-100 font-mono text-slate-600 hover:bg-slate-200">
          {post.course_code}
        </Link>
      )}
      <span className="font-medium text-slate-600">{post.author?.display_name || t('common.anonymous')}</span>
      <span>·</span>
      <TimeAgo date={post.created_at} />
    </div>
  )
}

function PostCard({ post, category, query }) {
  const { t } = useTranslation()
  return (
    <article className="card transition hover:border-slate-300">
      <div className="min-w-0">
        {post.repost_of_id && (
          <p className="mb-1 text-xs font-medium text-emerald-700">
            🔁 {t('reposts.reposted', { name: post.author?.display_name || t('common.anonymous') })}
          </p>
        )}
        <PostMeta post={post} category={category} />
        <Link to={`/board/${post.post_id}`} className="mt-1 block">
          {post.title && (
            <h2 className="font-semibold text-slate-900 hover:text-accent"><Highlight text={post.title} query={query} /></h2>
          )}
          {post.body && (
            <p className="mt-1 line-clamp-2 text-sm text-slate-600">
              <Highlight text={markdownExcerpt(post.body)} query={query} />
            </p>
          )}
        </Link>
        {post.media?.length > 0 && (
          <Link to={`/board/${post.post_id}`} className="block"><MediaGallery compact media={post.media} /></Link>
        )}
        {post.repost_of_id && <EmbeddedPost original={post.repost_of} />}
        {post.hashtags?.length > 0 && (
          <p className="mt-1 flex flex-wrap gap-x-2 text-xs">
            {post.hashtags.slice(0, 6).map((h) => (
              <Link key={h} to={tagUrl(h)} className="text-accent hover:underline">#{h}</Link>
            ))}
          </p>
        )}
        <div className="mt-2 flex items-center gap-3 text-xs text-slate-500">
          <LikeButton small targetType="post" targetId={post.post_id} liked={post.liked} count={post.like_count} />
          <span>💬 {t('board.comments', { count: post.comment_count })}</span>
          <RepostButton post={post} />
          <BookmarkButton postId={post.post_id} bookmarked={post.is_bookmarked} />
        </div>
      </div>
    </article>
  )
}
