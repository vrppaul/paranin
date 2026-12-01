// The command chips and a post's blocks of code, run over the pages the server draws: the fixture site's pages
// (tests/drawn.ts). A fake clipboard stands for the browser's, and the clock is the test's own, so the toast's time
// passes when a test says.
import { afterEach, beforeEach, expect, test, vi, type Mock } from "vitest";
import { startCopying, type TextClipboard } from "../../src/controllers/copy";
import { drawnPage } from "../drawn";

const resumePage = drawnPage("/");
const projectPage = drawnPage("/projects/tidy-tool");
const notFoundPage = drawnPage("/nothing");
const postPage = drawnPage("/blog/reading-slowly");

// The chip, the words it copies and its button as the server draws them; the toast and its words
const CHIP = '[data-part="command"]';
const COMMAND_WORDS = '[data-part="command-words"]';
const COPY = '[data-part="copy"]';
const TOAST = '[data-part="toast"]';
const TOAST_WORDS = '[data-part="toast-words"]';

// The attribute a button says it copied by, and what it says
const STATE = "data-state";
const COPIED_STATE = "copied";

// How long a toast stays in these tests, in milliseconds, and half of it, when a second press comes; the command the
// fixture's chip copies
const TOAST_TIME = 2400;
const HALF_TOAST_TIME = 1200;
const COMMAND = "ssh example.test";
// The fixture's project's install line, a chip of its own on the project's page
const INSTALL = "go install example.test/tidy@latest";
// A hint's window, which a way of the foot line opens: the first is ssh's, holding the command the first screen does
const HINT = '[data-part="hint"]';
// The fixture's post's block of code, the code it copies and its button
const CODE = '[data-part="code"]';
const CODE_WORDS = '[data-part="code-words"]';
const CODE_COPY = `${CODE} ${COPY}`;
const CODE_TEXT =
  '// slowly reads a page twice, aloud\nfunc slowly(page string) int {\n\tfmt.Println("slowly", page)\n\treturn len(page) * 2\n}';

/** The browser's clipboard as the chip uses it: what it was handed, and whether it refuses. */
class FakeClipboard implements TextClipboard {
  written: string[] = [];
  refuses = false;

  writeText = (text: string): Promise<void> => {
    if (this.refuses) {
      return Promise.reject(new Error("the clipboard refused"));
    }
    this.written.push(text);
    return Promise.resolve();
  };
}

/** The document's element a selector finds, which the page draws. */
function found(selector: string): HTMLElement {
  const element = document.querySelector<HTMLElement>(selector);
  if (element === null) {
    throw new Error(`the page has no ${selector}`);
  }
  return element;
}

/** Adds a page's main part after the document's own, so the document holds that page's chips too. */
function withMainOf(page: string): void {
  const main = new DOMParser().parseFromString(page, "text/html").querySelector("main");
  if (main === null) {
    throw new Error("the page has no main part");
  }
  found("main").after(main);
}

/** The chips of the page, run over a fake clipboard, which the test reads. */
function started(): FakeClipboard {
  const clipboard = new FakeClipboard();
  startCopying(document, clipboard, TOAST_TIME);
  return clipboard;
}

/** What a reader is told of a copy: whether the chip's button says it copied, and whether the toast shows. */
function shown(): { copied: boolean; toast: boolean } {
  return { copied: found(COPY).getAttribute(STATE) === COPIED_STATE, toast: !found(TOAST).hidden };
}

/** The button of the chip that copies a command. */
function copyOf(command: string): HTMLElement {
  const chip = [...document.querySelectorAll<HTMLElement>(CHIP)].find((candidate) =>
    candidate.textContent.includes(command),
  );
  const button = chip?.querySelector<HTMLElement>(COPY);
  if (button === null || button === undefined) {
    throw new Error(`the page has no chip that copies ${command}`);
  }
  return button;
}

/**
 * Lends every element the hidePopover jsdom lacks, as a mock: the windows a script hid are its calls' contexts, in
 * order.
 */
function lentHidePopover(): Mock<() => void> {
  const hidePopover = vi.fn<() => void>();
  HTMLElement.prototype.hidePopover = hidePopover;
  return hidePopover;
}

/** Presses the chip, as a reader clicks it, and lets the clipboard answer. */
async function press(): Promise<void> {
  found(CHIP).click();
  await vi.advanceTimersByTimeAsync(0);
}

/** Makes the document a page, as the browser would show it. */
function showPage(page: string): void {
  document.documentElement.innerHTML = new DOMParser().parseFromString(page, "text/html").documentElement.innerHTML;
}

beforeEach(() => {
  vi.useFakeTimers();
  showPage(resumePage);
});

afterEach(() => {
  document.getSelection()?.removeAllRanges();
  Reflect.deleteProperty(HTMLElement.prototype, "hidePopover");
  vi.useRealTimers();
});

