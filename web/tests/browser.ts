// What a browser shows a page by that jsdom lacks, or that a test turns as a reader would: a question put to the
// reader's system, the part of the page a phone's screen shows, an element's animation, a canvas's pen, and the box an
// element is laid out at.
import { VIEWPORT_RESIZED, VIEWPORT_SCROLLED, type VisibleViewport } from "../src/controllers/overkeyboard";
import type { SystemScheme } from "../src/controllers/theme";

/** A question put to the reader's system, as their dark scheme or their ask for still motion, which a test turns. */
export class FakeSystem extends EventTarget implements SystemScheme {
  matches: boolean;

  constructor(matches: boolean) {
    super();
    this.matches = matches;
  }

  turn(matches: boolean): void {
    this.matches = matches;
    this.dispatchEvent(new Event("change"));
  }
}

/** A part of the layout viewport a screen shows, in CSS pixels. */
export interface ViewportPart {
  offsetTop: number;
  height: number;
}

/** The part of the layout viewport a phone's screen shows, which a test moves and resizes as a keyboard would. */
export class FakeVisualViewport extends EventTarget implements VisibleViewport {
  offsetTop: number;
  height: number;

  constructor(shown: ViewportPart) {
    super();
    this.offsetTop = shown.offsetTop;
    this.height = shown.height;
  }

  /** Shows another part of the layout viewport, as a keyboard rising or the reader panning does, and says so. */
  show(shown: ViewportPart): void {
    this.offsetTop = shown.offsetTop;
    this.height = shown.height;
    this.dispatchEvent(new Event(VIEWPORT_RESIZED));
    this.dispatchEvent(new Event(VIEWPORT_SCROLLED));
  }
}

// The name of the fault an animation's finished promise rejects with once the animation is cancelled
const ABORTED = "AbortError";

/** An animation running on an element, as a transition, which a test ends or cancels as a browser would; jsdom runs
 * no animations. */
export class FakeAnimation {
  readonly finished: Promise<Animation>;
  readonly #settles: PromiseWithResolvers<Animation>;

  constructor() {
    this.#settles = Promise.withResolvers<Animation>();
    this.finished = this.#settles.promise;
  }

  end(): void {
    this.#settles.resolve(this.asAnimation());
  }

  cancel(): void {
    this.#settles.reject(new DOMException("the animation was cancelled", ABORTED));
  }

  /** The animation as an element's getAnimations hands it out. */
  asAnimation(): Animation {
    return this as unknown as Animation;
  }
}

/** A text a pen drew, and the colour it drew it in. */
export interface DrawnText {
  text: string;
  colour: string;
}

/**
 * A canvas's pen that keeps every text drawn with it, in order, and the scale it last drew at; whatever else it is
 * asked to draw, it draws nowhere. jsdom has no canvas to draw on.
 */
export class RecordingPen {
  fillStyle = "";
  scale = 1;
  readonly drawnTexts: DrawnText[] = [];

  setTransform(horizontalScale: number): void {
    this.scale = horizontalScale;
  }

  fillRect(): void {
    // A ground drawn is nothing a test reads
  }

  fillText(text: string): void {
    this.drawnTexts.push({ text, colour: this.fillStyle });
  }

  /** The pen as a canvas hands it out. */
  asContext(): CanvasRenderingContext2D {
    return this as unknown as CanvasRenderingContext2D;
  }
}

// The frame that holds a test's window; jsdom gives each frame a window and a document of its own
const PAGE_FRAME = "iframe";

/** A window of its own, in a frame of the test's document, that holds the page the server drew. */
export function openedWindow(drawn: string): Window & typeof globalThis {
  const frame = document.createElement(PAGE_FRAME);
  document.body.append(frame);
  const pageWindow = frame.contentWindow as (Window & typeof globalThis) | null;
  if (pageWindow === null) {
    throw new Error("jsdom opened no window for the page");
  }
  const parsed = new DOMParser().parseFromString(drawn, "text/html");
  pageWindow.document.documentElement.innerHTML = parsed.documentElement.innerHTML;
  return pageWindow;
}

/** Closes the windows opened for a test, as the test's own document holds them. */
export function closeWindows(): void {
  document.querySelectorAll(PAGE_FRAME).forEach((frame) => frame.remove());
}

/** An element's box, in CSS pixels. */
export interface Box {
  width: number;
  height: number;
}

/** That a test laid an element out, which jsdom lays out none of, at a box of its own. */
class LaidOut extends Event {
  static readonly type = "laid-out";
  readonly box: Box;

  constructor(box: Box) {
    super(LaidOut.type);
    this.box = box;
  }
}

/** Lays an element out at a box, as a browser lays it out: every observer of its size hears it. */
export function layOut(element: Element, box: Box): void {
  element.dispatchEvent(new LaidOut(box));
}

/** An observer of an element's size, which hears it each time a test lays it out, and never before. */
export class LayoutObserver {
  readonly #callback: ResizeObserverCallback;

  constructor(callback: ResizeObserverCallback) {
    this.#callback = callback;
  }

  observe(target: Element): void {
    target.addEventListener(LaidOut.type, this);
  }

  unobserve(target: Element): void {
    target.removeEventListener(LaidOut.type, this);
  }

  handleEvent(laidOut: LaidOut): void {
    const entry = { target: laidOut.target, contentRect: laidOut.box } as unknown as ResizeObserverEntry;
    this.#callback([entry], this as unknown as ResizeObserver);
  }
}
