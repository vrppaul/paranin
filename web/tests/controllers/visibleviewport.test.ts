// The form's Dialog over the résumé's first screen the server draws (tests/drawn.ts), on a phone whose keyboard
// shrinks the part of the page its screen shows. jsdom opens no dialog, so a test opens and closes it by its attribute,
// as a browser does, and moves the part shown as a keyboard does.
import { afterEach, expect, test, vi } from "vitest";
import { startVisibleViewport } from "../../src/controllers/visibleviewport";
import { WRITE_DIALOG } from "../../src/controllers/writedialog";
import { FakeVisualViewport } from "../browser";
import { drawnPage } from "../drawn";

const resumePage = drawnPage("/");

// The custom properties the phone's sheet stands by: where the part shown starts and how tall it is
const VISIBLE_TOP = "--visible-top";
const VISIBLE_HEIGHT = "--visible-height";
// The attribute a dialog carries while open
const OPEN = "open";
// The mail's field, which the Dialog asks first
const MAIL = '[data-part="write"] [name="mail"]';

/** A part of the layout viewport the screen shows, in CSS pixels. */
interface Shown {
  offsetTop: number;
  height: number;
}

// A phone's whole screen, and the part of it a keyboard leaves, panned a little down the layout viewport
const WHOLE_SCREEN: Shown = { offsetTop: 0, height: 844 };
const OVER_KEYBOARD: Shown = { offsetTop: 120, height: 508 };

/** The part of the screen the Dialog was handed, as its custom properties hold it. */
interface Handed {
  top: string;
  height: string;
}

// The part the keyboard leaves as the Dialog is handed it, and nothing handed
const OVER_KEYBOARD_HANDED: Handed = { top: "120px", height: "508px" };
const NOTHING_HANDED: Handed = { top: "", height: "" };

/** The résumé's first screen, its Dialog shut and followed over a screen showing the whole layout viewport. */
function started(): { dialog: HTMLElement; viewport: FakeVisualViewport } {
  const parsed = new DOMParser().parseFromString(resumePage, "text/html");
  document.documentElement.innerHTML = parsed.documentElement.innerHTML;
  const viewport = new FakeVisualViewport(WHOLE_SCREEN.offsetTop, WHOLE_SCREEN.height);
  startVisibleViewport(document, viewport);
  return { dialog: found(WRITE_DIALOG), viewport };
}

/** Opens or closes a dialog as a browser does, and waits for its observers to hear it. */
async function turned(dialog: HTMLElement, open: boolean): Promise<void> {
  dialog.toggleAttribute(OPEN, open);
  await Promise.resolve();
}

/** The part of the screen the Dialog holds, blank where it holds none. */
function handed(dialog: HTMLElement): Handed {
  return { top: dialog.style.getPropertyValue(VISIBLE_TOP), height: dialog.style.getPropertyValue(VISIBLE_HEIGHT) };
}

/** The element of the page a selector finds, which the page draws. */
function found(selector: string): HTMLElement {
  const element = document.querySelector<HTMLElement>(selector);
  if (element === null) {
    throw new Error(`the page has no ${selector}`);
  }
  return element;
}

afterEach(() => {
  document.documentElement.innerHTML = "";
});

test("an open Dialog is handed the part of the screen the keyboard leaves", async () => {
  const { dialog, viewport } = started();
  await turned(dialog, true);
  viewport.show(OVER_KEYBOARD.offsetTop, OVER_KEYBOARD.height);
  expect(handed(dialog)).toEqual(OVER_KEYBOARD_HANDED);
});

test("a closed Dialog follows the screen no more", async () => {
  const { dialog, viewport } = started();
  await turned(dialog, true);
  await turned(dialog, false);
  viewport.show(OVER_KEYBOARD.offsetTop, OVER_KEYBOARD.height);
  expect(handed(dialog)).toEqual(NOTHING_HANDED);
});

test("the field typed in is scrolled into sight as the keyboard shrinks the Dialog", async () => {
  const { dialog, viewport } = started();
  await turned(dialog, true);
  const mail = found(MAIL);
  const scrolled = vi.fn();
  mail.scrollIntoView = scrolled;
  mail.focus();
  viewport.show(OVER_KEYBOARD.offsetTop, OVER_KEYBOARD.height);
  expect(scrolled).toHaveBeenCalled();
});
