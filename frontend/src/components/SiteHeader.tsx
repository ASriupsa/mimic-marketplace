import { Link, useLocation } from 'react-router'
import { useFilters } from '../api'
import { SearchBox } from './SearchBox'
import './SiteHeader.css'

// SiteHeader is shown on every page: logo, search box, and a menu row of
// platforms. Cart and sign-in links join it in steps 8 and 9.
export function SiteHeader() {
  const location = useLocation()
  const filters = useFilters()

  // On the store, the box shows the current search; elsewhere it starts empty.
  const currentQuery =
    location.pathname === '/store' ? (new URLSearchParams(location.search).get('q') ?? '') : ''

  return (
    <header className="header">
      <div className="header-top">
        <Link to="/store" className="header-logo" aria-label="Mimic Marketplace, go to the store">
          <span className="header-logo-mark" aria-hidden="true">
            M
          </span>
          Mimic Marketplace
        </Link>

        {/* key: when the URL's search changes (a new search, the Back button),
            React creates a fresh SearchBox whose text starts from the URL. */}
        <SearchBox key={currentQuery} initialQuery={currentQuery} />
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
