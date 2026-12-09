// Prices travel as integer euro cents (see the backend); only display code
// turns them into euros.

// One shared formatter: creating an Intl.NumberFormat is slow compared to using one.
const euros = new Intl.NumberFormat('en-IE', { style: 'currency', currency: 'EUR' })

// formatCents(2599) === "€25.99"
export function formatCents(cents: number): string {
  return euros.format(cents / 100)
}

// eurosToCents turns what a user typed into a price filter ("25", "25.5",
// "25,50") into cents. It returns null for an empty or unusable value, which the
// store treats as "no limit".
export function eurosToCents(input: string): number | null {
  const value = Number(input.trim().replace(',', '.'))
  if (input.trim() === '' || !Number.isFinite(value) || value < 0) {
    return null
  }
  // Math.round, not a plain * 100: 19.99 * 100 is 1998.9999999999998 in floating point.
  return Math.round(value * 100)
}

// centsToEuros is the reverse, for showing a filter value from the URL in its input box.
export function centsToEuros(cents: number): string {
  return cents % 100 === 0 ? String(cents / 100) : (cents / 100).toFixed(2)
}
