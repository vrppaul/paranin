// The vim keys' search, run over the page the server draws (./linepage.ts), laid out and marked by the tests' own
// layout and marks.
import { afterEach, beforeEach, expect, test } from "vitest";
import { closeLine, found, input, press, started, type } from "./linepage";

// The parts as the server draws them: the line, its field, the colon's mark and the slash's, what the line says, the
// keys it names for a place and for a search, and the count of a search's matches
const LINE = '[data-part="command-line"]';
const FIELD = '[data-part="command-field"]';
const COLON_MARK = '[data-part="command-mark"]';
const SLASH_MARK = '[data-part="search-mark"]';
const SAID = '[data-part="command-said"]';
// the names the field is labelled by in each mode
const FIELD_NAMES = '[data-part="command-name"], [data-part="search-name"]';
const COMMAND_KEYS = '[data-part="command-keys"]';
const SEARCH_KEYS = '[data-part="search-keys"]';

// The switch that turns the vim keys on, and its box
const SWITCH = '[data-part="vim-keys"]';
const BOX = `${SWITCH} input`;

// The theme button's part, which the server draws hidden until the site's script shows it, the button, and its name,
// its tooltip
const THEME = '[data-part="theme"]';
const THEME_BUTTON = `${THEME} button`;
const THEME_NAME = `${THEME} [data-part="tooltip"]`;

// The attribute that marks what the line says of a match shown, which is no refusal
const STATE = "data-state";

// A search the fixture's experience matches twice, "Kept the queue moving" and "Kept the build green", one it
// matches twice in the roles' names, and one it never matches
const KEPT = "kept";
const WIND = "wind";
const NOWHERE = "zebra";

// A phrase the fixture's first point parts with a mark, "Kept the <mark>queue</mark> moving"; and the end of the
// first role's title run on into its description, "Senior Engineer" and "Joined a team of four…", two blocks a test
// sets with nothing between them, the description moved into the title, as the page, set out a tag a line,
// never sets two
const PARTED = "the queue";
const ACROSS_BLOCKS = "engineerjoined";
const ROLE_TITLE = "main .position-title";
// The fixture's first point, "Kept the queue moving", which a test hides
const FIRST_POINT = "main .points li";
const ROLE_DESCRIPTION = "main .fold-body > p";

// Each test opens its first page in a session of its own, which the pages it opens after share
beforeEach(() => sessionStorage.clear());
afterEach(closeLine);

// Where the session keeps the search for the pages after, as a page opened since would leave it
const SESSION_SEARCH = "search";

/** The browser shows the page again from its cache, after a page opened since. */
function shownAgain(): void {
  window.dispatchEvent(new PageTransitionEvent("pageshow", { persisted: true }));
}

/** A search typed after a slash and kept with Enter. */
function searched(query: string): void {
  press("/");
  type(query);
  press("Enter");
}

/** What the line says, where it says something. */
function said(): string | null {
  return found(LINE).hidden || found(SAID).hidden ? null : found(SAID).textContent;
}

/** Whether the line says something. */
function says(): boolean {
  return said() !== null;
}

/** The marks a search sets on the page: where the current match stands, and the others. */
interface SearchMarks {
  readonly current: number | undefined;
  readonly others: readonly number[];
}

/** Which match is the current one of how many, read off the marks; none where no match is current. */
function matchOf(marks: SearchMarks): { which: number; of: number } | null {
  const { current } = marks;
  if (current === undefined) {
    return null;
  }
  return { which: 1 + marks.others.filter((other) => other < current).length, of: 1 + marks.others.length };
}

/** The name a screen reader gives a field: the words of the element that labels it, among the field's names. */
function nameOf(field: HTMLElement): string | null | undefined {
  const label = field.getAttribute("aria-labelledby");
  return [...document.querySelectorAll(FIELD_NAMES)].find((name) => name.id === label)?.textContent;
}

