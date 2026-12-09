// A post's pictures (DESIGN.md, Article), over the markup internal/face/html draws: a press on a picture opens its
// window over the page, which the window's own form closes and Esc closes, both the browser's own. The picture's
// button and its window stand in one figure.

import { PICTURE_OPEN } from "./picturemarkup";

// The window a picture opens, and the figure that holds it with its button
const PICTURE_VIEW = '[data-part="picture-view"]';
const FIGURE = "figure";

/** Lets each picture of the page open in its window over the page. */
export function startPictures(page: Document): void {
  for (const button of page.querySelectorAll(PICTURE_OPEN)) {
    const view = button.closest(FIGURE)?.querySelector<HTMLDialogElement>(PICTURE_VIEW);
    button.addEventListener("click", () => view?.showModal());
  }
}
