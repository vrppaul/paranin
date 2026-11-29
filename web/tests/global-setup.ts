// vitest's global setup: draws the fixture site's pages once for the run, into a temporary folder it removes after,
// by the Go program of scripts/pages run from the repository's root, and hands the folder to the tests (tests/drawn.ts).
import { execFileSync } from "node:child_process";
import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import type { TestProject } from "vitest/node";
import { DRAWN_PATHS } from "./drawn";

// The repository's root from web/, and the folder's name, the program, and the command that runs it
const REPOSITORY_ROOT = "..";
const FOLDER_PREFIX = "paranin-pages-";
const GO_COMMAND = "go";
const PROGRAM = "./scripts/pages";

declare module "vitest" {
  export interface ProvidedContext {
    pagesFolder: string;
  }
}

export default function setup(project: TestProject): () => void {
  const folder = mkdtempSync(join(tmpdir(), FOLDER_PREFIX));
  execFileSync(GO_COMMAND, ["run", PROGRAM, folder, ...DRAWN_PATHS], { cwd: REPOSITORY_ROOT, stdio: "inherit" });
  project.provide("pagesFolder", folder);
  return () => rmSync(folder, { recursive: true, force: true });
}