test("the slash opens the line for a search: its mark and its keys, the field named for it and holding the keys", () => {
  started();
  // a place chosen on the colon's menu first, which the search's field must not go on naming
  press(":");
  press("Tab");
  const colonName = nameOf(found(FIELD));
  press("Escape");
  press("/");
  const field = found(FIELD);
  expect({
    open: !found(LINE).hidden,
    slash: !found(SLASH_MARK).hidden,
    colon: !found(COLON_MARK).hidden,
    searchKeys: !found(SEARCH_KEYS).hidden,
    commandKeys: !found(COMMAND_KEYS).hidden,
    role: field.getAttribute("role"),
    renamed: nameOf(field) !== colonName,
    describedBy: field.getAttribute("aria-describedby"),
    menu: [
      field.getAttribute("aria-activedescendant"),
      field.getAttribute("aria-autocomplete"),
      field.getAttribute("aria-controls"),
    ],
    focused: document.activeElement === field,
  }).toEqual({
    open: true,
    slash: true,
    colon: false,
    searchKeys: true,
    commandKeys: false,
    role: "searchbox",
    renamed: true,
    describedBy: found(SEARCH_KEYS).id,
    menu: [null, null, null],
    focused: true,
  });
});

test.each([
  { name: "with the vim keys off", ticked: false, held: {} },
  { name: "with a modifier held", ticked: true, held: { ctrlKey: true } },
])("the slash opens nothing $name", ({ ticked, held }) => {
  started(ticked);
  press("/", held);
  expect(found(LINE).hidden).toBe(true);
});

test("each letter typed marks the page's matches, the first named by the count and brought into sight", () => {
  const { marks, layout } = started();
  press("/");
  type(KEPT);
  const [other] = marks.others;
  expect({
    others: marks.others.length,
    match: matchOf(marks),
    firstNamed: (marks.current ?? Infinity) < (other ?? 0),
    inSight: layout.standsAt === marks.current,
  }).toEqual({ others: 1, match: { which: 1, of: 2 }, firstNamed: true, inSight: true });
});

test("a search starts where the page stands: the first match at or after it, which Enter keeps", () => {
  const { marks, layout } = started();
  press("/");
  type(KEPT);
  const [second] = marks.others;
  press("Escape");
  layout.standsAt = second ?? 0;
  press("/");
  type(KEPT);
  const typing = { current: marks.current, match: matchOf(marks) };
  press("Enter");
  expect({ typing, kept: matchOf(marks) }).toEqual({
    typing: { current: second, match: { which: 2, of: 2 } },
    kept: { which: 2, of: 2 },
  });
});

test("a search never matches what the page does not show", () => {
  const { marks } = started(true, (page) => found(FIRST_POINT, page).setAttribute("hidden", ""));
  searched(KEPT);
  expect(matchOf(marks)).toEqual({ which: 1, of: 1 });
});

test("a search finds a phrase a mark parts, and marks it whole", () => {
  const { marks } = started();
  searched(PARTED);
  expect({ match: matchOf(marks), marked: marks.currentWords }).toEqual({ match: { which: 1, of: 1 }, marked: PARTED });
});

test("a search never joins the words of two blocks, however close the markup sets them", () => {
  const { marks } = started(true, (page) => found(ROLE_TITLE, page).append(found(ROLE_DESCRIPTION, page)));
  searched(ACROSS_BLOCKS);
  expect({ current: marks.current, others: marks.others.length }).toEqual({ current: undefined, others: 0 });
});

test("Enter keeps the search, the line saying which match the page shows until the next key, the marks staying", () => {
  const { marks } = started();
  searched(KEPT);
  const kept = { says: says(), match: matchOf(marks), keys: !found(SEARCH_KEYS).hidden };
  press("j");
  expect({ kept, saysAfter: says(), marked: marks.current !== undefined }).toEqual({
    kept: { says: true, match: { which: 1, of: 2 }, keys: false },
    saysAfter: false,
    marked: true,
  });
});

