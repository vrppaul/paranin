// The form's Dialog (DESIGN.md, Dialog), over the markup internal/face/html draws: the primary button opens it and
// its cross closes it by their own commands, which a browser that runs invoker commands runs itself, and the site's
// entry loads none of this. A browser older than commands still has the dialog, which a press here opens as a window
// over the page and closes, as the commands would. Esc, the focus going to what the Dialog asks first and back to the
// button once it closes are the dialog's own, in either browser.

import { WRITE_DIALOG } from "./writedialog";

// The parts as the server draws them: the buttons that open the Dialog, and those inside it that close it
const OPENS = '[data-part="write-open"]';
const CLOSES = '[data-part="write-close"]';

/** Lets the page's buttons open and close its Dialog, as a browser with invoker commands does by their commands. */
export function startDialogCommands(page: Document): void {
  const dialog = page.querySelector<HTMLDialogElement>(WRITE_DIALOG);
  if (dialog === null) {
    return;
  }
  for (const button of page.querySelectorAll(OPENS)) {
    button.addEventListener("click", () => dialog.showModal());
  }
  for (const button of dialog.querySelectorAll(CLOSES)) {
    button.addEventListener("click", () => dialog.close());
  }
}
