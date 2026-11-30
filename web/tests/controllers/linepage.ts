// The page the command line's tests run it over, with its tooltips, which hear Esc before it: the fixture site's page
// of the résumé's experience tab (tests/drawn.ts), or another page a test names. The addresses the line goes to are
// handed to the test, in place of the browser; and as jsdom lays nothing out, the page's layout and marks are the
// test's own: a match stands as far down as the letters of the page's main part before it. jsdom opens none of the
// windows the overlay asks about, a way's hint or a modal dialog, so whether one stands open is the test's to say.
import { vi } from "vitest";
import { startCommandLine } from "../../src/controllers/commandline";
import { Overlay } from "../../src/controllers/overlay";
import { hideOnEsc, startTooltips } from "../../src/controllers/tooltip";
import type { Layout, Marks } from "../../src/controllers/search";
import { closeWindows, openedWindow } from "../browser";
import { drawnPage } from "../drawn";

const experiencePage = drawnPage("/experience");

// The switch that turns the vim keys on, its box, and the line's field
const SWITCH = '[data-part="vim-keys"]';
const BOX = `${SWITCH} input`;
const FIELD = '[data-part="command-field"]';

// Each started line gets a window of its own, which these globals name until the test ends, so no controller started
// through it meets the outer document's classes: the window and its document, and every class and function the
// controllers read an element by (`instanceof`, a tree walk, a computed style)
const PAGE_GLOBALS = [
  "document",
  "Element",
  "HTMLElement",
  "HTMLInputElement",
  "HTMLTextAreaElement",
  "Node",
  "NodeFilter",
  "Text",
] as const;

/** Ends the test's line: its globals are the outer window's again, and its window is closed. Each test file passes it to `afterEach`. */
export function closeLine(): void {
  vi.unstubAllGlobals();
  closeWindows();
}

/** Makes the page's window and the classes the controllers read the globals of the test. */
function stubGlobalsOf(pageWindow: Window & typeof globalThis): void {
  vi.stubGlobal("window", pageWindow);
  vi.stubGlobal("getComputedStyle", (element: Element) => pageWindow.getComputedStyle(element));
  for (const name of PAGE_GLOBALS) {
    vi.stubGlobal(name, pageWindow[name]);
  }
}

// A part of the page the browser shows nothing of
const HIDDEN = "[hidden]";

/** The page as the line lays it out: the words outside a hidden part shown, where each match and the page stand. */
class FakeLayout implements Layout {
  standsAt = 0;

  constructor(private readonly main: HTMLElement) {}

  shows(text: Node): boolean {
    return !text.parentElement?.closest(HIDDEN);
  }

  topOf(match: Range): number {
    const before = this.main.ownerDocument.createRange();
    before.setStart(this.main, 0);
    before.setEnd(match.startContainer, match.startOffset);
    return before.toString().length;
  }

  bringIntoSight(match: Range): void {
    this.standsAt = this.topOf(match);
  }

  scrolled(): number {
    return this.standsAt;
  }

  scrollTo(point: number): void {
    this.standsAt = point;
  }
}

/** The page's marks as a reader sees them: where the match the count names stands and its words, and the others. */
class FakeMarks implements Marks {
  current: number | undefined = undefined;
  currentWords = "";
  others: number[] = [];

  constructor(private readonly layout: FakeLayout) {}

  mark(current: Range | undefined, others: readonly Range[]): void {
    this.current = current === undefined ? undefined : this.layout.topOf(current);
    this.currentWords = current?.toString() ?? "";
    this.others = others.map((match) => this.layout.topOf(match));
  }

  clear(): void {
    this.current = undefined;
    this.currentWords = "";
    this.others = [];
  }
}

/** Whether a window stands open over the page, and whether it is modal, as the test says. */
interface Windows {
  open: boolean;
  modal: boolean;
}

/** The line run over the page: the addresses it went to, the page's layout and marks, and its windows. */
export interface StartedLine {
  went: string[];
  layout: FakeLayout;
  marks: FakeMarks;
  windows: Windows;
  /** The switch changed size, as the browser tells of one drawn or no longer drawn. */
  switchResized: () => void;
}

/** The size watch the line is handed: it keeps what the line asks to hear, which a test calls as the browser would. */
class FakeSizeWatch {
  private readonly heard: (() => void)[] = [];

  watch(_target: Element, callback: () => void): void {
    this.heard.push(callback);
  }

  resized(): void {
    for (const callback of this.heard) {
      callback();
    }
  }
}

/** The element a selector finds in the document, or in a page a test changes, which the page draws. */
export function found(selector: string, page: ParentNode = document): HTMLElement {
  const element = page.querySelector<HTMLElement>(selector);
  if (element === null) {
    throw new Error(`the page has no ${selector}`);
  }
  return element;
}

/** An input of the page a selector finds: the switch's box or the line's field. */
export function input(selector: string): HTMLInputElement {
  const element = document.querySelector<HTMLInputElement>(selector);
  if (element === null) {
    throw new Error(`the page has no ${selector}`);
  }
  return element;
}

/**
 * A page, the experience tab's unless a test names another, with its command line run, the vim keys ticked or
 * not, once a change of the test's is made to it.
 */
export function started(
  ticked = true,
  changed: (page: Document) => void = () => undefined,
  drawn: string = experiencePage,
): StartedLine {
  const pageWindow = openedWindow(drawn);
  changed(pageWindow.document);
  stubGlobalsOf(pageWindow);
  // the switch's own script shows it on the page, ticked or not, before the line starts
  found(SWITCH).hidden = false;
  input(BOX).checked = ticked;
  const went: string[] = [];
  const layout = new FakeLayout(found("main"));
  const marks = new FakeMarks(layout);
  const windows: Windows = { open: false, modal: false };
  const sizeWatch = new FakeSizeWatch();
  const overlay = new Overlay(
    startTooltips(document),
    () => windows.open,
    () => windows.modal,
  );
  hideOnEsc(document, overlay);
  startCommandLine(
    document,
    (address) => went.push(address),
    marks,
    layout,
    () => sessionStorage,
    overlay,
    (target, callback) => sizeWatch.watch(target, callback),
  );
  return { went, layout, marks, windows, switchResized: () => sizeWatch.resized() };
}

/** A key pressed where the focus is, or on the page where nothing holds it; the event, for what became of it. */
export function press(key: string, held: KeyboardEventInit = {}): KeyboardEvent {
  const target = document.activeElement ?? document.body;
  const event = new KeyboardEvent("keydown", { key, bubbles: true, cancelable: true, ...held });
  target.dispatchEvent(event);
  return event;
}

/** Letters typed on the line, after what is there. */
export function type(letters: string): void {
  const field = input(FIELD);
  field.value += letters;
  field.dispatchEvent(new Event("input", { bubbles: true }));
}
