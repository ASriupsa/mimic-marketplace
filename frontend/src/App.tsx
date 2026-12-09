import { Link, Navigate, Route, Routes, useParams } from 'react-router'
import { SiteHeader } from './components/SiteHeader'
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
          <Route path="/product/:slug" element={<ProductPlaceholder />} />
          <Route path="*" element={<NotFound />} />
        </Routes>
      </main>
    </>
  )
}

// Temporary: the product page arrives in step 7. It exists now so the store's
// links lead somewhere.
function ProductPlaceholder() {
  const { slug } = useParams()
  return (
    <section className="message-page">
      <h1>{slug}</h1>
      <p>The product page arrives in step 7.</p>
      <Link to="/store" className="button button-primary">
        Back to the store
      </Link>
    </section>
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
