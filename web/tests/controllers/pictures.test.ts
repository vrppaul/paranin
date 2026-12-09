// A post's pictures, run over the fixture post's page the server draws (tests/drawn.ts). jsdom opens no dialog, so a
// test watches the dialog's own showModal be asked for.
import { afterEach, expect, test, vi } from "vitest";
import { PICTURE_OPEN } from "../../src/controllers/picturemarkup";
import { startPictures } from "../../src/controllers/pictures";
import { drawnPage } from "../drawn";

const postPage = drawnPage("/blog/reading-slowly");

// The window a picture opens, as the server draws it
const PICTURE_VIEW = '[data-part="picture-view"]';

/** What a press on the picture's link did: whether the browser was left to follow the link, and the windows opened. */
interface Pressed {
  followed: boolean;
  shown: ReturnType<typeof vi.fn<(this: HTMLDialogElement) => void>>;
  view: Element | null;
}

/** The fixture post's page, its pictures started, and its first picture's link pressed with the modifiers given. */
function pressed(modifiers: MouseEventInit): Pressed {
  const page = new DOMParser().parseFromString(postPage, "text/html");
  const shown = vi.fn<(this: HTMLDialogElement) => void>();
  HTMLDialogElement.prototype.showModal = shown;
  startPictures(page);
  const press = new MouseEvent("click", { bubbles: true, cancelable: true, ...modifiers });
  page.querySelector(PICTURE_OPEN)?.dispatchEvent(press);
  return { followed: !press.defaultPrevented, shown, view: page.querySelector(PICTURE_VIEW) };
}

afterEach(() => {
  Reflect.deleteProperty(HTMLDialogElement.prototype, "showModal");
});

test("a press on a picture opens that picture's window over the page and leaves its file unfollowed", () => {
  const { followed, shown, view } = pressed({});
  expect(shown.mock.contexts).toEqual([view]);
  expect(followed).toBe(false);
});

test("a press with a modifier key held follows the picture's link and opens no window", () => {
  const { followed, shown } = pressed({ ctrlKey: true });
  expect(shown).not.toHaveBeenCalled();
  expect(followed).toBe(true);
});
