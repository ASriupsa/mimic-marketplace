import { useMemo } from 'react'
import { useSearchParams } from 'react-router'
import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { fetchFilters, fetchProducts } from '../api'
import { Pager } from '../components/Pager'
import { ProductTile } from '../components/ProductTile'
import { StoreFilters } from '../components/StoreFilters'

// StorePage lists every product, filtered and sorted by the URL's search params.
// The params use the backend's names, so they are passed to /api/products as they are.
export function StorePage() {
  const [params, setParams] = useSearchParams()

  // Platforms and regions almost never change: fetch them once per visit.
  const filters = useQuery({
    queryKey: ['filters'],
    queryFn: ({ signal }) => fetchFilters(signal),
    staleTime: Infinity,
  })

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

  const data = products.data
  const pageCount = data ? Math.ceil(data.total / data.page_size) : 0

  return (
    <div className="store">
      <StoreFilters filters={filters.data} params={params} change={change} />

      <section className="results" aria-busy={products.isFetching}>
        {products.isPending && <p>Loading games…</p>}
        {products.isError && <p className="error">Could not load games: {products.error.message}</p>}

        {data && (
          <>
            <p className="result-count">
              {data.total} {data.total === 1 ? 'game' : 'games'}
            </p>
            {data.items.length === 0 ? (
              <p>No games match these filters.</p>
            ) : (
              <div className="grid">
                {data.items.map((product) => (
                  <ProductTile key={product.slug} product={product} platformNames={platformNames} />
                ))}
              </div>
            )}
            <Pager page={data.page} pageCount={pageCount} onPageChange={goToPage} />
          </>
        )}
      </section>
    </div>
  )
}
