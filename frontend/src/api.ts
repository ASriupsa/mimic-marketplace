import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'

// Everything that talks to the Go backend lives here, so pages never build URLs
// or parse responses themselves.
//
// The types mirror the JSON the backend sends (backend/store.go). TypeScript
// checks our code against them but cannot check the server, so when a Go struct
// changes, the matching type here must be changed by hand.

export type FilterOption = {
  slug: string
  name: string
}

export type Filters = {
  platforms: FilterOption[]
  regions: FilterOption[]
}

export type ProductCard = {
  slug: string
  name: string
  cover_url: string | null // null until cover images are added
  from_price_cents: number
  offer_count: number
  platforms: string[] // platform slugs; names come from Filters
}

export type ProductsPage = {
  items: ProductCard[]
  total: number
  page: number
  page_size: number
}

// ---- Homepage (backend/home.go) ----

// A game in a homepage block. `&` (an intersection type) means: every field
// of ProductCard, plus the ones listed here.
export type HomeProduct = ProductCard & {
  discount_percent: number | null // only set in the deals block
}

export type BannerBlock = {
  type: 'banner'
  id: number
  title: string
  text: string
  product: HomeProduct
}

export type ProductsBlock = {
  type: 'products'
  id: number
  title: string
  link?: string // where "See all" goes; absent means no link
  items: HomeProduct[]
}

// HomeBlock is a union: a value of one of the listed types. Each has a
// `type` with a fixed string, so checking block.type tells TypeScript which
// one it is (a "discriminated union"). The page also copes with a type it does
// not know, since the server may add one before this code is updated.
export type HomeBlock = BannerBlock | ProductsBlock

export type Home = {
  blocks: HomeBlock[]
}

// One seller's offer on the product page (productOffer in backend/product.go).
export type ProductOffer = {
  id: number
  price_cents: number
  stock: number // available keys
  seller_slug: string
  seller_name: string
  seller_rating: number
  platform_slug: string
  platform_name: string
  region_slug: string
  region_name: string
}

// productDetail in backend/product.go.
export type ProductDetail = {
  slug: string
  name: string
  description: string
  developer: string
  publisher: string
  release_date: string // "2022-02-25"
  cover_url: string | null
  offers: ProductOffer[] // only offers with stock, cheapest first
}

// ApiError keeps the HTTP status next to the message, so a page can tell
// "your filter is invalid" (400) from "the server is down" (5xx).
export class ApiError extends Error {
  status: number

  constructor(status: number, message: string) {
    super(message)
    this.status = status
  }
}

// request calls the backend and returns the parsed JSON body.
// fetch only rejects on network failure, not on 4xx/5xx, so the status is checked here.
// The session cookie needs no code: the API is on the same site as the page
// (Vite's proxy locally, Vercel's rewrite in production), and fetch sends
// same-site cookies by default.
async function request<T>(url: string, init?: RequestInit): Promise<T> {
  const res = await fetch(url, init)
  if (!res.ok) {
    // The backend sends {"error": "..."}; fall back to the status text if the
    // body is something else (for example an HTML error page from a proxy).
    const body = await res.json().catch(() => null)
    throw new ApiError(res.status, body?.error ?? `${res.status} ${res.statusText}`)
  }
  if (res.status === 204) {
    return undefined as T // No Content: success with no body to parse
  }
  return (await res.json()) as T
}

function getJSON<T>(url: string, signal?: AbortSignal): Promise<T> {
  return request<T>(url, { signal })
}

// sendJSON sends body as JSON. The Content-Type header is required: the
// backend refuses other types as a guard against cross-site requests.
function sendJSON<T>(method: 'POST' | 'PUT', url: string, body: unknown = {}, headers: Record<string, string> = {}): Promise<T> {
  return request<T>(url, {
    method,
    // ...headers copies the extra headers into this object.
    headers: { 'Content-Type': 'application/json', ...headers },
    body: JSON.stringify(body),
  })
}

function postJSON<T>(url: string, body: unknown = {}): Promise<T> {
  return sendJSON<T>('POST', url, body)
}

export function fetchFilters(signal?: AbortSignal): Promise<Filters> {
  return getJSON<Filters>('/api/filters', signal)
}

// useFilters is shared by the header menu and the store's filter panel. Both use
// the same query key, so TanStack Query makes one request and both read the
// cached result. Platforms and regions almost never change: fetch once per visit.
export function useFilters() {
  return useQuery({
    queryKey: ['filters'],
    queryFn: ({ signal }) => fetchFilters(signal),
    staleTime: Infinity,
  })
}

// useHome loads the homepage: the blocks, in order, with their content.
export function useHome() {
  return useQuery({
    queryKey: ['home'],
    queryFn: ({ signal }) => getJSON<Home>('/api/home', signal),
  })
}

