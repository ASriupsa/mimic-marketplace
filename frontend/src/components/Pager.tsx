type Props = {
  page: number
  pageCount: number
  onPageChange: (page: number) => void
}

// Pager shows "Previous / Page x of y / Next". It does not know about URLs; the
// page that uses it decides what changing the page means.
export function Pager({ page, pageCount, onPageChange }: Props) {
  if (pageCount <= 1) {
    return null // nothing to page through
  }
  return (
    <nav className="pager" aria-label="Pages">
      <button type="button" disabled={page <= 1} onClick={() => onPageChange(page - 1)}>
        Previous
      </button>
      <span>
        Page {page} of {pageCount}
      </span>
      <button type="button" disabled={page >= pageCount} onClick={() => onPageChange(page + 1)}>
        Next
      </button>
    </nav>
  )
}
