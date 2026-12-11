import { Link, useLocation } from 'react-router'
import { useCart, useCurrentUser, useFilters } from '../api'
import { SearchBox } from './SearchBox'
import './SiteHeader.css'

// SiteHeader is shown on every page: logo, search box, cart and account links, and a
// menu row of platforms.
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

        <div className="header-actions">
          <CartLink />
          <AccountLinks />
        </div>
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

// CartLink: a cart icon with the number of keys in the cart. The count comes
// from the same cached cart as the cart page, so adding an item updates it.
function CartLink() {
  const cart = useCart()
  const count = cart.data?.count ?? 0
  return (
    <Link to="/cart" className="header-cart" aria-label={`Cart, ${count} ${count === 1 ? 'item' : 'items'}`}>
      <svg className="header-account-icon" viewBox="0 0 24 24" aria-hidden="true">
        <path d="M3 4h2l2.4 11h11.2L21 8H6.5" fill="none" stroke="currentColor" strokeWidth="2" />
        <circle cx="9" cy="19.5" r="1.5" fill="currentColor" />
        <circle cx="17" cy="19.5" r="1.5" fill="currentColor" />
      </svg>
      {count > 0 && <span className="header-cart-count">{count}</span>}
    </Link>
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
