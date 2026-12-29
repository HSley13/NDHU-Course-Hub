// Shows a post's or comment's photos and videos. Several items scroll
// sideways with snapping, like a carousel. `compact` (board cards, reposts)
// is a non-interactive preview of the first item with a "+N" badge, so it
// can sit inside a link to the post.
import { useTranslation } from 'react-i18next'

function Item({ media, className }) {
  if (media.kind === 'video') {
    return <video src={media.url} controls preload="metadata" playsInline className={className} />
  }
  return (
    <a href={media.url} target="_blank" rel="noopener noreferrer">
      <img src={media.url} alt="" loading="lazy" className={className} />
    </a>
  )
}

export default function MediaGallery({ media, compact }) {
  const { t } = useTranslation()
  if (!media?.length) return null

  if (compact) {
    const first = media[0]
    return (
      <div className="relative mt-2 overflow-hidden rounded-lg bg-slate-100">
        {first.kind === 'video' ? (
          <>
            <video src={first.url} muted preload="metadata" className="max-h-72 w-full object-cover" />
            <span className="absolute inset-0 flex items-center justify-center text-4xl text-white drop-shadow" aria-hidden="true">▶</span>
          </>
        ) : (
          <img src={first.url} alt="" loading="lazy" className="max-h-72 w-full object-cover" />
        )}
        {media.length > 1 && (
          <span className="absolute right-2 top-2 rounded-full bg-black/60 px-2 py-0.5 text-xs text-white">
            {t('media.more', { count: media.length - 1 })}
          </span>
        )}
      </div>
    )
  }

  return (
    <ul className="mt-3 flex snap-x snap-mandatory gap-2 overflow-x-auto" aria-label={t('media.gallery')}>
      {media.map((m) => (
        <li key={m.media_id} className={`snap-center ${media.length > 1 ? 'w-[85%]' : 'w-full'} shrink-0`}>
          <Item media={m} className="max-h-[32rem] w-full rounded-lg bg-slate-100 object-contain" />
        </li>
      ))}
    </ul>
  )
}
