import type { ReactNode } from 'react'
import { Navigate, useLocation } from 'react-router'
import { useCurrentUser } from '../api'
import { signInPath } from '../signInRedirect'

// RequireAuth wraps a page that only signed-in users may see:
//   <RequireAuth><AccountPage /></RequireAuth>
// A visitor is sent to sign in, and comes back here afterwards.
// This only decides what the browser shows. The real protection is on the
// server, which checks the session cookie on every private request.
export function RequireAuth({ children }: { children: ReactNode }) {
  const me = useCurrentUser()
  const location = useLocation()

  if (me.isPending) {
    return <p>Loading…</p>
  }
  if (me.isError) {
    return <p className="error">Could not check whether you are signed in: {me.error.message}</p>
  }
  if (me.data === null) {
    // replace: Back from the sign-in page skips this page, which would only
    // redirect again.
    return <Navigate to={signInPath(location.pathname + location.search)} replace />
  }
  return children
}
