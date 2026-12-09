// How long the page a letter's form stands on has been open, written into the form's hidden field as the letter goes:
// the host judges a letter sent too soon after its visit began a bot's, unless its form says it was open long enough,
// so a person whose tab was restored after a while, and whose page opened a new visit, is believed.

import { WRITE_FORM } from "./writedialog";

/** The hidden field the server draws in each letter's form, which says how long its page has been open. */
const FORM_OPEN = '[data-part="form-open"]';

/** How long the page has been open, in milliseconds, as performance.now says it. */
export type Clock = () => number;

/** Writes into a form's hidden field how long its page has been open, in whole milliseconds. */
export function stampFormOpen(form: HTMLFormElement, clock: Clock): void {
  const field = form.querySelector<HTMLInputElement>(FORM_OPEN);
  if (field !== null) {
    field.value = String(Math.round(clock()));
  }
}

/** Has the contact page's form, which the browser posts as the server draws it, say how long its page has been open as
 * it goes. */
export function startFormOpen(page: Document, clock: Clock): void {
  const form = page.querySelector<HTMLFormElement>(WRITE_FORM);
  form?.addEventListener("submit", () => stampFormOpen(form, clock));
}
