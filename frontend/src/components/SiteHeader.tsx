import { Link, useLocation } from 'react-router'
import { useCurrentUser, useFilters } from '../api'
import { SearchBox } from './SearchBox'
import './SiteHeader.css'

// SiteHeader is shown on every page: logo, search box, account links, and a
// menu row of platforms. The cart link joins it in step 9.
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

        <AccountLinks />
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

// AccountLinks: the account's email when signed in, otherwise links to sign in
// or create an account that bring the visitor back to this page afterwards.
function AccountLinks() {
  const me = useCurrentUser()
  const location = useLocation()

  if (me.isPending || me.isError) {
    return null // nothing rather than a wrong guess; a failed check shows on private pages
  }
  if (me.data) {
    return (
      <Link to="/account" className="header-account" title="Your account">
        <PersonIcon />
        <span className="header-account-email">{me.data.email}</span>
      </Link>
    )
  }

  // On the sign-in pages themselves, keep their own ?next= instead of pointing back at them.
  const onAuthPage = location.pathname === '/signin' || location.pathname === '/signup'
  const query = onAuthPage
    ? location.search
    : `?next=${encodeURIComponent(location.pathname + location.search)}`
  return (
    <div className="header-account">
      <PersonIcon />
      <Link to={`/signin${query}`}>Sign in</Link>
      <span aria-hidden="true">|</span>
      <Link to={`/signup${query}`}>Create account</Link>
    </div>
  )
}

function PersonIcon() {
  return (
    <svg className="header-account-icon" viewBox="0 0 24 24" aria-hidden="true">
      <circle cx="12" cy="8" r="4" fill="none" stroke="currentColor" strokeWidth="2" />
      <path d="M4 21c0-4.4 3.6-7 8-7s8 2.6 8 7" fill="none" stroke="currentColor" strokeWidth="2" />
    </svg>
  )
}
