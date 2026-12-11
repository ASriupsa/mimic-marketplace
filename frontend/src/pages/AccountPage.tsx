import { useMutation } from '@tanstack/react-query'
import { signOut, useCurrentUser } from '../api'

// AccountPage is only reached through <RequireAuth> (see App.tsx), so a user is
// always signed in here. Order history joins this page in step 9.
export function AccountPage() {
  const me = useCurrentUser()

  const signOutMutation = useMutation({
    mutationFn: signOut,
    onSuccess: () => {
      // A full page load rather than navigate(): it throws away everything the
      // app holds in memory, so nothing private (from step 9: cart, orders)
      // outlives the session. It also avoids a race: with navigate() plus
      // clearing the cached user, RequireAuth re-rendered first, saw nobody
      // still on /account, and sent the visitor to the sign-in page instead.
      window.location.assign('/store')
    },
  })

  return (
    <section className="message-page">
      <title>Your account | Mimic Marketplace</title>
      <h1>Your account</h1>
      <p>
        Signed in as <strong>{me.data?.email}</strong>
      </p>
      {signOutMutation.isError && (
        <p className="error" role="alert">
          Could not sign out: {signOutMutation.error.message}
        </p>
      )}
      <button
        type="button"
        className="button"
        disabled={signOutMutation.isPending}
        onClick={() => signOutMutation.mutate()}
      >
        Sign out
      </button>
    </section>
  )
}
