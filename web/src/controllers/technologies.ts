// The technologies the experience names (DESIGN.md, Position), over the markup internal/face/html draws: each a link
// that filters the roles by it, named by its slug. Under the pointer a technology is marked wherever the page names
// it, every link of its slug at once, which the stylesheet draws in the accent; the pointer gone, none is.

// The links as the server draws them, and the mark the stylesheet draws a technology under the pointer by
const TECHNOLOGY = '[data-part="technology"]';
const POINTED = "data-pointed";
// The events the pointer comes onto a link and leaves it by
const POINTER_ON = "mouseenter";
const POINTER_OFF = "mouseleave";

/** Marks every link of a technology while the pointer is on one of them, on a page's experience. */
export function startTechnologies(page: Document): void {
  const links = [...page.querySelectorAll<HTMLElement>(TECHNOLOGY)];
  for (const link of links) {
    link.addEventListener(POINTER_ON, () => markPointed(links, link.dataset["technology"]));
    link.addEventListener(POINTER_OFF, () => markPointed(links, undefined));
  }
}

/** Marks the links of a technology, by its slug, and no other; none where the pointer is on none. */
function markPointed(links: HTMLElement[], technology: string | undefined): void {
  for (const link of links) {
    link.toggleAttribute(POINTED, technology !== undefined && link.dataset["technology"] === technology);
  }
}
