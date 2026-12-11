import { Link } from 'react-router'
import { useCart, useSetCartQuantity, type CartItem } from '../api'
import { Cover } from '../components/Cover'
import { formatCents } from '../money'
import './CartPage.css'

// CartPage lists what is in the cart. It works signed out (the cart is kept on
// the server under an anonymous cookie); signing in is needed only to pay.
export function CartPage() {
  const cart = useCart()
  const setQuantity = useSetCartQuantity()

  if (cart.isPending) {
    return <p>Loading…</p>
  }
  if (cart.isError) {
    return <p className="error">Could not load your cart: {cart.error.message}</p>
  }

  const { items, total_cents } = cart.data // destructuring: two fields as two variables
  if (items.length === 0) {
    return (
      <section className="message-page">
        <title>Cart | Mimic Marketplace</title>
        <h1>Your cart is empty</h1>
        <p>Find a game and choose an offer to add it here.</p>
        <Link to="/store" className="button button-primary">
          Go to the store
        </Link>
      </section>
    )
  }

  // A line asks for more keys than are left (stock fell after it was added).
  // Checkout would refuse it, so the button is held back until it is fixed.
  const shortOfStock = items.some((item) => item.quantity > item.stock)

  return (
    <section className="cart">
      <title>Cart | Mimic Marketplace</title>
      <h1>Your cart</h1>

      <div className="cart-layout">
        <ul className="cart-lines">
          {items.map((item) => (
            <CartLine
              key={item.offer_id}
              item={item}
              busy={setQuantity.isPending}
              onQuantity={(quantity) => setQuantity.mutate({ offerId: item.offer_id, quantity })}
            />
          ))}
        </ul>

        <aside className="cart-summary" aria-label="Order summary">
          <p className="cart-summary-row">
            <span>Total</span>
            <strong className="cart-total">{formatCents(total_cents)}</strong>
          </p>
          {setQuantity.isError && (
            <p className="error" role="alert">
              {setQuantity.error.message}
            </p>
          )}
          {shortOfStock ? (
            <p className="error">Some items have fewer keys left than you chose. Lower the quantity or remove them.</p>
          ) : (
            <Link to="/checkout" className="button button-primary">
              Continue to checkout
            </Link>
          )}
          <p className="cart-note">Keys are delivered on the order page right after payment.</p>
        </aside>
      </div>
    </section>
  )
}

type LineProps = {
  item: CartItem
  busy: boolean
  onQuantity: (quantity: number) => void // 0 removes the line
}

function CartLine({ item, busy, onQuantity }: LineProps) {
  // Offer quantities up to what is in stock (at most 10), but always include
  // the current one, so the menu can show it even when stock has fallen.
  const max = Math.max(Math.min(item.stock, 10), item.quantity)
  // Array.from({ length: n }, fn) builds [fn(0), fn(1), ...]: here 1 to max.
  const choices = Array.from({ length: max }, (_, i) => i + 1)

  return (
    <li className="cart-line">
      <Link to={`/product/${item.product_slug}`} className="cart-line-cover" tabIndex={-1} aria-hidden="true">
        {/* Cart lines carry no cover_url: covers are generated from the slug (cover.ts). */}
        <Cover slug={item.product_slug} name={item.product_name} coverUrl={null} showTitle={false} />
      </Link>

      <div className="cart-line-info">
        <Link to={`/product/${item.product_slug}`} className="cart-line-name">
          {item.product_name}
        </Link>
        <span className="cart-line-muted">
          {item.platform_name} · {item.region_name} · sold by {item.seller_name}
        </span>
        {item.quantity > item.stock && (
          <span className="error">{item.stock === 0 ? 'Sold out' : `Only ${item.stock} left`}</span>
        )}
      </div>

      <label className="cart-line-quantity">
        <span className="visually-hidden">Quantity of {item.product_name}</span>
        <select
          className="input"
          value={item.quantity}
          disabled={busy}
          onChange={(e) => onQuantity(Number(e.target.value))}
        >
          {choices.map((n) => (
            <option key={n} value={n}>
              {n}
            </option>
          ))}
        </select>
      </label>

      <div className="cart-line-price">
        {formatCents(item.price_cents * item.quantity)}
        {item.quantity > 1 && <span className="cart-line-muted">{formatCents(item.price_cents)} each</span>}
      </div>

      <button type="button" className="cart-line-remove" disabled={busy} onClick={() => onQuantity(0)}>
        Remove<span className="visually-hidden"> {item.product_name}</span>
      </button>
    </li>
  )
}
