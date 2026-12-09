import type { FormEvent } from 'react'
import { Link, useLocation, useNavigate } from 'react-router'
import { useFilters } from '../api'
import './SiteHeader.css'

// SiteHeader is shown on every page: logo, search box, and a menu row of
// platforms. Cart and sign-in links join it in steps 8 and 9.
export function SiteHeader() {
  const navigate = useNavigate()
  const location = useLocation()
  const filters = useFilters()

  // On the store, the box shows the current search; elsewhere it starts empty.
  const params = new URLSearchParams(location.search)
  const currentQuery = location.pathname === '/store' ? (params.get('q') ?? '') : ''

  // A search starts a fresh store listing: other filters are dropped, as on Eneba.
  // Step 6 replaces the simple name match behind /store?q= with typo-tolerant search.
  function search(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const q = String(new FormData(event.currentTarget).get('q') ?? '').trim()
    navigate(q === '' ? '/store' : `/store?${new URLSearchParams({ q })}`)
  }

  return (
    <header className="header">
      <div className="header-top">
        <Link to="/store" className="header-logo" aria-label="Mimic Marketplace, go to the store">
          <span className="header-logo-mark" aria-hidden="true">
            M
          </span>
          Mimic Marketplace
        </Link>

        {/* key: rebuild the box when the URL's search changes (Back button). */}
        <form key={currentQuery} role="search" className="header-search" onSubmit={search}>
          <SearchIcon />
          <input
            name="q"
            type="search"
            defaultValue={currentQuery}
            placeholder="Search for games"
            aria-label="Search for games"
          />
        </form>
      </div>

      <nav className="header-menu" aria-label="Platforms">
        <Link to="/store">All games</Link>
        {filters.data?.platforms.map((p) => (
          <Link key={p.slug} to={`/store?platform=${p.slug}`}>
            {p.name}
          </Link>
        ))}
      </nav>
    </header>
  )
}

// A magnifying glass drawn with SVG, so it stays sharp at any size and takes
// its colour from the text (currentColor).
function SearchIcon() {
  return (
    <svg className="header-search-icon" viewBox="0 0 24 24" width="20" height="20" aria-hidden="true">
      <circle cx="10.5" cy="10.5" r="6.5" fill="none" stroke="currentColor" strokeWidth="2.5" />
      <line x1="15.5" y1="15.5" x2="21" y2="21" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" />
    </svg>
  )
}
