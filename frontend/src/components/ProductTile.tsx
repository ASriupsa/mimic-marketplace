import type { CSSProperties } from 'react'
import { Link } from 'react-router'
import type { ProductCard } from '../api'
import { coverHue } from '../cover'
import { formatCents } from '../money'
import './ProductTile.css'

type Props = {
  product: ProductCard
  // slug -> display name, built once by the page from /api/filters.
  platformNames: Map<string, string>
}

// ProductTile is one game in a results grid, laid out like Eneba's cards:
// cover, platform strip, name, offer count, "From" price. The Store uses it
// now; Search (step 6) will show the same tiles.
export function ProductTile({ product, platformNames }: Props) {
  const platforms = product.platforms.map((slug) => platformNames.get(slug) ?? slug).join(', ')

  return (
    <Link to={`/product/${product.slug}`} className="tile">
      {product.cover_url ? (
        <img className="tile-cover" src={product.cover_url} alt="" />
      ) : (
        // --hue is read by ProductTile.css to colour the gradient. TypeScript's
        // CSSProperties type does not list custom properties, hence the cast.
        <div className="tile-cover tile-cover-generated" style={{ '--hue': coverHue(product.slug) } as CSSProperties}>
          {/* Decorative: the real name is in the heading below. */}
          <span className="tile-cover-title" aria-hidden="true">
            {product.name}
          </span>
        </div>
      )}
      <p className="tile-platforms">{platforms}</p>
      <div className="tile-body">
        <h2 className="tile-name">{product.name}</h2>
        <p className="tile-offers">
          {product.offer_count} {product.offer_count === 1 ? 'offer' : 'offers'}
        </p>
        <p className="tile-from">From</p>
        <p className="tile-price">{formatCents(product.from_price_cents)}</p>
      </div>
    </Link>
  )
}
