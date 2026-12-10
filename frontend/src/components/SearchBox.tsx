import { useEffect, useRef, useState, type FormEvent, type KeyboardEvent } from 'react'
import { useNavigate } from 'react-router'
import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { fetchProducts } from '../api'
import { formatCents } from '../money'
import { useDebouncedValue } from '../useDebouncedValue'
import { Cover } from './Cover'
import './SearchBox.css'

const maxSuggestions = 6
const minLength = 2 // one letter matches nearly everything; wait for two

type Props = {
  // The search already in the URL (on /store?q=...), shown in the box.
  initialQuery: string
}

// SearchBox is the header's search: suggestions while typing, full results on
// Enter. Suggestions come from the same /api/products search as the results
// page, so the two can never disagree, and the request for "elden" is cached
// under the same key the Store page uses for /store?q=elden: pressing Enter
// shows results that are already loaded.
//
// Keyboard and screen-reader behaviour follows the ARIA "combobox" pattern:
// the input owns a listbox of options, and aria-activedescendant tells
// assistive technology which option the arrow keys have highlighted.
export function SearchBox({ initialQuery }: Props) {
  const navigate = useNavigate()
  const inputRef = useRef<HTMLInputElement>(null)
  const [text, setText] = useState(initialQuery)
  const [open, setOpen] = useState(false)
  const [active, setActive] = useState(-1) // highlighted option; -1 means none

  const query = useDebouncedValue(text.trim(), 200)
  const params = new URLSearchParams({ q: query })
  const suggestions = useQuery({
    queryKey: ['products', params.toString()],
    queryFn: ({ signal }) => fetchProducts(params, signal),
    enabled: query.length >= minLength,
    // While the next suggestions load, keep showing the previous ones.
    placeholderData: keepPreviousData,
  })

  const items = suggestions.data?.items.slice(0, maxSuggestions) ?? []
  const showList = open && query.length >= minLength && suggestions.data !== undefined

  // "/" anywhere on the page focuses the search box, unless the user is
  // already typing in a field.
  useEffect(() => {
    function onKeyDown(event: globalThis.KeyboardEvent) {
      const target = event.target as HTMLElement
      const typing = target.closest('input, textarea, select, [contenteditable]')
      if (event.key === '/' && !typing) {
        event.preventDefault() // do not type the "/" into the box
        inputRef.current?.focus()
      }
    }
    window.addEventListener('keydown', onKeyDown)
    // Remove the listener when the header unmounts, or it would pile up.
    return () => window.removeEventListener('keydown', onKeyDown)
  }, [])

  function close() {
    setOpen(false)
    setActive(-1)
  }

  // Choosing a game ends the search, so the box is emptied. (The key in
  // SiteHeader resets the box only when the URL's ?q= changes, which it does
  // not when going from /store to a product page.)
  function openProduct(slug: string) {
    close()
    setText('')
    inputRef.current?.blur()
    navigate(`/product/${slug}`)
  }

  // Enter with nothing highlighted (or the "See all" row): the full results page.
  function search(event?: FormEvent) {
    event?.preventDefault()
    close()
    inputRef.current?.blur()
    const q = text.trim()
    navigate(q === '' ? '/store' : `/store?${new URLSearchParams({ q })}`)
  }

  function onKeyDown(event: KeyboardEvent<HTMLInputElement>) {
    if (event.key === 'ArrowDown') {
      event.preventDefault() // stop the cursor jumping to the end of the text
      setOpen(true)
      setActive((i) => Math.min(i + 1, items.length - 1))
    } else if (event.key === 'ArrowUp') {
      event.preventDefault()
      setActive((i) => Math.max(i - 1, -1))
    } else if (event.key === 'Enter' && showList && items[active] !== undefined) {
      // A product is highlighted: open it instead of searching. (The index is
      // checked against items, which may have just been replaced by a shorter list.)
      event.preventDefault()
      openProduct(items[active].slug)
    } else if (event.key === 'Escape') {
      close()
    }
  }

  return (
    <form role="search" className="search" onSubmit={search}>
      <SearchIcon />
      <input
        ref={inputRef}
        name="q"
        type="search"
        value={text}
        placeholder="Search for games"
        aria-label="Search for games"
        autoComplete="off"
        role="combobox"
        aria-expanded={showList}
        aria-controls="search-suggestions"
        aria-autocomplete="list"
        aria-activedescendant={showList && active >= 0 ? `search-option-${active}` : undefined}
        onChange={(e) => {
          setText(e.target.value)
          setOpen(true)
          setActive(-1)
        }}
        onFocus={() => setOpen(true)}
        onBlur={close}
        onKeyDown={onKeyDown}
      />
      <kbd className="search-hint" aria-hidden="true">
        /
      </kbd>

      {showList && (
        <ul id="search-suggestions" role="listbox" className="search-list" aria-label="Suggestions">
          {items.length === 0 && <li className="search-empty">No games match “{query}”</li>}
          {items.map((item, i) => (
            <li
              key={item.slug}
              id={`search-option-${i}`}
              role="option"
              aria-selected={i === active}
              className="search-option"
              // mousedown fires before the input's blur; preventing it keeps the
              // list open long enough for the click to land.
              onMouseDown={(e) => e.preventDefault()}
              onMouseEnter={() => setActive(i)}
              onClick={() => openProduct(item.slug)}
            >
              <Cover
                slug={item.slug}
                name={item.name}
                coverUrl={item.cover_url}
                showTitle={false}
                className="search-option-cover"
              />
              <span className="search-option-name">{item.name}</span>
              <span className="search-option-price">{formatCents(item.from_price_cents)}</span>
            </li>
          ))}
          {suggestions.data && suggestions.data.total > 0 && (
            <li className="search-all" onMouseDown={(e) => e.preventDefault()} onClick={() => search()}>
              See all {suggestions.data.total} {suggestions.data.total === 1 ? 'result' : 'results'}
            </li>
          )}
        </ul>
      )}
    </form>
  )
}

// A magnifying glass drawn with SVG, so it stays sharp at any size and takes
// its colour from the text (currentColor).
function SearchIcon() {
  return (
    <svg className="search-icon" viewBox="0 0 24 24" width="20" height="20" aria-hidden="true">
      <circle cx="10.5" cy="10.5" r="6.5" fill="none" stroke="currentColor" strokeWidth="2.5" />
      <line x1="15.5" y1="15.5" x2="21" y2="21" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" />
    </svg>
  )
}
