// A post's pictures, run over the fixture post's page the server draws (tests/drawn.ts). jsdom opens no dialog, so a
// test watches the dialog's own showModal be asked for.
import { afterEach, expect, test, vi } from "vitest";
import { PICTURE_OPEN } from "../../src/controllers/picturemarkup";
import { startPictures } from "../../src/controllers/pictures";
import { drawnPage } from "../drawn";

const postPage = drawnPage("/blog/reading-slowly");

// The window a picture opens, as the server draws it
const PICTURE_VIEW = '[data-part="picture-view"]';

afterEach(() => {
  Reflect.deleteProperty(HTMLDialogElement.prototype, "showModal");
});

test("a press on a picture opens that picture's window over the page", () => {
  const page = new DOMParser().parseFromString(postPage, "text/html");
  const shown = vi.fn<(this: HTMLDialogElement) => void>();
  HTMLDialogElement.prototype.showModal = shown;
  startPictures(page);
  page.querySelector<HTMLElement>(PICTURE_OPEN)?.click();
  expect(shown.mock.contexts).toEqual([page.querySelector(PICTURE_VIEW)]);
});
