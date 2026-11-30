// The form's Dialog, run over the résumé's first screen the server draws (tests/drawn.ts), as a browser that runs no
// invoker commands runs it, as jsdom is one. jsdom opens no dialog either, so a test watches the dialog's own showModal
// and close be asked for.
import { afterEach, expect, test, vi } from "vitest";
import { startDialogCommands } from "../../src/controllers/dialog";
import { WRITE_DIALOG } from "../../src/controllers/writedialog";
import { drawnPage } from "../drawn";

const resumePage = drawnPage("/");

// The parts as the server draws them: the buttons that open the Dialog and close it by their commands
const OPENS = '[data-part="write-open"]';
const CLOSES = '[data-part="write-close"]';

/** The dialog's own methods, as a test watches them asked for. */
interface Watched {
  shown: ReturnType<typeof vi.fn<(this: HTMLDialogElement) => void>>;
  closed: ReturnType<typeof vi.fn<(this: HTMLDialogElement) => void>>;
}

/** The résumé's first screen as a browser parses it, its dialogs' methods watched, its buttons started. */
function started(): { page: Document; watched: Watched } {
  const page = new DOMParser().parseFromString(resumePage, "text/html");
  const watched: Watched = { shown: vi.fn(), closed: vi.fn() };
  HTMLDialogElement.prototype.showModal = watched.shown;
  HTMLDialogElement.prototype.close = watched.closed;
  startDialogCommands(page);
  return { page, watched };
}

/** The element of a page a selector finds, which the page draws. */
function found(page: Document, selector: string): HTMLElement {
  const element = page.querySelector<HTMLElement>(selector);
  if (element === null) {
    throw new Error(`the page has no ${selector}`);
  }
  return element;
}

afterEach(() => {
  Reflect.deleteProperty(HTMLDialogElement.prototype, "showModal");
  Reflect.deleteProperty(HTMLDialogElement.prototype, "close");
});

test("a press on the primary button opens the Dialog as a window over the page", () => {
  const { page, watched } = started();
  found(page, OPENS).click();
  expect(watched.shown.mock.contexts).toEqual([found(page, WRITE_DIALOG)]);
});

test("a press on the cross closes the Dialog", () => {
  const { page, watched } = started();
  found(page, CLOSES).click();
  expect(watched.closed.mock.contexts).toEqual([found(page, WRITE_DIALOG)]);
});
