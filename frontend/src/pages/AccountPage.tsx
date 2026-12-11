import { Link } from 'react-router'
import { useMutation } from '@tanstack/react-query'
import { signOut, useCurrentUser, useOrders, type OrderItem } from '../api'
import { formatCents } from '../money'
import { orderTimeFormat, statusLabels } from '../orders'
import './AccountPage.css'

// AccountPage is only reached through <RequireAuth> (see App.tsx), so a user is
// always signed in here. It shows the account and its order history.
export function AccountPage() {
  const me = useCurrentUser()
  const orders = useOrders()

  const signOutMutation = useMutation({
    mutationFn: signOut,
    onSuccess: () => {
      // A full page load rather than navigate(): it throws away everything the
      // app holds in memory, so nothing private (cart, orders) outlives the
      // session. It also avoids a race: with navigate() plus clearing the
      // cached user, RequireAuth re-rendered first, saw nobody still on
      // /account, and sent the visitor to the sign-in page instead.
      window.location.assign('/store')
    },
  })

  return (
    <section className="account">
      <title>Your account | Mimic Marketplace</title>
      <div className="account-head">
        <div>
          <h1>Your account</h1>
          <p>
            Signed in as <strong>{me.data?.email}</strong>
          </p>
        </div>
        <button
          type="button"
          className="button"
          disabled={signOutMutation.isPending}
          onClick={() => signOutMutation.mutate()}
        >
          Sign out
        </button>
      </div>
      {signOutMutation.isError && (
        <p className="error" role="alert">
          Could not sign out: {signOutMutation.error.message}
        </p>
      )}

      <h2>Your orders</h2>
      {orders.isPending && <p>Loading…</p>}
      {orders.isError && <p className="error">Could not load your orders: {orders.error.message}</p>}
      {orders.data?.length === 0 && (
        <p>
          No orders yet. <Link to="/store">Find a game</Link>
        </p>
      )}
      {orders.data && orders.data.length > 0 && (
        <ul className="account-orders">
          {orders.data.map((o) => (
            <li key={o.id}>
              <Link to={`/orders/${o.id}`} className="account-order">
                <span className="account-order-main">
                  <strong>Order {o.id}</strong>
                  <span className="account-muted">
                    {itemSummary(o.items)}
                  </span>
                </span>
                <span className="account-muted">{orderTimeFormat.format(new Date(o.created_at))}</span>
                <span className={`order-status order-status-${o.status}`}>{statusLabels[o.status]}</span>
                <strong>{formatCents(o.total_cents)}</strong>
              </Link>
            </li>
          ))}
        </ul>
      )}
    </section>
  )
}

// itemSummary names an order's games once each, with a count when there are
// several keys of one game: "3 × Hades, Celeste".
function itemSummary(items: OrderItem[]): string {
  const counts = new Map<string, number>()
  for (const item of items) {
    counts.set(item.product_name, (counts.get(item.product_name) ?? 0) + 1)
  }
  return [...counts].map(([name, n]) => (n > 1 ? `${n} × ${name}` : name)).join(', ')
}
