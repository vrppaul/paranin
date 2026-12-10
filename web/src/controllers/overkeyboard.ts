// On a phone the form's Dialog is a sheet at the screen's foot (DESIGN.md, Dialog), and the keyboard covers that foot:
// iOS Safari shrinks only the visual viewport for it, never the layout viewport the sheet is laid out in, so the sheet
// stays under the keyboard. While the Dialog is open, and until it has slid shut, this hands its stylesheet the part
// of the layout viewport the screen shows, which the sheet stands in, and scrolls the field being typed in back into
// sight as the sheet shrinks; shut, the Dialog holds neither and nothing listens. A browser that takes the page's
// interactive-widget=resizes-content shrinks the layout viewport too, so the screen shows all of it and the sheet
// stands where it would without this.

import { WRITE_DIALOG } from "./writedialog";

/** The custom property the phone's sheet stands by (ui/dialog-phone.css): how far down the layout viewport the part
 * the screen shows starts. */
export const VISIBLE_TOP = "--visible-top";
/** The custom property the phone's sheet stands by: how tall the part the screen shows is. */
export const VISIBLE_HEIGHT = "--visible-height";
/** The attribute a dialog carries while open, however it opened: by a button's command, by showModal or as drawn. */
export const OPEN_ATTRIBUTE = "open";
/** What the visual viewport says as it changes size, as a keyboard rises or falls. */
export const VIEWPORT_RESIZED = "resize";
/** What the visual viewport says as it moves over the layout viewport, as the reader pans. */
export const VIEWPORT_SCROLLED = "scroll";

// The unit the visual viewport measures in
const PIXELS = "px";
// The field being typed in is scrolled the least that brings it into sight inside the sheet's body
const INTO_SIGHT: ScrollIntoViewOptions = { block: "nearest" };

/** The part of the layout viewport the screen shows, as the browser's visual viewport tells it, in CSS pixels. */
export interface VisibleViewport extends EventTarget {
  readonly offsetTop: number;
  readonly height: number;
}

/** Keeps the page's Dialog, while it is open, in the part of the screen a phone's keyboard leaves; a browser with no
 * visual viewport leaves it where its stylesheet stands it. */
export function keepDialogOverKeyboard(page: Document, viewport: VisibleViewport | null): void {
  const dialog = page.querySelector<HTMLElement>(WRITE_DIALOG);
  if (dialog === null || viewport === null) {
    return;
  }
  const follower = new VisibleViewportFollower(dialog, viewport);
  // heard opening by its attribute: a dialog fires its toggle event in Safari only from 26 (MDN's compatibility data)
  new MutationObserver(() => follower.follow()).observe(dialog, { attributeFilter: [OPEN_ATTRIBUTE] });
  follower.follow();
}

/** Follows the visual viewport into the Dialog's custom properties from its opening until it has slid shut. */
class VisibleViewportFollower {
  readonly #dialog: HTMLElement;
  readonly #viewport: VisibleViewport;
  // How many times the Dialog has opened or closed, so a stop waiting on a slide shut that a reopening cut short, or
  // that a later closing outlasts, knows it is stale
  #turns = 0;

  constructor(dialog: HTMLElement, viewport: VisibleViewport) {
    this.#dialog = dialog;
    this.#viewport = viewport;
  }

  /** Starts following as the Dialog opens, and stops once it has closed and its slide shut has ended, at once where
   * it slides not, as with reduced motion; following twice adds no second listener. */
  follow(): void {
    this.#turns += 1;
    if (this.#dialog.hasAttribute(OPEN_ATTRIBUTE)) {
      this.#viewport.addEventListener(VIEWPORT_RESIZED, this);
      this.#viewport.addEventListener(VIEWPORT_SCROLLED, this);
      this.#hand();
    } else {
      const closing = this.#turns;
      const slidesEnded = this.#dialog.getAnimations().map((slide) => slide.finished);
      void Promise.allSettled(slidesEnded).then(() => this.#stopAfter(closing));
    }
  }

  handleEvent(event: Event): void {
    this.#hand();
    if (event.type === VIEWPORT_RESIZED) {
      this.#keepFocusInSight();
    }
  }

  #hand(): void {
    this.#dialog.style.setProperty(VISIBLE_TOP, cssPixels(this.#viewport.offsetTop));
    this.#dialog.style.setProperty(VISIBLE_HEIGHT, cssPixels(this.#viewport.height));
  }

  /** Stops following once a closing has slid shut, unless the Dialog has opened or closed again since. */
  #stopAfter(closing: number): void {
    if (closing !== this.#turns) {
      return;
    }
    this.#viewport.removeEventListener(VIEWPORT_RESIZED, this);
    this.#viewport.removeEventListener(VIEWPORT_SCROLLED, this);
    this.#dialog.style.removeProperty(VISIBLE_TOP);
    this.#dialog.style.removeProperty(VISIBLE_HEIGHT);
  }

  /** Scrolls the field being typed in back into sight once the sheet's body has shrunk under it; a pan moves the
   * whole sheet with the screen, so only a resize can hide it. */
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
