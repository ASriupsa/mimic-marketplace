import { useState, type FormEvent } from 'react'
import { Link, Navigate, useNavigate, useSearchParams } from 'react-router'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { cartQueryKey, meQueryKey, signIn, signUp, useCurrentUser, type Credentials } from '../api'
import { safeNext } from '../signInRedirect'
import './AuthPage.css'

type Props = { mode: 'signin' | 'signup' }

// AuthPage is both /signin and /signup: the same two fields, a different
// endpoint and wording. After success it returns to ?next= (see signInRedirect.ts).
export function AuthPage({ mode }: Props) {
  const [params] = useSearchParams()
  const next = safeNext(params.get('next'))
  const navigate = useNavigate()
  const queryClient = useQueryClient() // the shared cache, to store the new user in
  const me = useCurrentUser()

  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')

  const mutation = useMutation({
    mutationFn: (credentials: Credentials) => (mode === 'signin' ? signIn(credentials) : signUp(credentials)),
    onSuccess: (user) => {
      // Put the user straight into the "who is signed in" cache, so the header
      // and private pages update at once without asking the server again.
      queryClient.setQueryData(meQueryKey, user)
      // The server has just merged this browser's anonymous cart into the
      // user's cart; marking the cached cart stale makes it load again.
      queryClient.invalidateQueries({ queryKey: cartQueryKey })
      // replace: Back after signing in should not return to the sign-in form.
      navigate(next, { replace: true })
    },
  })

  // Already signed in (for example, opened /signin from a bookmark): nothing to do here.
  // The pending check stops this firing during our own successful sign-in,
  // which navigates by itself.
  if (me.data && !mutation.isPending && !mutation.isSuccess) {
    return <Navigate to={next} replace />
  }

  function submit(e: FormEvent) {
    e.preventDefault() // stop the browser's own form submission (a page reload)
    mutation.mutate({ email, password })
  }

  const isSignIn = mode === 'signin'
  // Keep ?next= when switching between the two forms.
  const otherLink = `${isSignIn ? '/signup' : '/signin'}?${params}`

  return (
    <section className="auth">
      <title>{`${isSignIn ? 'Sign in' : 'Create an account'} | Mimic Marketplace`}</title>
      <h1>{isSignIn ? 'Sign in' : 'Create an account'}</h1>

      <form className="auth-form" onSubmit={submit}>
        <label className="auth-field">
          Email
          {/* autoComplete values tell password managers what each field is,
              so they offer to fill it in (or to save a new password). */}
          <input
            className="input"
            type="email"
            autoComplete="email"
            required
            value={email}
            onChange={(e) => setEmail(e.target.value)}
          />
        </label>
        <label className="auth-field">
          Password
          <input
            className="input"
            type="password"
            autoComplete={isSignIn ? 'current-password' : 'new-password'}
            required
            minLength={isSignIn ? undefined : 8}
            maxLength={72}
            value={password}
            onChange={(e) => setPassword(e.target.value)}
          />
          {!isSignIn && <span className="auth-hint">At least 8 characters.</span>}
        </label>

        {/* role="alert" makes screen readers announce the message as it appears. */}
        {mutation.isError && (
          <p className="auth-error error" role="alert">
            {mutation.error.message}
          </p>
        )}

        <button type="submit" className="button button-primary" disabled={mutation.isPending}>
          {mutation.isPending ? 'Please wait…' : isSignIn ? 'Sign in' : 'Create account'}
        </button>
      </form>

      <p className="auth-switch">
        {isSignIn ? 'New here? ' : 'Already have an account? '}
        <Link to={otherLink}>{isSignIn ? 'Create an account' : 'Sign in'}</Link>
      </p>
    </section>
  )
}
