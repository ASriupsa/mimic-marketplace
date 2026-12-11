import { useState } from 'react'
import { Link, useNavigate } from 'react-router'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { ApiError, cartQueryKey, checkout, ordersQueryKey, useCart, type PaymentMethod } from '../api'
import { formatCents } from '../money'
import './CheckoutPage.css'

// CheckoutPage shows what is being bought and takes the (simulated) payment.
// It is behind <RequireAuth>: the brief's flow asks for sign-in between
// checkout and payment, and the cart was merged into the account on sign-in.
export function CheckoutPage() {
  const cart = useCart()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const [method, setMethod] = useState<PaymentMethod>('test_card')

  // One idempotency key per payment attempt. useState with a function runs it
  // only on the first render, so re-renders keep the same key. A retry after a
  // network error sends this key again, and the server answers with the order
  // it already made instead of charging twice.
  const [attemptKey, setAttemptKey] = useState(() => crypto.randomUUID())

  const pay = useMutation({
    mutationFn: () => checkout(method, attemptKey),
    onSuccess: (order) => {
      // Cache the order for its page, and mark the cart (now emptied of what
      // was bought) and the order history as out of date.
      queryClient.setQueryData(['order', String(order.id)], order)
      queryClient.invalidateQueries({ queryKey: cartQueryKey })
      queryClient.invalidateQueries({ queryKey: ordersQueryKey })
      navigate(`/orders/${order.id}`, { replace: true })
    },
    onError: (error) => {
      // Declined (402) or expired (410): that attempt is over, and the next
      // click is a new one, so it gets a new key. After anything else (no
      // answer, a server error) the key is kept, so a retry cannot pay twice.
      if (error instanceof ApiError && (error.status === 402 || error.status === 410)) {
        setAttemptKey(crypto.randomUUID())
      }
      // The cart may have changed (keys released, stock gone): show it fresh.
      queryClient.invalidateQueries({ queryKey: cartQueryKey })
    },
  })

  if (cart.isPending) {
    return <p>Loading…</p>
  }
  if (cart.isError) {
    return <p className="error">Could not load your cart: {cart.error.message}</p>
  }
  if (cart.data.items.length === 0) {
    return (
      <section className="message-page">
        <title>Checkout | Mimic Marketplace</title>
        <h1>Nothing to pay for</h1>
        <p>Your cart is empty.</p>
        <Link to="/store" className="button button-primary">
          Go to the store
        </Link>
      </section>
    )
  }

  return (
    <section className="checkout">
      <title>Checkout | Mimic Marketplace</title>
      <h1>Checkout</h1>

      <div className="checkout-layout">
        <div className="checkout-panel">
          <h2>Your order</h2>
          <ul className="checkout-lines">
            {cart.data.items.map((item) => (
              <li key={item.offer_id}>
                <span>
                  {item.quantity} × {item.product_name}
                  <span className="checkout-muted">
                    {' '}
                    {item.platform_name} · {item.region_name}
                  </span>
                </span>
                <strong>{formatCents(item.price_cents * item.quantity)}</strong>
              </li>
            ))}
          </ul>
          <Link to="/cart" className="checkout-edit">
            Edit cart
          </Link>
        </div>

        <form
          className="checkout-panel"
          onSubmit={(e) => {
            e.preventDefault()
            pay.mutate()
          }}
        >
          <h2>Payment</h2>
          {/* fieldset + legend group the two choices under one label for screen readers. */}
          <fieldset className="checkout-methods" disabled={pay.isPending}>
            <legend className="visually-hidden">Payment method</legend>
            <label className="checkout-method">
              <input
                type="radio"
                name="method"
                checked={method === 'test_card'}
                onChange={() => setMethod('test_card')}
              />
              Test card: payment approved
            </label>
            <label className="checkout-method">
              <input
                type="radio"
                name="method"
                checked={method === 'test_declined'}
                onChange={() => setMethod('test_declined')}
              />
              Test card: payment declined
            </label>
          </fieldset>
          <p className="checkout-muted">
            This shop only simulates payment: no card details are asked for and no money is taken.
          </p>

          {pay.isError && (
            <p className="error" role="alert">
              {pay.error.message}
            </p>
          )}

          <button type="submit" className="button button-primary checkout-pay" disabled={pay.isPending}>
            {pay.isPending ? 'Paying…' : `Pay ${formatCents(cart.data.total_cents)}`}
          </button>
        </form>
      </div>
    </section>
  )
}
