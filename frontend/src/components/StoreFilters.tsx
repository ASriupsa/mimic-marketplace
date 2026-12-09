import { useState, type FormEvent } from 'react'
import type { Filters } from '../api'
import { centsToEuros, eurosToCents } from '../money'
import './StoreFilters.css'

type Props = {
  filters: Filters | undefined // undefined while /api/filters is loading
  params: URLSearchParams
  // change receives a function that edits a copy of the params; the page applies it.
  change: (edit: (p: URLSearchParams) => void) => void
}

// StoreFilters is the store's left column: one panel per filter, as on Eneba.
// The URL is the only place filter values are kept: this component reads them
// from params and writes them back through change, so a filtered page can be
// bookmarked, shared, and undone with the browser's Back button.
export function StoreFilters({ filters, params, change }: Props) {
  // Whether the panels are open on a phone. This is screen state, not a filter,
  // so it lives in useState rather than in the URL.
  const [open, setOpen] = useState(false)

  // A checkbox adds or removes one value of a repeated param (?platform=a&platform=b).
  function toggle(key: string, slug: string) {
    change((p) => {
      const selected = p.getAll(key)
      p.delete(key)
      const next = selected.includes(slug) ? selected.filter((s) => s !== slug) : [...selected, slug]
      next.forEach((s) => p.append(key, s))
    })
  }

  // The price boxes are applied together when the form is submitted (Enter or Apply),
  // not on every keystroke: typing "25" would otherwise filter by "2" first.
  function applyPrice(event: FormEvent<HTMLFormElement>) {
    event.preventDefault() // stop the browser's own form submit, which would reload the page
    const form = new FormData(event.currentTarget)
    change((p) => {
      setOrDelete(p, 'min_price', centsParam(String(form.get('min') ?? '')))
      setOrDelete(p, 'max_price', centsParam(String(form.get('max') ?? '')))
    })
  }

  const minCents = params.get('min_price')
  const maxCents = params.get('max_price')
  // Each ticked box counts once; a price range counts once.
  const activeCount =
    params.getAll('platform').length +
    params.getAll('region').length +
    (minCents !== null || maxCents !== null ? 1 : 0)

  return (
    // On phones the panels are hidden until the Filters button opens them (see
    // StoreFilters.css); on wider screens the button is hidden and panels always show.
    <aside className={open ? 'filters filters-open' : 'filters'} aria-label="Filters">
      <button
        type="button"
        className="button filters-toggle"
        aria-expanded={open}
        onClick={() => setOpen(!open)}
      >
        {open ? 'Hide filters' : 'Filters'}
        {activeCount > 0 && ` (${activeCount})`}
      </button>

      <section className="filters-panel">
        <h2 className="filters-title">Price range (EUR)</h2>
        {/* key: when the URL changes (Back button, Clear filters), React rebuilds
            the form so the boxes show the URL's values instead of stale typing. */}
        <form key={params.toString()} onSubmit={applyPrice} className="filters-price">
          <input
            className="input"
            name="min"
            inputMode="decimal"
            placeholder="Min"
            aria-label="Minimum price in euros"
            defaultValue={minCents ? centsToEuros(Number(minCents)) : ''}
          />
          <span aria-hidden="true">–</span>
          <input
            className="input"
            name="max"
            inputMode="decimal"
            placeholder="Max"
            aria-label="Maximum price in euros"
            defaultValue={maxCents ? centsToEuros(Number(maxCents)) : ''}
          />
          <button type="submit" className="button filters-apply">
            Apply
          </button>
        </form>
      </section>

      <CheckboxGroup title="Platform" paramKey="platform" options={filters?.platforms} params={params} toggle={toggle} />
      <CheckboxGroup title="Region" paramKey="region" options={filters?.regions} params={params} toggle={toggle} />

      {activeCount > 0 && (
        <button
          type="button"
          className="button filters-clear"
          // Keeps the search (q) and sort: only the filters in this column are cleared.
          onClick={() =>
            change((p) => ['platform', 'region', 'min_price', 'max_price'].forEach((k) => p.delete(k)))
          }
        >
          Clear filters
        </button>
      )}
    </aside>
  )
}

type GroupProps = {
  title: string
  paramKey: string
  options: Filters['platforms'] | undefined
  params: URLSearchParams
  toggle: (key: string, slug: string) => void
}

function CheckboxGroup({ title, paramKey, options, params, toggle }: GroupProps) {
  const selected = params.getAll(paramKey)
  return (
    <fieldset className="filters-panel">
      <legend className="filters-title">{title}</legend>
      {options === undefined && <p className="filters-loading">Loading…</p>}
      {options?.map((o) => (
        <label key={o.slug} className="filters-checkbox">
          <input type="checkbox" checked={selected.includes(o.slug)} onChange={() => toggle(paramKey, o.slug)} />
          {o.name}
        </label>
      ))}
    </fieldset>
  )
}

function setOrDelete(p: URLSearchParams, key: string, value: string) {
  if (value === '') {
    p.delete(key)
  } else {
    p.set(key, value)
  }
}

// centsParam converts a typed euro amount into the cents the backend expects;
// an empty or unusable value becomes '' and so removes the limit.
function centsParam(euros: string): string {
  const cents = eurosToCents(euros)
  return cents === null ? '' : String(cents)
}
