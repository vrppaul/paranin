// @vitest-environment node
// The build's bound on a widget's size (plugins/buildsize.ts), run by a real Vite build in Node over small fixtures: a
// widget over the bound is refused, and a build under it passes.
import { randomBytes } from "node:crypto";
import { mkdir, mkdtemp, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import path from "node:path";
import { build } from "vite";
import { expect, onTestFinished, test } from "vitest";
import { widgetSizeBound } from "../../plugins/buildsize.ts";

// The folder of the fixtures' widgets inside the fixture's folder, and the entry that loads every file by name
const WIDGETS_FOLDER_NAME = "widgets";
const ENTRY_NAME = "entry.js";
// How a fixture's file is named, in the system's folder of temporary files
const SCRATCH_PREFIX = path.join(tmpdir(), "buildsize-");
// The bound the tests build under, in bytes gzipped
const TEST_WIDGET_BOUND = 1_500;
// The hex digits a fixture holds: random, so gzip halves them at best, and the sizes below are those gzipped, near
// half of their count
const SMALL_DIGITS = 500;
const LARGE_DIGITS = 8_000;
// A byte is written in two hex digits
const HEX_DIGITS_PER_BYTE = 2;
// The share of a large file's digits a page's file holds: still over a widget's bound, which a page's file is not held to
const PAGE_SHARE = 2;

/** A fixture's file: its folder in the fixture, its name, and the number of random hex digits it holds. */
interface FixtureFile {
  folder: string;
  name: string;
  digits: number;
}

/** What a build of fixture files is held to, and which file or total it must fail by, if any. */
interface Case {
  name: string;
  files: FixtureFile[];
  failedBy: string | undefined;
}

const CASES: Case[] = [
  {
    name: "a widget under its bound passes",
    files: [
      { folder: WIDGETS_FOLDER_NAME, name: "small", digits: SMALL_DIGITS },
      { folder: ".", name: "page", digits: SMALL_DIGITS },
    ],
    failedBy: undefined,
  },
  {
    name: "a widget over its bound fails by its file",
    files: [{ folder: WIDGETS_FOLDER_NAME, name: "large", digits: LARGE_DIGITS }],
    failedBy: "large",
  },
  {
    name: "a file that is no widget's is held to no bound",
    files: [{ folder: ".", name: "page", digits: LARGE_DIGITS / PAGE_SHARE }],
    failedBy: undefined,
  },
];

/** A module whose code is a string of random hex digits, which no compression shrinks far. */
function moduleOf(digits: number): string {
  return `export default "${randomBytes(digits / HEX_DIGITS_PER_BYTE).toString("hex")}";\n`;
}

/** Writes the fixture's files and an entry that loads each lazily, as the site's entry loads a widget; gives the entry. */
async function writeFixture(root: string, files: readonly FixtureFile[]): Promise<string> {
  await mkdir(path.join(root, WIDGETS_FOLDER_NAME));
  for (const { folder, name, digits } of files) {
    await writeFile(path.join(root, folder, `${name}.js`), moduleOf(digits));
  }
  const loads = files.map(({ folder, name }) => `import("./${folder}/${name}.js");\n`);
  const entry = path.join(root, ENTRY_NAME);
  await writeFile(entry, loads.join(""));
  return entry;
}

/** Builds the fixture's entry under the plugin, writing nothing. */
async function buildFixture(root: string, entry: string): Promise<unknown> {
  return build({
    root,
    configFile: false,
    logLevel: "silent",
    plugins: [widgetSizeBound({ bound: TEST_WIDGET_BOUND, widgetsFolder: path.join(root, WIDGETS_FOLDER_NAME) })],
    build: { write: false, rolldownOptions: { input: entry } },
  });
}

test.each(CASES)("$name", async ({ files, failedBy }) => {
  const root = await mkdtemp(SCRATCH_PREFIX);
  onTestFinished(() => rm(root, { recursive: true }));
  const entry = await writeFixture(root, files);
  const built = buildFixture(root, entry);
  if (failedBy === undefined) {
    await expect(built).resolves.toBeDefined();
  } else {
    await expect(built).rejects.toThrow(failedBy);
  }
});
