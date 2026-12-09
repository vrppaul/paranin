// The contact page's form, run over the page the server draws (tests/drawn.ts), says how long its page has been open
// as the browser posts it.
import { expect, test } from "vitest";
import { startFormOpen } from "../../src/controllers/formopen";
import { drawnPage } from "../drawn";

const contactPage = drawnPage("/contact");

// The contact page's form, and the field the host reads how long the form's page was open from, as it names it
const FORM = '[data-part="write-form"]';
const FORM_OPEN_FIELD = "open_ms";

// How long a test's page has been open, as performance.now says it, and as the field says it, in whole milliseconds
const PAGE_OPEN = 7342.6;
const SAID_OPEN = "7343";

/** The form of a page, which the page draws. */
function formOf(page: Document): HTMLFormElement {
  const form = page.querySelector<HTMLFormElement>(FORM);
  if (form === null) {
    throw new Error(`the page has no ${FORM}`);
  }
  return form;
}

test("the contact page's form, posted, says how long its page has been open", () => {
  const page = new DOMParser().parseFromString(contactPage, "text/html");
  startFormOpen(page, () => PAGE_OPEN);
  const form = formOf(page);
  form.dispatchEvent(new Event("submit", { cancelable: true }));
  expect(new FormData(form).get(FORM_OPEN_FIELD)).toBe(SAID_OPEN);
});
