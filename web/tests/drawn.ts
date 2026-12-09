// The pages the tests run over, drawn by the real server of the fixture site as the run starts (tests/global-setup.ts,
// scripts/pages): never a copy kept in git, so a change to the markup the HTML face writes is a change the controllers'
// tests meet at once.
import { join } from "node:path";
import { readFileSync } from "node:fs";
import { inject } from "vitest";

/** The paths of the fixture site the tests draw, each once, which the global setup hands the program that draws them. */
export const DRAWN_PATHS = [
  "/",
  "/experience",
  "/nothing",
  "/projects/tidy-tool",
  "/blog",
  "/blog/reading-slowly",
  "/contact",
] as const;

/** A path of the site the tests draw. */
export type DrawnPath = (typeof DRAWN_PATHS)[number];

// What scripts/pages writes beside the pages: the file of each path, by the path
const MANIFEST_FILE = "manifest.json";

/** The page the server drew for a path of the fixture site, as a browser was served it. */
export function drawnPage(path: DrawnPath): string {
  const folder = inject("pagesFolder");
  const files = JSON.parse(readFileSync(join(folder, MANIFEST_FILE), "utf8")) as Record<string, string>;
  const file = files[path];
  if (file === undefined) {
    throw new Error(`scripts/pages drew no page for ${path}`);
  }
  return readFileSync(join(folder, file), "utf8");
}
