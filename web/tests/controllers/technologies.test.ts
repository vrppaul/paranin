// The technologies of the experience, run over the experience's tab the server draws: the HTML face's golden page
// (internal/face/html/testdata), which that face's own tests hold to what it writes. Go stands twice there, put forward
// in the head and beside a role.
import { expect, test } from "vitest";
import { startTechnologies } from "../../src/controllers/technologies";
import experiencePage from "../../../internal/face/html/testdata/experience.html?raw";

// The technologies' links as the server draws them, and the mark of those under the pointer
const TECHNOLOGY = '[data-part="technology"]';
const POINTED = "data-pointed";

/** The golden page with its technologies started. */
function started(): void {
  const parsed = new DOMParser().parseFromString(experiencePage, "text/html");
  document.documentElement.innerHTML = parsed.documentElement.innerHTML;
  startTechnologies(document);
}

/** The first link of a technology, by its slug, which the golden page draws. */
function linkOf(technology: string): HTMLElement {
  const link = document.querySelector<HTMLElement>(`${TECHNOLOGY}[data-technology="${technology}"]`);
  if (link === null) {
    throw new Error(`the page names no technology ${technology}`);
  }
  return link;
}

/** The slug of each link the page marks as under the pointer, in the page's order. */
function pointed(): string[] {
  return [...document.querySelectorAll<HTMLElement>(`${TECHNOLOGY}[${POINTED}]`)].map(
    (link) => link.dataset["technology"] ?? "",
  );
}

test("the pointer on a technology marks every link of it on the page, and no other", () => {
  started();
  linkOf("go").dispatchEvent(new MouseEvent("mouseenter"));
  expect(pointed()).toEqual(["go", "go"]);
});

test("the pointer leaving a technology marks none", () => {
  started();
  linkOf("go").dispatchEvent(new MouseEvent("mouseenter"));
  linkOf("go").dispatchEvent(new MouseEvent("mouseleave"));
  expect(pointed()).toEqual([]);
});

test("the pointer going from one technology to another marks the other's alone", () => {
  started();
  linkOf("go").dispatchEvent(new MouseEvent("mouseenter"));
  linkOf("go").dispatchEvent(new MouseEvent("mouseleave"));
  linkOf("docker").dispatchEvent(new MouseEvent("mouseenter"));
  expect(pointed()).toEqual(["docker"]);
});
