// Sending a visitor to sign in, and back to where they were afterwards.
// The page to return to travels in the URL: /signin?next=/account

// signInPath builds the sign-in link that returns to the given path.
export function signInPath(returnTo: string): string {
  return `/signin?next=${encodeURIComponent(returnTo)}`
}

// safeNext returns the ?next= value if it is a path on this site, otherwise
// the store. Without this check a link like /signin?next=https://super-evil.example
// would send people to another site right after they signed in on ours
// (an "open redirect"). "//super-evil.example" is also another site to a browser,
// and so is "/\super-evil.example" (browsers read the backslash as a slash).
export function safeNext(next: string | null): string {
  if (next && next.startsWith('/') && !next.startsWith('//') && !next.startsWith('/\\')) {
    return next
  }
  return '/store'
}
