import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter } from 'react-router'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { ApiError } from './api'
// Metropolis is Eneba's typeface (public domain). Only the three weights the
// site uses, and only Latin characters, to keep the download small.
import '@fontsource/metropolis/latin-400.css'
import '@fontsource/metropolis/latin-600.css'
import '@fontsource/metropolis/latin-800.css'
import './index.css'
import App from './App.tsx'

// One cache for the whole app. staleTime: results younger than 30 s are reused
// without asking the server again (the catalog changes rarely; prices and stock
// are re-checked at checkout anyway).
//
// retry: a 4xx means the request itself is wrong (for example ?page=0), so asking
// again cannot help and would only delay the error message. Network errors and
// 5xx may be temporary and get one more try.
const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 30_000,
      retry: (failureCount, error) => {
        const clientError = error instanceof ApiError && error.status < 500
        return !clientError && failureCount < 1
      },
    },
  },
})

// The `!` asserts the element exists: index.html always contains <div id="root">.
// StrictMode adds development-only checks (such as running effects twice) and does nothing in production.
// The providers make the cache and the current URL available to every component below them.
createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <BrowserRouter>
        <App />
      </BrowserRouter>
    </QueryClientProvider>
  </StrictMode>,
)
