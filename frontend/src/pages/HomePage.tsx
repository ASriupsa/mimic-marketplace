import { useMemo } from 'react'
import { Link } from 'react-router'
import { useFilters, useHome, type BannerBlock, type HomeBlock, type ProductsBlock } from '../api'
import { Cover } from '../components/Cover'
import { ProductTile } from '../components/ProductTile'
import { formatCents } from '../money'
import './HomePage.css'

// HomePage draws the blocks GET /api/home returns, in the order it returns
// them. Which blocks there are, and what is in them, is decided on the server
// (home_blocks and backend/home.go); this file only knows how to draw each type.
export function HomePage() {
  const home = useHome()
  const filters = useFilters()

  const platformNames = useMemo(
    () => new Map(filters.data?.platforms.map((p) => [p.slug, p.name])),
    [filters.data],
  )

  return (
    <div className="home">
      <title>Mimic Marketplace: game keys from trusted sellers</title>
      {/* Every page has one h1; here the blocks carry the visible headings. */}
      <h1 className="visually-hidden">Mimic Marketplace</h1>

      {home.isPending && <p>Loading…</p>}
      {home.isError && (
        <p className="error">
          Could not load the homepage: {home.error.message}. <Link to="/store">Browse the store</Link>
        </p>
      )}
      {home.data?.blocks.map((block) => (
        <HomeBlockView key={block.id} block={block} platformNames={platformNames} />
      ))}
      {/* All blocks hidden (sold out, switched off): the page still leads somewhere. */}
      {home.data?.blocks.length === 0 && (
        <p>
          <Link to="/store">Browse all games</Link>
        </p>
      )}
    </div>
  )
}

type BlockProps = {
  block: HomeBlock
  platformNames: Map<string, string>
}

// HomeBlockView picks the drawing for a block by its type. Inside each case,
// TypeScript has narrowed `block` to that one type, so block.product is only
// allowed under 'banner' and block.items only under 'products'.
function HomeBlockView({ block, platformNames }: BlockProps) {
  switch (block.type) {
    case 'banner':
      return <Banner block={block} />
    case 'products':
      return <ProductRow block={block} platformNames={platformNames} />
    default:
      // A block type added on the server after this code was written: skip it
      // rather than break the page.
      return null
  }
}

// Banner features one game: cover, title, text and its lowest price.
function Banner({ block }: { block: BannerBlock }) {
  const p = block.product
  return (
    <section className="home-banner" aria-labelledby={`home-block-${block.id}`}>
      <Cover slug={p.slug} name={p.name} coverUrl={p.cover_url} className="home-banner-cover" />
      <div className="home-banner-body">
        <h2 id={`home-block-${block.id}`}>{block.title}</h2>
        <p>{block.text}</p>
        <p className="home-banner-price">
          <span>From</span> {formatCents(p.from_price_cents)}
        </p>
        <Link to={`/product/${p.slug}`} className="button button-primary">
          Compare {p.offer_count} offers
        </Link>
      </div>
    </section>
  )
}

// ProductRow is a titled row of game tiles that scrolls sideways when it is
// wider than the page, like Eneba's homepage rows.
function ProductRow({ block, platformNames }: { block: ProductsBlock; platformNames: Map<string, string> }) {
  return (
    <section className="home-row" aria-labelledby={`home-block-${block.id}`}>
      <div className="home-row-head">
        <h2 id={`home-block-${block.id}`}>{block.title}</h2>
        {block.link && (
          <Link to={block.link} className="home-row-link">
            See all
          </Link>
        )}
      </div>
      <ul className="home-row-items">
        {block.items.map((item) => (
          <li key={item.slug}>
            <ProductTile product={item} platformNames={platformNames} discountPercent={item.discount_percent} />
          </li>
        ))}
      </ul>
    </section>
  )
}
