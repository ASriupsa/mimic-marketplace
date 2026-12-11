import { Link, useNavigate, useParams, useSearchParams } from 'react-router'
import { useQuery } from '@tanstack/react-query'
import { ApiError, fetchProduct, useCart, useSetCartQuantity, type ProductOffer } from '../api'
import { Cover } from '../components/Cover'
import { formatCents } from '../money'
import './ProductPage.css'

// ProductPage shows one game and compares its sellers' offers. The platform
// and region choice lives in the URL (?platform=steam&region=europe) like the
// store filters, so a chosen view can be shared. Offers arrive cheapest first
// and are filtered here in the browser: a product has a few dozen offers at
// most, so changing the choice needs no new request.
export function ProductPage() {
  const { slug = '' } = useParams()
  const [params, setParams] = useSearchParams()
  const product = useQuery({
    queryKey: ['product', slug],
    queryFn: ({ signal }) => fetchProduct(slug, signal),
  })
  const cart = useCart()
  const setQuantity = useSetCartQuantity()
  const navigate = useNavigate()

  // Hooks must run in the same order on every render, so all of them are
  // above the early returns below.

  if (product.isPending) {
    return <p className="product-message">Loading…</p>
  }
  if (product.isError) {
    // instanceof checks which class created the error: only our ApiError has a status.
    if (product.error instanceof ApiError && product.error.status === 404) {
      return (
        <section className="message-page">
          <h1>Game not found</h1>
          <p>There is no game at this address.</p>
          <Link to="/store" className="button button-primary">
            Go to the store
          </Link>
        </section>
      )
    }
    return <p className="product-message error">Could not load this game: {product.error.message}</p>
  }

  const p = product.data
  const platform = params.get('platform') ?? ''
  const region = params.get('region') ?? ''
  const matching = p.offers.filter(
    (o) => (platform === '' || o.platform_slug === platform) && (region === '' || o.region_slug === region),
  )
  const best = matching[0] // offers are sorted cheapest first by the backend
  const sellerCount = new Set(matching.map((o) => o.seller_slug)).size

  // Changing the choice replaces the history entry instead of adding one, so
  // Back leaves the product page rather than stepping back through the chips.
  // (Read from window.location for the reason given in StorePage's change().)
  function choose(key: 'platform' | 'region', value: string) {
    const next = new URLSearchParams(window.location.search)
    if (value === '') {
      next.delete(key)
    } else {
      next.set(key, value)
    }
    setParams(next, { replace: true })
  }

  // How many of an offer are already in the cart, and how many more may be added.
  function inCart(offerId: number): number {
    return cart.data?.items.find((item) => item.offer_id === offerId)?.quantity ?? 0
  }
  function canAdd(o: ProductOffer): boolean {
    return inCart(o.id) < Math.min(o.stock, 10)
  }

  // The cart endpoint sets a quantity, so "add one" sends what is there plus one.
  function addToCart(o: ProductOffer, goToCart = false) {
    setQuantity.mutate(
      { offerId: o.id, quantity: inCart(o.id) + 1 },
      { onSuccess: () => goToCart && navigate('/cart') },
    )
  }

  // Buy now: add the best offer (unless it is already in the cart), then show the cart.
  function buyNow(o: ProductOffer) {
    if (inCart(o.id) > 0) {
      navigate('/cart')
    } else {
      addToCart(o, true)
    }
  }

  return (
    <article className="product">
      {/* React 19 moves a <title> rendered anywhere into the page's <head>. */}
      <title>{`${p.name} | Mimic Marketplace`}</title>

      <nav className="product-breadcrumb" aria-label="Breadcrumb">
        <Link to="/store">Store</Link>
        <span aria-hidden="true">›</span>
        <span aria-current="page">{p.name}</span>
      </nav>

      <div className="product-top">
        <Cover slug={p.slug} name={p.name} coverUrl={p.cover_url} className="product-cover" />

        <div className="product-info">
          <h1 className="product-name">{p.name}</h1>
          <dl className="product-facts">
            <Fact label="Platforms" value={names(p.offers, 'platform_slug', 'platform_name') || '—'} />
            <Fact label="Regions" value={names(p.offers, 'region_slug', 'region_name') || '—'} />
            <Fact label="Developer" value={p.developer} />
            <Fact label="Publisher" value={p.publisher} />
            <Fact label="Released" value={formatDate(p.release_date)} />
            <Fact label="Delivery" value="Digital key, shown right after payment" />
          </dl>
        </div>

        <aside className="product-buy" aria-label="Best price">
          {best ? (
            <>
              <p className="product-buy-label">Best price{choiceLabel(best, platform, region)}</p>
              <p className="product-buy-price">{formatCents(best.price_cents)}</p>
              <p>
                Sold by <strong>{best.seller_name}</strong> <Rating value={best.seller_rating} />
              </p>
              <p className="product-buy-muted">
                {best.platform_name} · {best.region_name}
              </p>
              <button
                type="button"
                className="button button-primary product-buy-now"
                disabled={setQuantity.isPending}
                onClick={() => buyNow(best)}
              >
                Buy now
              </button>
              <a href="#offers" className="button">
                Compare {matching.length} {matching.length === 1 ? 'offer' : 'offers'} from {sellerCount}{' '}
                {sellerCount === 1 ? 'seller' : 'sellers'}
              </a>
            </>
          ) : p.offers.length === 0 ? (
            <p className="product-buy-label">Sold out: no seller has a key for this game right now.</p>
          ) : (
            <>
              <p className="product-buy-label">No offers for this platform and region.</p>
              <button type="button" className="button" onClick={() => setParams({}, { replace: true })}>
                Show all offers
              </button>
            </>
          )}
        </aside>
      </div>

      {p.offers.length > 0 && (
        <section id="offers" className="product-section">
          <h2>Compare offers</h2>
          <Chips
            label="Platform"
            options={options(p.offers, 'platform_slug', 'platform_name')}
            selected={platform}
            onChoose={(v) => choose('platform', v)}
          />
          <Chips
            label="Region"
            options={options(p.offers, 'region_slug', 'region_name')}
            selected={region}
            onChoose={(v) => choose('region', v)}
          />

          {/* role="alert": announced by screen readers when it appears. */}
          {setQuantity.isError && (
            <p className="error" role="alert">
              Could not add to cart: {setQuantity.error.message}
            </p>
          )}

          {matching.length === 0 ? (
            <p className="product-buy-muted">No offers match. Try another platform or region.</p>
          ) : (
            <ul className="offers">
              {matching.map((o, i) => (
                <li key={o.id} className="offer">
                  <div className="offer-seller">
                    <strong>{o.seller_name}</strong> <Rating value={o.seller_rating} />
                    {i === 0 && <span className="offer-badge">Best price</span>}
                  </div>
                  <div className="offer-edition">
                    {o.platform_name} · {o.region_name}
                  </div>
                  <div className={o.stock <= 3 ? 'offer-stock offer-stock-low' : 'offer-stock'}>
                    {o.stock <= 3 ? `Only ${o.stock} left` : 'In stock'}
                  </div>
                  <div className="offer-price">{formatCents(o.price_cents)}</div>
                  <button
                    type="button"
                    className="button button-primary offer-add"
                    disabled={!canAdd(o) || setQuantity.isPending}
                    onClick={() => addToCart(o)}
                    aria-label={`Add to cart: ${o.seller_name}, ${o.platform_name}, ${o.region_name}`}
                  >
                    {inCart(o.id) > 0 ? `In cart (${inCart(o.id)}) +1` : 'Add to cart'}
                  </button>
                </li>
              ))}
            </ul>
          )}
        </section>
      )}

      <section className="product-section">
        <h2>About the game</h2>
        <p className="product-description">{p.description}</p>
      </section>
    </article>
  )
}

