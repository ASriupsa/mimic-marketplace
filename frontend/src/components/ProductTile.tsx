import { Link } from 'react-router'
import type { ProductCard } from '../api'
import { formatCents } from '../money'

type Props = {
  product: ProductCard
  // slug -> display name, built once by the page from /api/filters.
  platformNames: Map<string, string>
}

// ProductTile is one game in a results grid. The Store uses it now; Search
// (step 6) will show the same tiles.
export function ProductTile({ product, platformNames }: Props) {
  return (
    <Link to={`/product/${product.slug}`} className="tile">
      {product.cover_url ? (
        <img className="tile-cover" src={product.cover_url} alt="" />
      ) : (
        // No cover yet: a placeholder keeps every tile the same size.
        <div className="tile-cover tile-cover-empty" aria-hidden="true">
          {product.name.charAt(0)}
        </div>
      )}
      <div className="tile-body">
        <h2 className="tile-name">{product.name}</h2>
        <p className="tile-platforms">
          {product.platforms.map((slug) => platformNames.get(slug) ?? slug).join(', ')}
        </p>
        <p className="tile-price">
          <span className="tile-from">From</span> {formatCents(product.from_price_cents)}
        </p>
        <p className="tile-offers">
          {product.offer_count} {product.offer_count === 1 ? 'offer' : 'offers'}
        </p>
      </div>
    </Link>
  )
}
