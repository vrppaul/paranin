// A post's pictures (DESIGN.md, Article), over the markup internal/face/html draws: a picture is a link to its file,
// which opens the file where this script does not run; here a plain press, by pointer or key, opens its window over
// the page instead, which the window's own form closes and Esc closes, both the browser's own. A press that asks for
// the link itself, with a modifier key held, keeps it. The window is the link's next sibling.

import { PICTURE_OPEN } from "./picturemarkup";

/** Whether a press asks for the link itself: to open its file in another tab or window, or to save it. */
function asksForLink(press: MouseEvent): boolean {
  return press.ctrlKey || press.metaKey || press.shiftKey || press.altKey;
}

/** Opens a picture's window on a press on its link, and keeps the browser from following the link, unless it is asked for. */
function openUnlessLinkAsked(press: Event, view: HTMLDialogElement): void {
  if (!asksForLink(press as MouseEvent)) {
    press.preventDefault();
    view.showModal();
  }
}

/** Lets each picture of the page open in its window over the page. */
export function startPictures(page: Document): void {
  for (const link of page.querySelectorAll(PICTURE_OPEN)) {
    const view = link.nextElementSibling as HTMLDialogElement;
    link.addEventListener("click", (press) => openUnlessLinkAsked(press, view));
  }
}
