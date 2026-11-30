// The switch that turns the vim keys on, run over the pages the server draws: the fixture site's pages
// (tests/drawn.ts).
import { afterEach, beforeEach, expect, test } from "vitest";
import type { ChoiceStore } from "../../src/controllers/choice";
import { startVimSwitch } from "../../src/controllers/vimswitch";
import { closeWindows, openedWindow } from "../browser";
import { drawnPage } from "../drawn";

const resumePage = drawnPage("/");

// The switch as the server draws it: the label, hidden until the script shows it, and its box
const SWITCH = '[data-part="vim-keys"]';
const BOX = `${SWITCH} input`;

/** A browser that keeps nothing: its storage refuses to be reached, as it does where a reader blocks it. */
function refusedStorage(): ChoiceStore {
  throw new DOMException("storage is blocked", "SecurityError");
}

/** A page as a browser parses what the server sent, its switch run over a storage. */
function started(storage: () => ChoiceStore): Document {
  const page = new DOMParser().parseFromString(resumePage, "text/html");
  startVimSwitch(page, storage);
  return page;
}

/** What a reader sees of the switch: whether it shows, and whether it is ticked. */
function seen(page: Document): { shown: boolean; ticked: boolean } {
  const label = page.querySelector<HTMLElement>(SWITCH);
  const box = page.querySelector<HTMLInputElement>(BOX);
  if (label === null || box === null) {
    throw new Error("the page has no switch");
  }
  return { shown: !label.hidden, ticked: box.checked };
}

/** Ticks or unticks the switch, as a reader's press does. */
function press(page: Document): void {
  page.querySelector<HTMLInputElement>(BOX)?.click();
}

beforeEach(() => localStorage.clear());
afterEach(closeWindows);

// What a browser keeps once the reader ticked the switch, and the key it keeps it under
const TICK_KEY = "vim-keys";
const TICK = "on";

/** The browser shows a window's page again from its cache, or, with persisted false, opens it as new. */
function shownAgain(page: Window, persisted: boolean): void {
  page.dispatchEvent(new PageTransitionEvent("pageshow", { persisted }));
}

test("a page the browser shows again from its cache keeps the tick it has where storage cannot be read", () => {
  const pageWindow = openedWindow(resumePage);
  startVimSwitch(pageWindow.document, refusedStorage);
  pageWindow.document.querySelector<HTMLInputElement>(BOX)?.click();
  shownAgain(pageWindow, true);
  expect(seen(pageWindow.document).ticked).toBe(true);
});

test("a page the browser shows again from its cache takes the tick a page opened since left or took back", () => {
  const pageWindow = openedWindow(resumePage);
  startVimSwitch(pageWindow.document, () => localStorage);
  localStorage.setItem(TICK_KEY, TICK);
  shownAgain(pageWindow, false);
  const notShownAgain = seen(pageWindow.document).ticked;
  shownAgain(pageWindow, true);
  const ticked = seen(pageWindow.document).ticked;
  localStorage.removeItem(TICK_KEY);
  shownAgain(pageWindow, true);
  expect({ notShownAgain, ticked, taken: seen(pageWindow.document).ticked }).toEqual({
    notShownAgain: false,
    ticked: true,
    taken: false,
  });
});

test("the switch shows unticked until a reader ticks it", () => {
  expect(seen(started(() => localStorage))).toEqual({ shown: true, ticked: false });
});

test("a tick holds on every next page, and so does taking it back", () => {
  press(started(() => localStorage));
  const ticked = seen(started(() => localStorage));
  press(started(() => localStorage));
  expect({ ticked, after: seen(started(() => localStorage)) }).toEqual({
    ticked: { shown: true, ticked: true },
    after: { shown: true, ticked: false },
  });
});

test("a browser that keeps nothing still ticks the switch, for the page alone", () => {
  const page = started(refusedStorage);
  press(page);
  expect(seen(page)).toEqual({ shown: true, ticked: true });
});
