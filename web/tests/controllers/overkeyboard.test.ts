// The form's Dialog over the résumé's first screen the server draws (tests/drawn.ts), on a phone whose keyboard
// shrinks the part of the page its screen shows. jsdom opens no dialog and runs no transition, so a test opens and
// closes the Dialog by its attribute, as a browser does, ends or cancels its slide shut, and moves the part shown as a
// keyboard does.
import { afterEach, expect, test, vi } from "vitest";
import {
  keepDialogOverKeyboard,
  OPEN_ATTRIBUTE,
  VISIBLE_HEIGHT,
  VISIBLE_TOP,
} from "../../src/controllers/overkeyboard";
import { WRITE_DIALOG } from "../../src/controllers/writedialog";
import { FakeAnimation, FakeVisualViewport, type ViewportPart } from "../browser";
import { drawnPage } from "../drawn";

const resumePage = drawnPage("/");

// The mail's field, which the Dialog asks first
const MAIL = '[data-part="write"] [name="mail"]';

// A phone's whole screen, and the part of it a keyboard leaves, panned a little down the layout viewport
const WHOLE_SCREEN: ViewportPart = { offsetTop: 0, height: 844 };
const OVER_KEYBOARD: ViewportPart = { offsetTop: 120, height: 508 };

/** The part of the screen the Dialog was handed, as its custom properties hold it. */
interface Handed {
  top: string;
  height: string;
}

// The part the keyboard leaves as the Dialog is handed it, and nothing handed
const OVER_KEYBOARD_HANDED: Handed = { top: "120px", height: "508px" };
const NOTHING_HANDED: Handed = { top: "", height: "" };

/** The résumé's first screen, its Dialog shut and kept over the keyboard of a screen showing the whole layout
 * viewport; the Dialog runs the animations given as it closes, none where it slides not, as with reduced motion. */
function started(slides: readonly FakeAnimation[]): { dialog: HTMLElement; viewport: FakeVisualViewport } {
  const parsed = new DOMParser().parseFromString(resumePage, "text/html");
  document.documentElement.innerHTML = parsed.documentElement.innerHTML;
  const dialog = found(WRITE_DIALOG);
  dialog.getAnimations = () => slides.map((slide) => slide.asAnimation());
  const viewport = new FakeVisualViewport(WHOLE_SCREEN);
  keepDialogOverKeyboard(document, viewport);
  return { dialog, viewport };
}

/** Opens or closes a dialog as a browser does, and waits for its observers to hear it. */
async function turned(dialog: HTMLElement, open: boolean): Promise<void> {
  dialog.toggleAttribute(OPEN_ATTRIBUTE, open);
  await Promise.resolve();
}

/** Waits for what the page does once an animation has settled. */
async function settled(): Promise<void> {
  await new Promise((resolve) => setTimeout(resolve));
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
  const { dialog, viewport } = started([]);
  await turned(dialog, true);
  viewport.show(OVER_KEYBOARD);
  expect(handed(dialog)).toEqual(OVER_KEYBOARD_HANDED);
});

test("a closing Dialog follows the screen until it has slid shut", async () => {
  const { dialog, viewport } = started([new FakeAnimation()]);
  await turned(dialog, true);
  await turned(dialog, false);
  viewport.show(OVER_KEYBOARD);
  expect(handed(dialog)).toEqual(OVER_KEYBOARD_HANDED);
});

test.each([
  { name: "once it has slid shut", slides: [new FakeAnimation()] },
  { name: "at once with reduced motion, where it slides not", slides: [] },
])("a closed Dialog follows the screen no more $name", async ({ slides }) => {
  const { dialog, viewport } = started(slides);
  await turned(dialog, true);
  await turned(dialog, false);
  slides.forEach((slide) => slide.end());
  await settled();
  viewport.show(OVER_KEYBOARD);
  expect(handed(dialog)).toEqual(NOTHING_HANDED);
});

test("a Dialog opened again as it slides shut keeps following the screen", async () => {
  const slide = new FakeAnimation();
  const { dialog, viewport } = started([slide]);
  await turned(dialog, true);
  await turned(dialog, false);
  await turned(dialog, true);
  slide.cancel();
  await settled();
  viewport.show(OVER_KEYBOARD);
  expect(handed(dialog)).toEqual(OVER_KEYBOARD_HANDED);
});

test("the field being typed in is scrolled into sight as the keyboard shrinks the Dialog", async () => {
  const { dialog, viewport } = started([]);
  await turned(dialog, true);
  const mail = found(MAIL);
  const scrolled = vi.fn();
  mail.scrollIntoView = scrolled;
  mail.focus();
  viewport.show(OVER_KEYBOARD);
  expect(scrolled).toHaveBeenCalled();
});
