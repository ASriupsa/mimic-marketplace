import { useMemo } from 'react'
import { useSearchParams } from 'react-router'
import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { fetchProducts, useFilters } from '../api'
import { Pager } from '../components/Pager'
import { ProductTile } from '../components/ProductTile'
import { StoreFilters } from '../components/StoreFilters'
import './StorePage.css'

// The keys must match sortOrders in backend/store.go. "relevance" is offered
// only while there is a search; it is then the backend's default order.
const sortLabels: Record<string, string> = {
  relevance: 'Best match',
  newest: 'Newest',
  price_asc: 'Price: low to high',
  price_desc: 'Price: high to low',
  name: 'Name: A to Z',
}

// StorePage lists every product, filtered and sorted by the URL's search params.
// The params use the backend's names, so they are passed to /api/products as they are.
export function StorePage() {
  const [params, setParams] = useSearchParams()
  const filters = useFilters()

  // The query key contains the params, so each filter combination is cached
  // separately and a change of filters starts a new request (aborting the old one).
  // keepPreviousData keeps the old results on screen while the new ones load,
  // instead of flashing an empty page on every click.
  const products = useQuery({
    queryKey: ['products', params.toString()],
    queryFn: ({ signal }) => fetchProducts(params, signal),
    placeholderData: keepPreviousData,
  })

  // Built only when the filter list changes, not on every render.
  const platformNames = useMemo(
    () => new Map(filters.data?.platforms.map((p) => [p.slug, p.name])),
    [filters.data],
  )

  // change applies an edit to a copy of the params and puts the result in the URL.
  // Any filter change returns to page 1: page 3 of the old results may not exist.
  //
  // The copy is taken from window.location, not from `params`: React Router
  // updates the address bar at once but re-renders a moment later, so two quick
  // clicks would otherwise both start from the older params and the second
  // would erase the first one's change.
  function change(edit: (p: URLSearchParams) => void) {
    const next = new URLSearchParams(window.location.search)
    edit(next)
    next.delete('page')
    setParams(next)
  }

  function goToPage(page: number) {
    const next = new URLSearchParams(window.location.search)
    next.set('page', String(page))
    setParams(next)
    window.scrollTo({ top: 0 })
  }

  const query = params.get('q') ?? ''
  const data = products.data
  const pageCount = data ? Math.ceil(data.total / data.page_size) : 0

  return (
    <>
      <h1 className="store-heading">{query ? `Results for “${query}”` : 'All games'}</h1>

      <div className="store">
        <StoreFilters filters={filters.data} params={params} change={change} />

        <section className="store-results" aria-busy={products.isFetching}>
          <div className="store-toolbar">
            <p className="store-count">
              Results found: <strong>{data ? data.total : '…'}</strong>
            </p>

            {query && (
              <button
                type="button"
                className="store-chip"
                aria-label={`Remove search “${query}”`}
                // sort=relevance means nothing without a search (the backend
                // rejects it), so it goes with the search.
                onClick={() =>
                  change((p) => {
                    p.delete('q')
                    if (p.get('sort') === 'relevance') p.delete('sort')
                  })
                }
              >
                Search: {query}
                <span aria-hidden="true">×</span>
              </button>
            )}

            <label className="store-sort">
              Sort by
              <select
                value={params.get('sort') ?? (query ? 'relevance' : 'newest')}
                onChange={(e) => change((p) => p.set('sort', e.target.value))}
              >
                {Object.entries(sortLabels)
                  .filter(([value]) => value !== 'relevance' || query !== '')
                  .map(([value, label]) => (
                  <option key={value} value={value}>
                    {label}
                  </option>
                ))}
              </select>
            </label>
          </div>

          {products.isPending && <p className="store-message">Loading games…</p>}
          {products.isError && (
            <p className="store-message error">Could not load games: {products.error.message}</p>
          )}

          {data && data.items.length === 0 && (
            <p className="store-message">No games match these filters. Try removing some.</p>
          )}
          {data && data.items.length > 0 && (
            <div className="store-grid">
              {data.items.map((product) => (
                <ProductTile key={product.slug} product={product} platformNames={platformNames} />
              ))}
            </div>
          )}
          {data && <Pager page={data.page} pageCount={pageCount} onPageChange={goToPage} />}
        </section>
      </div>
    </>
  )
}