test("Enter on an empty search leaves the line, saying nothing", () => {
  started();
  press("/");
  press("Enter");
  expect({ open: !found(LINE).hidden, said: said() }).toEqual({ open: false, said: null });
});

test("n goes on to the next match and round from the last to the first, N back", () => {
  const { marks } = started();
  searched(KEPT);
  press("n");
  const second = matchOf(marks);
  press("n");
  const roundAgain = matchOf(marks);
  press("N");
  expect({ second, roundAgain, back: matchOf(marks) }).toEqual({
    second: { which: 2, of: 2 },
    roundAgain: { which: 1, of: 2 },
    back: { which: 2, of: 2 },
  });
});

test("n goes from where the page stands once the reader scrolls it away: past the last match, round to the first", () => {
  const { marks, layout } = started();
  searched(KEPT);
  const first = marks.current;
  const [second] = marks.others;
  layout.standsAt = (second ?? 0) + 1;
  press("n");
  expect({ match: matchOf(marks), current: marks.current }).toEqual({ match: { which: 1, of: 2 }, current: first });
});

test("N goes from where the page stands once the reader scrolls it away: the last match before it", () => {
  const { marks, layout } = started();
  searched(KEPT);
  press("n");
  const second = marks.current;
  const [first] = marks.others;
  layout.standsAt = (second ?? 0) - 1;
  press("N");
  expect({ match: matchOf(marks), current: marks.current }).toEqual({ match: { which: 1, of: 2 }, current: first });
});

test("Tab while a search is typed keeps the focus and writes no place on the line", () => {
  started();
  press("/");
  type(KEPT);
  const tab = press("Tab");
  expect({ kept: tab.defaultPrevented, line: input(FIELD).value }).toEqual({ kept: true, line: KEPT });
});

test("a search that matches nothing marks nothing, counts nothing, and Enter says it failed", () => {
  const { marks } = started();
  press("/");
  type(NOWHERE);
  const typing = { marked: marks.current, match: matchOf(marks) };
  press("Enter");
  expect({ typing, failed: says() && !found(SAID).hasAttribute(STATE) }).toEqual({
    typing: { marked: undefined, match: null },
    failed: true,
  });
});

test("the page goes back where it stood once what is typed matches nothing", () => {
  const { layout } = started();
  const stood = layout.standsAt;
  press("/");
  type(KEPT);
  const brought = layout.standsAt;
  type(NOWHERE);
  expect({ moved: brought !== stood, back: layout.standsAt }).toEqual({ moved: true, back: stood });
});

test("Esc while a search is typed puts back the search kept before and the page where it stood", () => {
  const { marks, layout } = started();
  searched(KEPT);
  const kept = { current: marks.current, standsAt: layout.standsAt };
  press("/");
  type(WIND);
  press("Escape");
  expect({ current: marks.current, standsAt: layout.standsAt, open: !found(LINE).hidden }).toEqual({
    ...kept,
    open: false,
  });
});

test("Esc on the colon's line leaves the page where it stands, a search kept before or not", () => {
  const { layout } = started();
  searched(KEPT);
  const stands = layout.standsAt + 1;
  layout.standsAt = stands;
  press(":");
  press("Escape");
  expect(layout.standsAt).toBe(stands);
});

test("Esc on the page puts the search away, its marks with it, and n then finds nothing to go to", () => {
  const { marks } = started();
  searched(KEPT);
  press("Escape");
  press("n");
  expect({ marked: marks.current, said: said() }).toEqual({ marked: undefined, said: null });
});

