// Parts as a template sets them in a line, as every face sets them (docs/ARCHITECTURE.md, ADR-0003, Parts): words that
// stand as wholes, the mark between two held to the part before it, so a line breaks only after a mark and never opens
// with one; a part wider than its line breaks at its own spaces, its mark still on its last word. internal/typst lays
// this file out beside every template it compiles.

// The mark between two parts of a line, as the page writes it, and a space no line breaks at
#let part-mark = " · "
#let unbroken-space = "\u{a0}"

// Parts as words a line breaks only between: a part's spaces unbroken where it fits its line whole, as fits says of
// the part whole, apart where it does not, and the mark held to its last word but the last part's
#let parts-line(parts, fits) = {
  let part-end = part-mark.trim(at: end).replace(" ", unbroken-space)
  let marked = parts.enumerate().map(((index, part)) => if index < parts.len() - 1 { part + part-end } else { part })
  marked.map(part => {
    let whole = part.replace(" ", unbroken-space)
    if fits(whole) { whole } else { part }
  }).join(" ")
}
