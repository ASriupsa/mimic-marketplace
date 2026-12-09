import { Link, Navigate, Route, Routes, useParams } from 'react-router'
import { StorePage } from './pages/StorePage'

// App maps URLs to pages. Every page shares the header above <Routes>.
export default function App() {
  return (
    <>
      <header className="site-header">
        <Link to="/store" className="logo">
          Mimic Marketplace
        </Link>
      </header>
      <main>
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
    <section>
      <h1>{slug}</h1>
      <p>The product page arrives in step 7.</p>
      <Link to="/store">Back to the store</Link>
    </section>
  )
}

function NotFound() {
  return (
    <section>
      <h1>Page not found</h1>
      <Link to="/store">Go to the store</Link>
    </section>
  )
}