test("the button the server draws hidden shows once the script runs", () => {
  started();
  expect(found(COPY).hidden).toBe(false);
});

test("a press copies the command, the button says so, and the toast says what was copied", async () => {
  const clipboard = started();
  await press();
  expect({ written: clipboard.written, ...shown() }).toEqual({ written: [COMMAND], copied: true, toast: true });
  expect(found(TOAST_WORDS).textContent).toContain(COMMAND);
});

test("each chip copies its own command, and the toast says which", async () => {
  withMainOf(projectPage);
  const clipboard = started();
  copyOf(INSTALL).click();
  await vi.advanceTimersByTimeAsync(0);
  expect(clipboard.written).toEqual([INSTALL]);
  expect(found(TOAST_WORDS).textContent).toContain(INSTALL);
});

test("after the toast's time the button and the toast turn back", async () => {
  started();
  await press();
  await vi.advanceTimersByTimeAsync(TOAST_TIME);
  expect(shown()).toEqual({ copied: false, toast: false });
});

test("a second press keeps the button's word and the toast their whole time from that press", async () => {
  started();
  await press();
  await vi.advanceTimersByTimeAsync(HALF_TOAST_TIME);
  await press();
  await vi.advanceTimersByTimeAsync(HALF_TOAST_TIME);
  expect(shown()).toEqual({ copied: true, toast: true });
});

test("a press on a chip whose words the reader selected copies nothing, so the selection stays", async () => {
  const clipboard = started();
  document.getSelection()?.selectAllChildren(found(COMMAND_WORDS));
  await press();
  expect({ written: clipboard.written, ...shown() }).toEqual({ written: [], copied: false, toast: false });
});

test("a press on the chip copies while words elsewhere on the page are selected", async () => {
  const clipboard = started();
  document.getSelection()?.selectAllChildren(found(".foot"));
  await press();
  expect(clipboard.written).toEqual([COMMAND]);
});

test("a press that leaves the caret in the chip, selecting nothing, copies", async () => {
  const clipboard = started();
  document.getSelection()?.collapse(found(COMMAND_WORDS), 0);
  await press();
  expect(clipboard.written).toEqual([COMMAND]);
});

test.each([
  { name: "the résumé", page: resumePage },
  { name: "the page of no page", page: notFoundPage },
])("on $name a copy from a hint's window closes the window, and the toast says what was copied", async ({ page }) => {
  showPage(page);
  const hidePopover = lentHidePopover();
  started();
  found(`${HINT} ${CHIP}`).click();
  await vi.advanceTimersByTimeAsync(0);
  expect(hidePopover.mock.contexts).toEqual([found(HINT)]);
  expect(found(TOAST_WORDS).textContent).toContain(COMMAND);
});

test("a copy from a chip on the page closes no window", async () => {
  const hidePopover = lentHidePopover();
  started();
  await press();
  expect(hidePopover.mock.contexts).toEqual([]);
});

test("a copy refused in a hint's window leaves it open, the command selected to copy by hand", async () => {
  const hidePopover = lentHidePopover();
  const clipboard = started();
  clipboard.refuses = true;
  found(`${HINT} ${CHIP}`).click();
  await vi.advanceTimersByTimeAsync(0);
  expect({ hidden: hidePopover.mock.contexts, selected: document.getSelection()?.toString() }).toEqual({
    hidden: [],
    selected: COMMAND,
  });
});

test("a copy the browser refuses selects the command for the reader to copy, and says nothing was copied", async () => {
  const clipboard = started();
  clipboard.refuses = true;
  await press();
  expect({ selected: document.getSelection()?.toString(), ...shown() }).toEqual({
    selected: COMMAND,
    copied: false,
    toast: false,
  });
});

test("a block of code copies its code from its button, which says so, and the toast says the code was copied", async () => {
  showPage(postPage);
  const clipboard = started();
  found(CODE_COPY).click();
  await vi.advanceTimersByTimeAsync(0);
  expect({
    written: clipboard.written,
    copied: found(CODE_COPY).getAttribute(STATE) === COPIED_STATE,
    toast: !found(TOAST).hidden,
  }).toEqual({ written: [CODE_TEXT], copied: true, toast: true });
});

test("a press on a block's code itself copies nothing, so a reader selects its lines", async () => {
  showPage(postPage);
  const clipboard = started();
  found(CODE_WORDS).click();
  await vi.advanceTimersByTimeAsync(0);
  expect(clipboard.written).toEqual([]);
});

test("a block's button copies the whole code while the reader has selected some of it", async () => {
  showPage(postPage);
  const clipboard = started();
  document.getSelection()?.selectAllChildren(found(CODE_WORDS));
  found(CODE_COPY).click();
  await vi.advanceTimersByTimeAsync(0);
  expect(clipboard.written).toEqual([CODE_TEXT]);
});
