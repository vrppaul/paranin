// On a phone the form's Dialog is a sheet at the screen's foot (DESIGN.md, Dialog), and the keyboard covers that foot:
// iOS Safari shrinks only the visual viewport for it, never the layout viewport the sheet is laid out in, so the sheet
// stays under the keyboard. While the Dialog is open this hands its stylesheet the part of the layout viewport the
// screen shows, which the sheet stands in, and keeps the field typed in in sight as the sheet shrinks; shut, the
// Dialog holds neither and nothing listens. A browser that takes the page's interactive-widget=resizes-content
// shrinks the layout viewport too, so the screen shows all of it and the sheet stands where it would without this.

import { WRITE_DIALOG } from "./writedialog";

// The custom properties the phone's sheet stands by (ui/dialog-phone.css): how far down the layout viewport the part
// the screen shows starts, and how tall that part is
const VISIBLE_TOP = "--visible-top";
const VISIBLE_HEIGHT = "--visible-height";
// The unit the visual viewport measures in
const PIXELS = "px";
// The attribute a dialog carries while open, however it opened: by a button's command, by showModal or as drawn
const OPEN = "open";
// What the visual viewport says as it changes size, as a keyboard rises or falls, and as it moves over the layout
// viewport, as the reader pans
const RESIZED = "resize";
const SCROLLED = "scroll";
// The field typed in is scrolled the least that brings it into sight inside the sheet's body
const INTO_SIGHT: ScrollIntoViewOptions = { block: "nearest" };

/** The part of the layout viewport the screen shows, as the browser's visual viewport tells it, in CSS pixels. */
export interface VisibleViewport extends EventTarget {
  readonly offsetTop: number;
  readonly height: number;
}

/** Hands the page's Dialog, while it is open, the part of the layout viewport the screen shows; a browser with no
 * visual viewport hands it nothing. */
export function startVisibleViewport(page: Document, viewport: VisibleViewport | null): void {
  const dialog = page.querySelector<HTMLElement>(WRITE_DIALOG);
  if (dialog === null || viewport === null) {
    return;
  }
  const follower = new VisibleViewportFollower(dialog, viewport);
  // heard opening by its attribute: a dialog fires its toggle event in Safari only from 26 (MDN's compatibility data)
  new MutationObserver(() => follower.follow()).observe(dialog, { attributeFilter: [OPEN] });
  follower.follow();
}

/** Follows the visual viewport into the Dialog's custom properties from its opening to its closing. */
class VisibleViewportFollower {
  readonly #dialog: HTMLElement;
  readonly #viewport: VisibleViewport;

  constructor(dialog: HTMLElement, viewport: VisibleViewport) {
    this.#dialog = dialog;
    this.#viewport = viewport;
  }

  /** Starts following as the Dialog opens and stops as it closes; following twice adds no second listener. */
  follow(): void {
    if (this.#dialog.hasAttribute(OPEN)) {
      this.#viewport.addEventListener(RESIZED, this);
      this.#viewport.addEventListener(SCROLLED, this);
      this.#hand();
    } else {
      this.#viewport.removeEventListener(RESIZED, this);
      this.#viewport.removeEventListener(SCROLLED, this);
      this.#dialog.style.removeProperty(VISIBLE_TOP);
      this.#dialog.style.removeProperty(VISIBLE_HEIGHT);
    }
  }

  handleEvent(event: Event): void {
    this.#hand();
    if (event.type === RESIZED) {
      this.#keepFocusInSight();
    }
  }

  #hand(): void {
    this.#dialog.style.setProperty(VISIBLE_TOP, cssPixels(this.#viewport.offsetTop));
    this.#dialog.style.setProperty(VISIBLE_HEIGHT, cssPixels(this.#viewport.height));
  }

  /** Scrolls the field typed in back into sight once the sheet's body has shrunk under it; a pan moves the whole
   * sheet with the screen, so only a resize can hide it. */
  #keepFocusInSight(): void {
    const focused = this.#dialog.ownerDocument.activeElement;
    if (focused !== null && this.#dialog.contains(focused)) {
      focused.scrollIntoView(INTO_SIGHT);
    }
  }
}

/** A length the visual viewport measures, as CSS writes it. */
function cssPixels(length: number): string {
  return String(length) + PIXELS;
}
