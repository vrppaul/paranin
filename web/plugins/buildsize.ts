// The bound on what a widget costs a reader (docs/REQUIREMENTS.md §5.5): the code and stylesheets the reader downloads
// to open one widget, beyond the runtime every widget shares, gzipped. A build with a widget over the bound fails here,
// so every build holds it: a hook, CI and the server's.
import { gzipSync } from "node:zlib";
import path from "node:path";
import type { Plugin, Rollup } from "vite";

// What a kilobyte is in the sizes this plugin writes: a thousand bytes, as Vite's own report counts
const BYTES_PER_KILOBYTE = 1000;
// How many places a size written in kilobytes keeps
const KILOBYTE_PLACES = 2;

/** Where the widgets and the runtime they share are, and how much one widget may cost. */
export interface WidgetSizeOptions {
  /** The folder of the site's widgets: a chunk made from a file in it is a widget's. */
  widgetsFolder: string;
  /**
   * The folders of the modules every widget shares, which the reader has once for all: a chunk made of these alone
   * costs no widget anything, and a chunk that holds any other module counts whole.
   */
  runtimeFolders: readonly string[];
  /** The most a widget may cost, its code and stylesheets gzipped, in bytes. */
  bound: number;
}

/** A widget and what it costs, gzipped. */
interface WidgetCost {
  fileName: string;
  gzippedBytes: number;
}

/** Whether a build's output is a chunk of code. */
function isChunk(output: Rollup.OutputChunk | Rollup.OutputAsset | undefined): output is Rollup.OutputChunk {
  return output?.type === "chunk";
}

/** Whether a file is in a folder, or in one below it. */
function isInside(file: string, folder: string): boolean {
  return file.startsWith(folder + path.sep);
}

/** Whether a chunk is a widget's: a dynamic entry made from a file of the widgets' folder. */
function isWidget(chunk: Rollup.OutputChunk, { widgetsFolder }: WidgetSizeOptions): boolean {
  return chunk.isDynamicEntry && isInside(chunk.facadeModuleId ?? "", widgetsFolder);
}

/** Whether a chunk is made of the shared runtime alone. */
function isRuntime(chunk: Rollup.OutputChunk, { runtimeFolders }: WidgetSizeOptions): boolean {
  // a chunk of no module is nothing the runtime is known to hold, so it counts
  return (
    chunk.moduleIds.length > 0 &&
    chunk.moduleIds.every((moduleId) => runtimeFolders.some((folder) => isInside(moduleId, folder)))
  );
}

/**
 * The chunks a widget's chunk costs a reader: itself and what it loads, statically or by a dynamic import that is no
 * widget (a widget it loads later costs its own bound), each once. The runtime and the page's entry are not counted:
 * the reader has them before any widget.
 */
function collectChunks(
  chunk: Rollup.OutputChunk,
  bundle: Rollup.OutputBundle,
  options: WidgetSizeOptions,
  collected: Set<Rollup.OutputChunk>,
): void {
  if (collected.has(chunk) || chunk.isEntry || isRuntime(chunk, options)) {
    return;
  }
  collected.add(chunk);
  const loaded = chunk.imports.concat(chunk.dynamicImports).map((fileName) => bundle[fileName]);
  for (const next of loaded.filter(isChunk)) {
    if (!isWidget(next, options) || chunk.imports.includes(next.fileName)) {
      collectChunks(next, bundle, options, collected);
    }
  }
}

/** The stylesheets of chunks, by their files, each once. */
function stylesheetsOf(chunks: Iterable<Rollup.OutputChunk>, bundle: Rollup.OutputBundle): Set<Rollup.OutputAsset> {
  const stylesheets = new Set<Rollup.OutputAsset>();
  for (const chunk of chunks) {
    for (const fileName of chunk.viteMetadata?.importedCss ?? []) {
      const stylesheet = bundle[fileName];
      if (stylesheet?.type === "asset") {
        stylesheets.add(stylesheet);
      }
    }
  }
  return stylesheets;
}

/** What a widget costs: the gzipped code of its chunks and of their stylesheets. */
function costOf(widget: Rollup.OutputChunk, bundle: Rollup.OutputBundle, options: WidgetSizeOptions): WidgetCost {
  const chunks = new Set<Rollup.OutputChunk>();
  collectChunks(widget, bundle, options, chunks);
  const sources: Array<string | Uint8Array> = [...chunks].map(({ code }) => code);
  sources.push(...[...stylesheetsOf(chunks, bundle)].map(({ source }) => source));
  const gzippedBytes = sources.reduce((total, source) => total + gzipSync(source).length, 0);
  return { fileName: widget.fileName, gzippedBytes };
}

/** A size in kilobytes, as it is written in a failure. */
function kilobytes(bytes: number): string {
  return `${(bytes / BYTES_PER_KILOBYTE).toFixed(KILOBYTE_PLACES)} kB`;
}

/** The failure of a widget over the bound: its file, its cost and the bound. */
function overBound({ fileName, gzippedBytes }: WidgetCost, bound: number): string {
  return `${fileName} costs ${kilobytes(gzippedBytes)} gzipped beyond the shared runtime, over the bound of ${kilobytes(bound)} a widget has`;
}

/** Fails the build, naming each widget that costs more than the bound. */
function refuseWidgetsOverBound(options: WidgetSizeOptions, bundle: Rollup.OutputBundle): void {
  const failures = Object.values(bundle)
    .filter(isChunk)
    .filter((chunk) => isWidget(chunk, options))
    .map((chunk) => costOf(chunk, bundle, options))
    .filter(({ gzippedBytes }) => gzippedBytes > options.bound)
    .map((widget) => overBound(widget, options.bound));
  if (failures.length > 0) {
    throw new Error(failures.join("\n"));
  }
}

/** The plugin that fails a build in which a widget costs a reader, gzipped, more than the bound. */
export function widgetSizeBound(options: WidgetSizeOptions): Plugin {
  return {
    name: "paranin:widget-size-bound",
    apply: "build",
    // After Vite's own plugins, which write the stylesheets into the bundle as it closes
    enforce: "post",
    generateBundle: (_outputOptions, bundle) => refuseWidgetsOverBound(options, bundle),
  };
}
