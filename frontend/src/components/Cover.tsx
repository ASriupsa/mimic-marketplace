import type { CSSProperties } from 'react'
import { coverHue } from '../cover'
import './Cover.css'

type Props = {
  slug: string
  name: string
  coverUrl: string | null
  showTitle?: boolean // the `?` makes the prop optional; tiny covers leave the title out
  className?: string // extra class for the place it is used (size, spacing)
}

// Cover shows a game's cover: the image if there is one, otherwise the
// generated gradient (see cover.ts). Used by product tiles, search suggestions
// and the product page, so every place draws covers the same way.
// It is decorative: every place that uses it shows the game's name as text too.
export function Cover({ slug, name, coverUrl, showTitle = true, className = '' }: Props) {
  if (coverUrl) {
    return <img className={`cover ${className}`} src={coverUrl} alt="" />
  }
  return (
    // --hue is read by Cover.css to colour the gradient. TypeScript's
    // CSSProperties type does not list custom properties, hence the cast.
    <div
      className={`cover cover-generated ${className}`}
      style={{ '--hue': coverHue(slug) } as CSSProperties}
      aria-hidden="true"
    >
      {showTitle && <span className="cover-title">{name}</span>}
    </div>
  )
}