function Fact({ label, value }: { label: string; value: string }) {
  return (
    <>
      <dt>{label}</dt>
      <dd>{value}</dd>
    </>
  )
}

// A seller rating out of 5, e.g. "★ 4.9". The label gives screen readers the scale.
function Rating({ value }: { value: number }) {
  return (
    <span className="rating" aria-label={`Rated ${value.toFixed(1)} out of 5`}>
      ★ {value.toFixed(1)}
    </span>
  )
}

type Option = { slug: string; name: string }

// A row of single-choice buttons: "All" plus one per option.
// aria-pressed tells screen readers which one is chosen.
function Chips(props: { label: string; options: Option[]; selected: string; onChoose: (slug: string) => void }) {
  const all: Option[] = [{ slug: '', name: 'All' }, ...props.options]
  return (
    <div className="chips" role="group" aria-label={props.label}>
      <span className="chips-label">{props.label}</span>
      {all.map((o) => (
        <button
          key={o.slug}
          type="button"
          className="chip"
          aria-pressed={props.selected === o.slug}
          onClick={() => props.onChoose(o.slug)}
        >
          {o.name}
        </button>
      ))}
    </div>
  )
}

// options lists the distinct platforms (or regions) among the offers, by name.
// `keyof ProductOffer` restricts the field names to real fields of an offer.
function options(offers: ProductOffer[], slugField: keyof ProductOffer, nameField: keyof ProductOffer): Option[] {
  const bySlug = new Map<string, string>()
  for (const o of offers) {
    bySlug.set(String(o[slugField]), String(o[nameField]))
  }
  return [...bySlug].map(([slug, name]) => ({ slug, name })).sort((a, b) => a.name.localeCompare(b.name))
}

function names(offers: ProductOffer[], slugField: keyof ProductOffer, nameField: keyof ProductOffer): string {
  return options(offers, slugField, nameField)
    .map((o) => o.name)
    .join(', ')
}

// " on Steam, Europe" when a choice is made, so the box says what it is the best of.
function choiceLabel(best: ProductOffer, platform: string, region: string): string {
  const parts = [platform && best.platform_name, region && best.region_name].filter(Boolean)
  return parts.length > 0 ? ` on ${parts.join(', ')}` : ''
}

// "2022-02-25" -> "25 February 2022". The date is read as midnight UTC, so it is
// also formatted in UTC: in local time it could show as the day before.
const dateFormat = new Intl.DateTimeFormat('en-IE', { dateStyle: 'long', timeZone: 'UTC' })

function formatDate(isoDate: string): string {
  return dateFormat.format(new Date(isoDate))
}
