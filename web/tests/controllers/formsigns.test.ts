// The contact page's form, run over the page the server draws (tests/drawn.ts), says how its letter was written as the
// browser posts it: how long its page has been open, and whether it came back filled.
import { expect, test } from "vitest";
import { startFormSigns } from "../../src/controllers/formsigns";
import { FormOpenName, FormRestoredName, FormRestoredSaid } from "../../src/domain/letter";
import { drawnPage } from "../drawn";

const contactPage = drawnPage("/contact");

// The contact page's form, and its message, as the server draws and names them
const FORM = '[data-part="write-form"]';
const MESSAGE = "message";

// How long a test's page has been open, as performance.now says it, and as the field says it, in whole milliseconds
const PAGE_OPEN = 7342.6;
const SAID_OPEN = "7343";

// What a reader wrote in the message, and what a field says of a form that did not come back filled
const WRITTEN = "Hello";
const NOT_RESTORED = "";

/** The form of a page, which the page draws. */
function formOf(page: Document): HTMLFormElement {
  const form = page.querySelector<HTMLFormElement>(FORM);
  if (form === null) {
    throw new Error(`the page has no ${FORM}`);
  }
  return form;
}

/** The message's field of a form, which the form draws. */
function messageOf(form: HTMLFormElement): HTMLTextAreaElement {
  const message = form.querySelector<HTMLTextAreaElement>(`[name="${MESSAGE}"]`);
  if (message === null) {
    throw new Error(`the form has no ${MESSAGE}`);
  }
  return message;
}

/** The contact page's form, its message holding a text as the page loads, as a reload restores it, its signs started
 * by the test's clock. */
function startedWith(restoredMessage: string): HTMLFormElement {
  const page = new DOMParser().parseFromString(contactPage, "text/html");
  const form = formOf(page);
  messageOf(form).value = restoredMessage;
  startFormSigns(page, () => PAGE_OPEN);
  return form;
}

test("the contact page's form, posted, says how long its page has been open", () => {
  const form = startedWith("");
  form.dispatchEvent(new Event("submit", { cancelable: true }));
  expect(new FormData(form).get(FormOpenName)).toBe(SAID_OPEN);
});

test.each([
  { name: "a form come back filled says so", restoredMessage: WRITTEN, typed: "", want: FormRestoredSaid },
  { name: "a form filled on the page's load says nothing", restoredMessage: "", typed: WRITTEN, want: NOT_RESTORED },
])("$name as it goes", ({ restoredMessage, typed, want }) => {
  const form = startedWith(restoredMessage);
  const message = messageOf(form);
  message.value += typed;
  message.dispatchEvent(new Event("input", { bubbles: true }));
  form.dispatchEvent(new Event("submit", { cancelable: true }));
  expect(new FormData(form).get(FormRestoredName)).toBe(want);
});
