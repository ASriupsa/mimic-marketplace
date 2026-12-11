import { useState } from 'react'
import { Link, useParams } from 'react-router'
import { useQuery } from '@tanstack/react-query'
import { ApiError, getOrder, type OrderItem, type OrderStatus } from '../api'
import { formatCents } from '../money'
import { orderTimeFormat, statusLabels } from '../orders'
import './OrderPage.css'

// OrderPage is where the buyer receives the keys (behind <RequireAuth>).
export function OrderPage() {
  const { id = '' } = useParams()
  const order = useQuery({
    queryKey: ['order', id],
    queryFn: ({ signal }) => getOrder(id, signal),
    // While an order is still being processed, ask again every 2 seconds
    // until it is paid or failed; then stop.
    refetchInterval: (query) => (query.state.data?.status === 'pending' ? 2000 : false),
  })

  if (order.isPending) {
    return <p>Loading…</p>
  }
  if (order.isError) {
    if (order.error instanceof ApiError && order.error.status === 404) {
      return (
        <section className="message-page">
          <h1>Order not found</h1>
          <Link to="/account" className="button">
            Your orders
          </Link>
        </section>
      )
    }
    return <p className="error">Could not load the order: {order.error.message}</p>
  }

  const o = order.data
  return (
    <section className="order">
      <title>{`Order ${o.id} | Mimic Marketplace`}</title>
      <nav className="order-breadcrumb" aria-label="Breadcrumb">
        <Link to="/account">Your orders</Link> <span aria-hidden="true">›</span> Order {o.id}
      </nav>

      <h1>Order {o.id}</h1>
      <p className="order-meta">
        {orderTimeFormat.format(new Date(o.created_at))} · {formatCents(o.total_cents)} ·{' '}
        <span className={`order-status order-status-${o.status}`}>{statusLabels[o.status]}</span>
      </p>

      <StatusMessage status={o.status} />

      <ul className="order-items">
        {o.items.map((item, i) => (
          <OrderLine key={i} item={item} />
        ))}
      </ul>
    </section>
  )
}

function StatusMessage({ status }: { status: OrderStatus }) {
  switch (status) {
    case 'paid':
      return <p className="order-message">Thank you! Your keys are below. Each one can be activated once.</p>
    case 'pending':
      return <p className="order-message">Your payment is being processed. This page updates by itself.</p>
    case 'failed':
      return (
        <p className="order-message">
          The payment was declined, so nothing was charged and the keys went back on sale.{' '}
          <Link to="/cart">Back to your cart</Link>
        </p>
      )
    case 'expired':
      return (
        <p className="order-message">
          This checkout was not completed in time, so nothing was charged. <Link to="/cart">Back to your cart</Link>
        </p>
      )
  }
}

function OrderLine({ item }: { item: OrderItem }) {
  const [copied, setCopied] = useState(false)
  // A const copy: after the `code &&` check below, TypeScript knows it is a
  // string, also inside the onClick function.
  const code = item.key_code

  async function copy(code: string) {
    // The clipboard API is asynchronous (it may ask the browser for
    // permission), hence await.
    await navigator.clipboard.writeText(code)
    setCopied(true)
    setTimeout(() => setCopied(false), 2000)
  }

  return (
    <li className="order-item">
      <div className="order-item-info">
        <Link to={`/product/${item.product_slug}`} className="order-item-name">
          {item.product_name}
        </Link>
        <span className="order-muted">
          {item.platform_name} · {item.region_name} · sold by {item.seller_name} · {formatCents(item.price_cents)}
        </span>
      </div>
      {code && (
        <div className="order-key">
          <code className="order-key-code">{code}</code>
          <button type="button" className="button" onClick={() => copy(code)}>
            {copied ? 'Copied' : 'Copy'}
          </button>
          <span className="order-muted">Activate on {item.platform_name}</span>
        </div>
      )}
    </li>
  )
}
