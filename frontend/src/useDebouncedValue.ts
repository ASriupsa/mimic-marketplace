import { useEffect, useState } from 'react'

// useDebouncedValue returns `value`, but only after it has stopped changing for
// `delay` milliseconds. The search box uses it so that typing "witcher" sends
// one request when the typing pauses, not one per letter.
export function useDebouncedValue<T>(value: T, delay: number): T {
  const [debounced, setDebounced] = useState(value)

  useEffect(() => {
    const timer = setTimeout(() => setDebounced(value), delay)
    // The cleanup runs before the effect runs again, i.e. when value changes
    // within the delay: the pending timer is cancelled and a new one starts.
    return () => clearTimeout(timer)
  }, [value, delay])

  return debounced
}
