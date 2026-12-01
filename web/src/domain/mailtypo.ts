// The correction a mistyped mail address is offered (DESIGN.md, Form), as letter.SuggestionFor works it out for the
// terminal: the address with the common domain nearest its own in place of it, over the domains the page's markup
// hands the script, none where its domain is on that list or the list of real providers never corrected, or farther
// than a few edits from every domain on the first.

// How many edits a typed domain may be from a common one before it is taken as a typo of it: one in a domain of fewer
// letters than the short length, where two edits reach another real domain, and two in a longer one
const SHORT_DOMAIN_LENGTH = 10;
const EDITS_IN_SHORT_DOMAIN = 1;
const EDITS_IN_LONG_DOMAIN = 2;
// The sign between a mailbox and its domain
const MAIL_SIGN = "@";
// What one edit costs, and how many letters two side by side are
const ONE_EDIT = 1;
const SWAP_WIDTH = 2;

/** The address with the nearest of the common domains in place of its own, none where there is none to offer. */
export function suggestionOf(
  address: string,
  common: readonly string[],
  neverCorrected: readonly string[],
): string | undefined {
  const trimmed = address.trim();
  const signAt = trimmed.indexOf(MAIL_SIGN);
  if (signAt < 0) {
    return undefined;
  }
  const domain = trimmed.slice(signAt + MAIL_SIGN.length).toLowerCase();
  if (common.includes(domain) || neverCorrected.includes(domain)) {
    return undefined;
  }
  const letters = Array.from(domain);
  const most = letters.length < SHORT_DOMAIN_LENGTH ? EDITS_IN_SHORT_DOMAIN : EDITS_IN_LONG_DOMAIN;
  let nearest: string | undefined;
  let nearestEdits = most + ONE_EDIT;
  for (const candidate of common) {
    const edits = editsBetween(letters, Array.from(candidate));
    if (edits < nearestEdits) {
      nearest = candidate;
      nearestEdits = edits;
    }
  }
  return nearest === undefined ? undefined : trimmed.slice(0, signAt) + MAIL_SIGN + nearest;
}

/** The number of edits that turn one text into another, a letter dropped, added or changed, or two letters side by side
 * swapped, counted as one each: the optimal string alignment distance, Damerau-Levenshtein's. */
function editsBetween(source: readonly string[], target: readonly string[]): number {
  // each cell holds the edits from the first letters of the source to the first letters of the target
  const table = Array.from({ length: source.length + 1 }, (_row, sourceLetters) =>
    Array.from({ length: target.length + 1 }, (_cell, targetLetters) => (sourceLetters === 0 ? targetLetters : 0)),
  );
  for (let row = 1; row <= source.length; row += 1) {
    const tableRow = table[row];
    if (tableRow === undefined) {
      continue;
    }
    tableRow[0] = row;
    for (let column = 1; column <= target.length; column += 1) {
      const dropped = cellOf(table, row - 1, column) + ONE_EDIT;
      const added = cellOf(table, row, column - 1) + ONE_EDIT;
      const changed = cellOf(table, row - 1, column - 1) + (source[row - 1] === target[column - 1] ? 0 : ONE_EDIT);
      const swapped = isSwapped(source, target, row, column)
        ? cellOf(table, row - SWAP_WIDTH, column - SWAP_WIDTH) + ONE_EDIT
        : Infinity;
      tableRow[column] = Math.min(dropped, added, changed, swapped);
    }
  }
  return cellOf(table, source.length, target.length);
}

/** Whether the letters before a place in two texts are the same two in the other order. */
function isSwapped(source: readonly string[], target: readonly string[], row: number, column: number): boolean {
  return (
    row >= SWAP_WIDTH &&
    column >= SWAP_WIDTH &&
    source[row - 1] === target[column - SWAP_WIDTH] &&
    source[row - SWAP_WIDTH] === target[column - 1]
  );
}

/** The edits a cell of the table holds, none where the cell is outside it, which no step of the walk reaches. */
function cellOf(table: readonly (readonly number[])[], row: number, column: number): number {
  return table[row]?.[column] ?? 0;
}
