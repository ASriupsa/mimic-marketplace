import type { OrderStatus } from './api'

// Shared by the order page and the order history on the account page.

// What each status means to the buyer. Record<K, V> is an object type with a
// V for every K, so TypeScript reports a missing status here.
export const statusLabels: Record<OrderStatus, string> = {
  pending: 'Processing',
  paid: 'Paid',
  failed: 'Payment declined',
  expired: 'Expired',
}

// A purchase is a moment in time, so it is shown in the buyer's own time
// zone (unlike a game's release date, which is a calendar day).
export const orderTimeFormat = new Intl.DateTimeFormat('en-IE', { dateStyle: 'medium', timeStyle: 'short' })