// fetchProducts passes the store's search params straight through: the page
// keeps them in the URL using the same names the backend reads
// (platform, region, min_price, max_price, q, sort, page).
export function fetchProducts(params: URLSearchParams, signal?: AbortSignal): Promise<ProductsPage> {
  return getJSON<ProductsPage>(`/api/products?${params}`, signal)
}

// encodeURIComponent keeps the slug a single path segment whatever it contains.
export function fetchProduct(slug: string, signal?: AbortSignal): Promise<ProductDetail> {
  return getJSON<ProductDetail>(`/api/products/${encodeURIComponent(slug)}`, signal)
}

// ---- Accounts (backend/auth.go) ----

export type User = {
  id: number
  email: string
}

export type Credentials = {
  email: string
  password: string
}

// GET /api/auth/me answers {"user": null} when nobody is signed in.
type MeResponse = { user: User | null }

export function signUp(credentials: Credentials): Promise<User> {
  return postJSON<User>('/api/auth/signup', credentials)
}

export function signIn(credentials: Credentials): Promise<User> {
  return postJSON<User>('/api/auth/signin', credentials)
}

export function signOut(): Promise<void> {
  return postJSON<void>('/api/auth/signout')
}

export const meQueryKey = ['me']

// useCurrentUser tells any component who is signed in: data is the user, or
// null for a visitor. The header, private pages and (in step 9) checkout share
// this one cached request. It is never refetched on a timer: signing in and out
// happen through this app, and those update the cache directly (setQueryData).
export function useCurrentUser() {
  return useQuery({
    queryKey: meQueryKey,
    queryFn: async ({ signal }) => (await getJSON<MeResponse>('/api/auth/me', signal)).user,
    staleTime: Infinity,
  })
}

// ---- Cart (backend/cart.go) ----

export type CartItem = {
  offer_id: number
  quantity: number
  price_cents: number // the offer's current price
  stock: number // 0 if it sold out after being added
  product_slug: string
  product_name: string
  seller_name: string
  platform_name: string
  region_name: string
}

export type Cart = {
  items: CartItem[]
  total_cents: number
  count: number // number of keys
}

export const cartQueryKey = ['cart']

// useCart is shared by the header badge, the cart page and checkout.
// Changes come back from setCartQuantity as the whole new cart, which is put
// straight into this cache (see useSetCartQuantity), so no refetch is needed.
export function useCart() {
  return useQuery({
    queryKey: cartQueryKey,
    queryFn: ({ signal }) => getJSON<Cart>('/api/cart', signal),
  })
}

// setCartQuantity sets (not adds to) an offer's quantity; 0 removes it.
export function setCartQuantity(offerId: number, quantity: number): Promise<Cart> {
  return sendJSON<Cart>('PUT', `/api/cart/items/${offerId}`, { quantity })
}

// ---- Checkout and orders (backend/checkout.go, backend/orders.go) ----

export type OrderStatus = 'pending' | 'paid' | 'failed' | 'expired'

export type OrderItem = {
  product_slug: string
  product_name: string
  platform_name: string
  region_name: string
  seller_name: string
  price_cents: number
  key_code: string | null // only for paid orders
}

export type Order = {
  id: number
  status: OrderStatus
  total_cents: number
  created_at: string // ISO 8601 time, e.g. "2026-12-11T14:03:00Z"
  items: OrderItem[]
}

export type PaymentMethod = 'test_card' | 'test_declined'

// checkout pays for the whole cart. idempotencyKey identifies this payment
// attempt: sending the same one again returns the same order instead of
// paying twice.
export function checkout(paymentMethod: PaymentMethod, idempotencyKey: string): Promise<Order> {
  return sendJSON<Order>('POST', '/api/checkout', { payment_method: paymentMethod }, { 'Idempotency-Key': idempotencyKey })
}

export const ordersQueryKey = ['orders']

export function useOrders() {
  return useQuery({
    queryKey: ordersQueryKey,
    queryFn: ({ signal }) => getJSON<Order[]>('/api/orders', signal),
  })
}

// The order page builds its own query around this (it refetches while pending).
export function getOrder(id: string, signal?: AbortSignal): Promise<Order> {
  return getJSON<Order>(`/api/orders/${encodeURIComponent(id)}`, signal)
}

// useSetCartQuantity changes one cart line. The server answers with the whole
// new cart, which replaces the cached one: the header badge, the cart page and
// the product page all update at once, with no second request.
export function useSetCartQuantity() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ offerId, quantity }: { offerId: number; quantity: number }) => setCartQuantity(offerId, quantity),
    onSuccess: (cart) => queryClient.setQueryData(cartQueryKey, cart),
  })
}
