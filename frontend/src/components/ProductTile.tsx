import { Link } from 'react-router'
import type { ProductCard } from '../api'
import { formatCents } from '../money'
import { Cover } from './Cover'
import './ProductTile.css'

type Props = {
  product: ProductCard
  // slug -> display name, built once by the page from /api/filters.
  platformNames: Map<string, string>
  // How far the price is below the usual one; shown in the homepage's deals row.
  discountPercent?: number | null
}

// ProductTile is one game in a results grid, laid out like Eneba's cards:
// cover, platform strip, name, offer count, "From" price. Used by the store
// (and so by search results) and by the homepage's rows.
export function ProductTile({ product, platformNames, discountPercent }: Props) {
  const platforms = product.platforms.map((slug) => platformNames.get(slug) ?? slug).join(', ')

  return (
    <Link to={`/product/${product.slug}`} className="tile">
      <Cover slug={product.slug} name={product.name} coverUrl={product.cover_url} />
      <p className="tile-platforms">{platforms}</p>
      <div className="tile-body">
        <h2 className="tile-name">{product.name}</h2>
        <p className="tile-offers">
          {product.offer_count} {product.offer_count === 1 ? 'offer' : 'offers'}
        </p>
        <p className="tile-from">
          From
          {/* != null is true for both null and undefined, and keeps 0 visible. */}
          {discountPercent != null && (
            <span className="tile-discount" title="Below the usual price">
              −{discountPercent}%
            </span>
          )}
        </p>
        <p className="tile-price">{formatCents(product.from_price_cents)}</p>
      </div>
    </Link>
  )
}
