// @vitest-environment node
// The build's bound on what a widget costs a reader (plugins/buildsize.ts), run by a real Vite build in Node over small
// fixtures: a widget over the bound is refused whatever chunk the bundler put its weight in, and a build under it, or
// weighty only in the runtime every widget shares, passes.
import { randomBytes } from "node:crypto";
import { mkdir, mkdtemp, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import path from "node:path";
import { build } from "vite";
import { expect, onTestFinished, test } from "vitest";
import { widgetSizeBound } from "../../plugins/buildsize.ts";

// The fixture's folders of the widgets and of the runtime they share, and the entry that loads by name every file no
// other file imports
const WIDGETS_FOLDER_NAME = "widgets";
const RUNTIME_FOLDER_NAME = "runtime";
const ENTRY_NAME = "entry.js";
// The names of the fixtures' widgets, which a refusal names the files of
const WIDGET_NAMES = ["alpha", "beta"];
// How a fixture's folder is named, in the system's folder of temporary files
const SCRATCH_PREFIX = path.join(tmpdir(), "buildsize-");
// The bound the tests build under, in bytes gzipped
const TEST_WIDGET_BOUND = 1_500;
// The hex digits a fixture holds: random, so gzip halves them at best, and the sizes are those gzipped, near half of
// their count: a small file is far under the bound, a large one far over
const SMALL_DIGITS = 500;
const LARGE_DIGITS = 8_000;
// A byte is written in two hex digits
const HEX_DIGITS_PER_BYTE = 2;

/** A fixture's file: where it is, how many random hex digits it holds, and the modules and stylesheets it imports. */
interface FixtureFile {
  path: string;
  digits: number;
  imports: string[];
  styles: string[];
}

/** What a fixture's build must fail by: the widgets it names, none where the build passes. */
interface Case {
  name: string;
  files: FixtureFile[];
  failedBy: string[];
}

/** A file of the fixture that imports and holds nothing but its digits. */
function plain(filePath: string, digits: number): FixtureFile {
  return { path: filePath, digits, imports: [], styles: [] };
}

const CASES: Case[] = [
  {
    name: "a widget under the bound passes",
    files: [plain("widgets/alpha.js", SMALL_DIGITS)],
    failedBy: [],
  },
  {
    name: "a widget whose own dependency makes it large fails",
    files: [
      { path: "widgets/alpha.js", digits: SMALL_DIGITS, imports: ["alpha-dependency.js"], styles: [] },
      plain("alpha-dependency.js", LARGE_DIGITS),
    ],
    failedBy: ["alpha"],
  },
  {
    name: "a file that is no widget's is held to no bound",
    files: [plain("page.js", LARGE_DIGITS)],
    failedBy: [],
  },
  {
    name: "two widgets that share a large module each fail, though the bundler holds it in a chunk of its own",
    files: [
      { path: "widgets/alpha.js", digits: SMALL_DIGITS, imports: ["shared.js"], styles: [] },
      { path: "widgets/beta.js", digits: SMALL_DIGITS, imports: ["shared.js"], styles: [] },
      plain("shared.js", LARGE_DIGITS),
    ],
    failedBy: ["alpha", "beta"],
  },
  {
    name: "a large stylesheet that a chunk two widgets share imports counts against each",
    files: [
      { path: "widgets/alpha.js", digits: SMALL_DIGITS, imports: ["shared.js"], styles: [] },
      { path: "widgets/beta.js", digits: SMALL_DIGITS, imports: ["shared.js"], styles: [] },
      { path: "shared.js", digits: SMALL_DIGITS, imports: [], styles: ["shared.css"] },
      plain("shared.css", LARGE_DIGITS),
    ],
    failedBy: ["alpha", "beta"],
  },
  {
    name: "the runtime the widgets share counts against none, however large",
    files: [
      { path: "widgets/alpha.js", digits: SMALL_DIGITS, imports: ["runtime/large.js"], styles: [] },
      { path: "widgets/beta.js", digits: SMALL_DIGITS, imports: ["runtime/large.js"], styles: [] },
      plain("runtime/large.js", LARGE_DIGITS),
    ],
    failedBy: [],
  },
];

/** A script of a fixture: a string of random hex digits, exported with those of the modules it imports. */
function scriptOf(file: FixtureFile, root: string): string {
  const bindings = file.imports.map((_imported, index) => `dependency${String(index)}`);
  const imports = file.imports.map(
    (imported, index) => `import ${bindings[index] ?? ""} from "${specifierOf(file.path, imported, root)}";\n`,
  );
  const styles = file.styles.map((style) => `import "${specifierOf(file.path, style, root)}";\n`);
  const digits = randomBytes(file.digits / HEX_DIGITS_PER_BYTE).toString("hex");
  return `${imports.join("")}${styles.join("")}export default [${bindings.join(", ")}].join("") + "${digits}";\n`;
}

/** A stylesheet of a fixture: a rule that holds random hex digits, which no minifying drops. */
function stylesheetOf(file: FixtureFile): string {
  return `.fixture { content: "${randomBytes(file.digits / HEX_DIGITS_PER_BYTE).toString("hex")}"; }\n`;
}

/** How each kind of file of the fixture is written, by its extension. */
const WRITERS: Record<string, (file: FixtureFile, root: string) => string> = {
  ".js": scriptOf,
  ".css": stylesheetOf,
};

/** The address by which a file imports another of the fixture, from its own folder. */
function specifierOf(importer: string, imported: string, root: string): string {
  const relative = path.relative(path.dirname(path.join(root, importer)), path.join(root, imported));
  return relative.startsWith(".") ? relative : `./${relative}`;
}

/** The files no other file of the fixture imports, which the entry loads, each lazily, as the site's entry loads a widget. */
function loadedByEntry(files: readonly FixtureFile[]): FixtureFile[] {
  const imported = new Set(files.flatMap((file) => [...file.imports, ...file.styles]));
  return files.filter((file) => !imported.has(file.path) && file.path.endsWith(".js"));
}

/** Writes the fixture's files and its entry; gives the entry's path. */
async function writeFixture(root: string, files: readonly FixtureFile[]): Promise<string> {
  await mkdir(path.join(root, WIDGETS_FOLDER_NAME));
  await mkdir(path.join(root, RUNTIME_FOLDER_NAME));
  for (const file of files) {
    await writeFile(path.join(root, file.path), WRITERS[path.extname(file.path)]?.(file, root) ?? "");
  }
  const loads = loadedByEntry(files).map((file) => `import("./${file.path}");\n`);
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
    plugins: [
      widgetSizeBound({
        bound: TEST_WIDGET_BOUND,
        widgetsFolder: path.join(root, WIDGETS_FOLDER_NAME),
        runtimeFolders: [path.join(root, RUNTIME_FOLDER_NAME)],
      }),
    ],
    build: { write: false, rolldownOptions: { input: entry } },
  });
}

test.each(CASES)("$name", async ({ files, failedBy }) => {
  const root = await mkdtemp(SCRATCH_PREFIX);
  onTestFinished(() => rm(root, { recursive: true }));
  const refusal = await buildFixture(root, await writeFixture(root, files)).then(
    () => "",
    (error: unknown) => String(error),
  );
  expect(WIDGET_NAMES.filter((name) => refusal.includes(name))).toEqual(failedBy);
});
