// What a letter's form says of how it was written, in its hidden fields as the letter goes: how long its page has been
// open, and whether it came back filled, its fields holding text before any input on the page's load. The host judges
// a letter sent too soon after its visit began a bot's unless its form says either: a tab restored after a while says
// the first; a reload, which starts the page's time again while the browser restores what was typed, the second.

import { FormRestoredSaid } from "../domain/letter";
import { WRITE_FORM } from "./writedialog";

/** The hidden fields the server draws in each letter's form, and the fields a reader types in, by their parts. */
const FORM_OPEN = '[data-part="form-open"]';
const FORM_RESTORED = '[data-part="form-restored"]';
const TYPED =
  '[data-part="question"] input[type="text"], [data-part="question"] input[type="email"], [data-part="question"] textarea';

/** What a field of a form that did not come back filled says. */
const NOT_RESTORED = "";

/** How long the page has been open, in milliseconds, as performance.now says it. */
export type Clock = () => number;

/** The signs of a form's writing, read as its page loads, before any input: whether it came back filled. */
export class FormSigns {
  private readonly cameBackFilled: boolean;

  constructor(
    private readonly form: HTMLFormElement,
    private readonly clock: Clock,
  ) {
    this.cameBackFilled = [...form.querySelectorAll<HTMLInputElement | HTMLTextAreaElement>(TYPED)].some(
      (field) => field.value !== "",
    );
  }

  /** Writes into the form's hidden fields how long its page has been open, in whole milliseconds, and whether it came
   * back filled. */
  stamp(): void {
    const open = this.form.querySelector<HTMLInputElement>(FORM_OPEN);
    const restored = this.form.querySelector<HTMLInputElement>(FORM_RESTORED);
    if (open !== null) {
      open.value = String(Math.round(this.clock()));
    }
    if (restored !== null) {
      restored.value = this.cameBackFilled ? FormRestoredSaid : NOT_RESTORED;
    }
  }
}

/** Has the contact page's form, which the browser posts as the server draws it, say how its letter was written as it
 * goes. */
export function startFormSigns(page: Document, clock: Clock): void {
  const form = page.querySelector<HTMLFormElement>(WRITE_FORM);
  if (form !== null) {
    const signs = new FormSigns(form, clock);
    form.addEventListener("submit", () => signs.stamp());
  }
}
