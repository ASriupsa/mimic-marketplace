import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import './index.css'
import App from './App.tsx'

// The `!` asserts the element exists: index.html always contains <div id="root">.
// StrictMode adds development-only checks (such as running effects twice) and does nothing in production.
createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <App />
  </StrictMode>,
)
