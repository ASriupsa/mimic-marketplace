// Products have no cover art (a deliberate choice: no publisher artwork in the
// repo or hotlinked from other servers). Instead each game gets a generated
// cover whose colour comes from its slug.

// coverHue turns a slug into a hue on the colour wheel (0-359). The same slug
// always gives the same hue, so a game keeps its colour on every page and visit.
//
// It uses FNV-1a, a small well-known string hash. A simpler "hash * 31 + char"
// was tried first and put 7 of the 34 seed games in the same green band, because
// it mixes similar slugs poorly; FNV-1a spreads them evenly round the wheel.
export function coverHue(slug: string): number {
  let hash = 0x811c9dc5 // FNV's standard 32-bit starting value
  for (const ch of slug) {
    hash ^= ch.charCodeAt(0) // mix in the character (XOR)
    // Multiply by FNV's prime. Math.imul multiplies as 32-bit integers, as the
    // algorithm expects; a plain * would produce an imprecise floating-point
    // number. `>>> 0` reads the result as non-negative.
    hash = Math.imul(hash, 0x01000193) >>> 0
  }
  return hash % 360
}
