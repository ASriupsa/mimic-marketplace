import { useEffect, useState } from 'react'

// Shape of the JSON returned by GET /api/health. Must match the json tags on
// healthResponse in backend/main.go; TypeScript cannot check across that boundary.
type Health = {
  status: string
  database: string
}

// The page is in exactly one of these states at a time. The shared `kind` field
// lets TypeScript know which other fields exist, so e.g. reading `health`
// while still loading is a compile error rather than a runtime crash.
type State =
  | { kind: 'loading' }
  | { kind: 'ok'; health: Health }
  | { kind: 'error'; message: string }

function App() {
  const [state, setState] = useState<State>({ kind: 'loading' })

  // The empty list [] at the end means: run this once, after the first render,
  // not again on every re-render.
  useEffect(() => {
    const controller = new AbortController()

    fetch('/api/health', { signal: controller.signal })
      .then(async (res) => {
        // Read the body for any status: a 503 still says what is down.
        // `as Health` trusts the server's shape; nothing verifies it at runtime.
        const body = (await res.json()) as Health
        setState({ kind: 'ok', health: body })
      })
      .catch((err: unknown) => {
        // Aborting (see the cleanup below) also lands here; that is expected, not an error.
        if (controller.signal.aborted) return
        setState({ kind: 'error', message: err instanceof Error ? err.message : String(err) })
      })

    // Cleanup: React calls this when the component is removed. In development,
    // StrictMode mounts, removes and re-mounts every component once to expose
    // missing cleanups; aborting here stops the first request from finishing
    // after the component that started it is gone.
    return () => controller.abort()
  }, [])

  return (
    <main>
      <h1>Eneba Marketplace</h1>
      <h2>Backend health</h2>
      {state.kind === 'loading' && <p>Checking…</p>}
      {state.kind === 'error' && <p className="error">Backend unreachable: {state.message}</p>}
      {state.kind === 'ok' && (
        <dl>
          <dt>API</dt>
          <dd className={state.health.status === 'ok' ? 'ok' : 'error'}>{state.health.status}</dd>
          <dt>Database</dt>
          <dd className={state.health.database === 'ok' ? 'ok' : 'error'}>{state.health.database}</dd>
        </dl>
      )}
    </main>
  )
}

export default App
