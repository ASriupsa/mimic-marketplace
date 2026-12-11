import { useQuery } from '@tanstack/react-query'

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

// postJSON sends body as JSON. The Content-Type header is required: the
// backend refuses other types as a guard against cross-site requests.
function postJSON<T>(url: string, body: unknown = {}): Promise<T> {
  return request<T>(url, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  })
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
