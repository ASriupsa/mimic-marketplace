import { Link, Navigate, Route, Routes } from 'react-router'
import { RequireAuth } from './components/RequireAuth'
import { SiteHeader } from './components/SiteHeader'
import { AccountPage } from './pages/AccountPage'
import { AuthPage } from './pages/AuthPage'
import { ProductPage } from './pages/ProductPage'
import { StorePage } from './pages/StorePage'

// App maps URLs to pages. Every page shares the header above <Routes>.
export default function App() {
  return (
    <>
      <SiteHeader />
      <main className="page">
        <Routes>
          {/* No homepage until step 10; the store is the start page until then. */}
          <Route path="/" element={<Navigate to="/store" replace />} />
          <Route path="/store" element={<StorePage />} />
          <Route path="/product/:slug" element={<ProductPage />} />
          <Route path="/signin" element={<AuthPage mode="signin" />} />
          <Route path="/signup" element={<AuthPage mode="signup" />} />
          <Route
            path="/account"
            element={
              <RequireAuth>
                <AccountPage />
              </RequireAuth>
            }
          />
          <Route path="*" element={<NotFound />} />
        </Routes>
      </main>
    </>
  )
}

function NotFound() {
  return (
    <section className="message-page">
      <h1>Page not found</h1>
      <p>There is nothing at this address.</p>
      <Link to="/store" className="button button-primary">
        Go to the store
      </Link>
    </section>
  )
}
