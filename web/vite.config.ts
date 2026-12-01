// The page's one build (docs/ARCHITECTURE.md, ADR-0004, D22): every entry the site names, written with a hash in
// its name into build/web, and a manifest naming each, which the Go server reads (internal/assets) and serves the
// files from. In development `pnpm watch` writes the same files again on every change, so the page is always
// served as it will be, under the same Content-Security-Policy. The posts' widgets, Svelte components, are built
// through Svelte's plugin (svelte.config.js), each a chunk of its own, with its style, that the entry imports lazily;
// their props' schemas into JSON Schema beside the manifest (plugins/widgetprops.ts). vitest runs the tests under
// tests/ in jsdom, a document with no browser.
import path from "node:path";
import { fileURLToPath } from "node:url";
import { svelte } from "@sveltejs/vite-plugin-svelte";
import { defineConfig } from "vitest/config";
import { widgetSizeBound } from "./plugins/buildsize.ts";
import { WIDGET_PROPS, WIDGETS_FOLDER } from "./plugins/widgetprops.ts";

// The mode vitest runs Vite in, and the condition a package's exports name its build for a browser by
const TEST_MODE = "test";
const BROWSER_CONDITION = "browser";
// The most a widget may cost a reader, its code and stylesheets gzipped beyond the runtime every widget shares, 20 kB,
// which a build over fails (docs/REQUIREMENTS.md §5.5)
const WIDGET_BOUND_BYTES = 20_000;
// The runtime every widget shares: Svelte's package, the folder of what widgets read of the page, and the one that
// runs the widgets
const WIDGET_RUNTIME_FOLDERS = [
  path.dirname(fileURLToPath(import.meta.resolve("svelte/package.json"))),
  fileURLToPath(new URL("./src/kit", import.meta.url)),
  fileURLToPath(new URL("./src/islands", import.meta.url)),
];

export default defineConfig(({ mode }) => ({
  plugins: [
    svelte(),
    WIDGET_PROPS,
    widgetSizeBound({
      widgetsFolder: WIDGETS_FOLDER,
      runtimeFolders: WIDGET_RUNTIME_FOLDERS,
      bound: WIDGET_BOUND_BYTES,
    }),
  ],
  // vitest resolves a package as a server does, and Svelte's build for a server mounts no component: the tests run
  // the page's components in jsdom as a browser runs them, by Svelte's build for a browser, which the page's build
  // takes already
  resolve: mode === TEST_MODE ? { conditions: [BROWSER_CONDITION] } : {},
  build: {
    outDir: "../build/web",
    emptyOutDir: true,
    // At the build's root, where internal/assets reads it; the server serves only the files it names, never it
    manifest: "manifest.json",
    // The page's policy refuses a data: address (docs/WEB.md, "Security headers"), so no file is inlined
    assetsInlineLimit: 0,
    rolldownOptions: {
      // Every entry the site names, each written once here and once in internal/assets, whose load refuses a
      // build lacking one
      input: ["src/entries/site.ts"],
    },
  },
  test: {
    environment: "jsdom",
    include: ["tests/**/*.test.ts"],
    // the pages the controllers run over, drawn by the Go server of the fixture site once for each run
    globalSetup: ["tests/global-setup.ts"],
  },
}));
