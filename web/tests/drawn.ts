// The pages the tests run over, drawn by the real server of the fixture site as the run starts (tests/global-setup.ts,
// scripts/pages): never a copy kept in git, so a change to the markup the HTML face writes is a change the controllers'
// tests meet at once.
import { join } from "node:path";
import { readFileSync } from "node:fs";
import { inject } from "vitest";

/** The paths of the fixture site the tests draw, each once, which the global setup hands the program that draws them. */
export const DRAWN_PATHS = ["/", "/experience", "/nothing", "/p/tidy-tool", "/blog", "/blog/reading-slowly"] as const;

/** A path of the site the tests draw. */
export type DrawnPath = (typeof DRAWN_PATHS)[number];

// How scripts/pages names the file of a page: the root's is the index, every file ends in .html
const ROOT_FILE = "index";
const FILE_ENDING = ".html";

/** The file scripts/pages writes the page of a path to, in the folder it draws into. */
function fileOf(path: string): string {
  const name = path.replace(/^\/+|\/+$/g, "");
  return `${name === "" ? ROOT_FILE : name}${FILE_ENDING}`;
}

/** The page the server drew for a path of the fixture site, as a browser was served it. */
export function drawnPage(path: DrawnPath): string {
  return readFileSync(join(inject("pagesFolder"), fileOf(path)), "utf8");
}
