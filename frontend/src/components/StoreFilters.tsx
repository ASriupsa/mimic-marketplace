import type { FormEvent } from 'react'
import type { Filters } from '../api'
import { centsToEuros, eurosToCents } from '../money'

type Props = {
  filters: Filters | undefined // undefined while /api/filters is loading
  params: URLSearchParams
  // change receives a function that edits a copy of the params; the page applies it.
  change: (edit: (p: URLSearchParams) => void) => void
}

// The keys must match sortOrders in backend/store.go.
const sortLabels: Record<string, string> = {
  newest: 'Newest',
  price_asc: 'Price: low to high',
  price_desc: 'Price: high to low',
  name: 'Name: A to Z',
}

// StoreFilters is the store's left column. The URL is the only place filter
// values are kept: this component reads them from params and writes them back
// through change, so a filtered page can be bookmarked, shared, and undone with
// the browser's Back button.
export function StoreFilters({ filters, params, change }: Props) {
  // A checkbox adds or removes one value of a repeated param (?platform=a&platform=b).
  function toggle(key: string, slug: string) {
    change((p) => {
      const selected = p.getAll(key)
      p.delete(key)
      const next = selected.includes(slug) ? selected.filter((s) => s !== slug) : [...selected, slug]
      next.forEach((s) => p.append(key, s))
    })
  }

  // Text boxes are applied together when the form is submitted (Enter or Apply).
  function applyText(event: FormEvent<HTMLFormElement>) {
    event.preventDefault() // stop the browser's own form submit, which would reload the page
    const form = new FormData(event.currentTarget)
    change((p) => {
      setOrDelete(p, 'q', String(form.get('q') ?? '').trim())
      setOrDelete(p, 'min_price', centsParam(String(form.get('min') ?? '')))
      setOrDelete(p, 'max_price', centsParam(String(form.get('max') ?? '')))
    })
  }

  const minCents = params.get('min_price')
  const maxCents = params.get('max_price')

  return (
    <aside className="filters">
      {/* key: when the URL changes (Back button, Clear all), React rebuilds the
          form so the boxes show the URL's values instead of stale typing. */}
      <form key={params.toString()} onSubmit={applyText} className="filter-group">
        <label>
          Name
          <input name="q" type="search" defaultValue={params.get('q') ?? ''} placeholder="e.g. elden" />
        </label>
        <div className="price-range">
          <label>
            Min €
            <input name="min" inputMode="decimal" defaultValue={minCents ? centsToEuros(Number(minCents)) : ''} />
          </label>
          <label>
            Max €
            <input name="max" inputMode="decimal" defaultValue={maxCents ? centsToEuros(Number(maxCents)) : ''} />
          </label>
        </div>
        <button type="submit">Apply</button>
      </form>

      <label className="filter-group">
        Sort by
        <select value={params.get('sort') ?? 'newest'} onChange={(e) => change((p) => p.set('sort', e.target.value))}>
          {Object.entries(sortLabels).map(([value, label]) => (
            <option key={value} value={value}>
              {label}
            </option>
          ))}
        </select>
      </label>

      <CheckboxGroup title="Platform" paramKey="platform" options={filters?.platforms} params={params} toggle={toggle} />
      <CheckboxGroup title="Region" paramKey="region" options={filters?.regions} params={params} toggle={toggle} />

      <button type="button" onClick={() => change((p) => [...p.keys()].forEach((k) => p.delete(k)))}>
        Clear all
      </button>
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
    <fieldset className="filter-group">
      <legend>{title}</legend>
      {options === undefined && <p>Loading…</p>}
      {options?.map((o) => (
        <label key={o.slug} className="checkbox">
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