test("Esc on the page puts away one thing a press: a tooltip shown, then a window open, then the search", () => {
  const { marks, windows } = started();
  searched(KEPT);
  found(THEME).hidden = false;
  found(THEME_BUTTON).focus();
  press("Escape");
  const afterFirstEsc = { tooltipHidden: found(THEME_NAME).hidden, marks: marks.others.length };
  windows.open = true;
  press("Escape");
  const marksAfterSecondEsc = marks.others.length;
  // the browser closed the window on the second Esc
  windows.open = false;
  press("Escape");
  expect({ afterFirstEsc, marksAfterSecondEsc, marksAfterThirdEsc: marks.others.length }).toEqual({
    afterFirstEsc: { tooltipHidden: true, marks: 1 },
    marksAfterSecondEsc: 1,
    marksAfterThirdEsc: 0,
  });
});

test("a search kept marks the page opened next, none of its matches named until n goes to the first", () => {
  started();
  searched(KEPT);
  const { marks } = started();
  const opened = { named: marks.current, others: marks.others.length, says: says() };
  press("n");
  expect({ opened, after: matchOf(marks) }).toEqual({
    opened: { named: undefined, others: 2, says: false },
    after: { which: 1, of: 2 },
  });
});

test("Esc on the page puts the search away on the pages opened after it too", () => {
  started();
  searched(KEPT);
  press("Escape");
  const { marks } = started();
  press("n");
  expect({ others: marks.others, said: said() }).toEqual({ others: [], said: null });
});

test("Esc while a search is typed on a page a kept search marks puts its marks back, none named", () => {
  started();
  searched(KEPT);
  const { marks } = started();
  press("/");
  type(WIND);
  press("Escape");
  expect({ named: marks.current, others: marks.others.length }).toEqual({ named: undefined, others: 2 });
});

test("unticking the vim keys takes a kept search's marks away, and ticking them again marks it, none named", () => {
  const { marks } = started();
  searched(KEPT);
  input(BOX).click();
  const unticked = { named: marks.current, others: marks.others.length };
  input(BOX).click();
  expect({ unticked, ticked: { named: marks.current, others: marks.others.length } }).toEqual({
    unticked: { named: undefined, others: 0 },
    ticked: { named: undefined, others: 2 },
  });
});

test("a switch that stops being drawn takes a kept search's marks away, and drawn again marks it, none named", () => {
  const { marks, switchResized } = started();
  searched(KEPT);
  found(SWITCH).hidden = true;
  switchResized();
  const hidden = { named: marks.current, others: marks.others.length };
  found(SWITCH).hidden = false;
  switchResized();
  expect({ hidden, drawn: { named: marks.current, others: marks.others.length } }).toEqual({
    hidden: { named: undefined, others: 0 },
    drawn: { named: undefined, others: 2 },
  });
});

test("a page the browser shows again from its cache marks none once a page opened since put the search away", () => {
  const { marks } = started();
  searched(KEPT);
  sessionStorage.removeItem(SESSION_SEARCH);
  shownAgain();
  press("n");
  expect({ others: marks.others, said: said() }).toEqual({ others: [], said: null });
});

test("a page the browser shows again from its cache says nothing on its line of the match it named before", () => {
  started();
  searched(KEPT);
  shownAgain();
  expect(said()).toBe(null);
});

test("a page the browser shows again from its cache marks the search a page opened since kept, none named", () => {
  const { marks } = started();
  sessionStorage.setItem(SESSION_SEARCH, KEPT);
  shownAgain();
  expect({ named: marks.current, others: marks.others.length }).toEqual({ named: undefined, others: 2 });
});

test("a page opened with the vim keys off marks no search kept before", () => {
  started();
  searched(KEPT);
  const { marks } = started(false);
  expect(marks.others).toEqual([]);
});

test("the colon after a search opens the line for a place, its own mark, keys and field back", () => {
  started();
  searched(KEPT);
  press(":");
  const field = found(FIELD);
  expect({
    colon: !found(COLON_MARK).hidden,
    slash: !found(SLASH_MARK).hidden,
    commandKeys: !found(COMMAND_KEYS).hidden,
    searchKeys: !found(SEARCH_KEYS).hidden,
    role: field.getAttribute("role"),
  }).toEqual({ colon: true, slash: false, commandKeys: true, searchKeys: false, role: "combobox" });
});
