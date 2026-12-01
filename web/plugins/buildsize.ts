// The bound on a widget's size (docs/REQUIREMENTS.md §5.5). A widget is a chunk of its own, the build's dynamic entry
// that is a file of the widgets' folder; its own code is that chunk and the stylesheet it imports, gzipped, which no
// other chunk of the page counts: the runtime the widgets share is a chunk of its own. A build with a widget over the
// bound fails here, so every build holds it: a hook, CI and the server's.
import { gzipSync } from "node:zlib";
import path from "node:path";
import type { Plugin, Rollup } from "vite";

// What a kilobyte is in the sizes this plugin writes: a thousand bytes, as Vite's own report counts
const BYTES_PER_KILOBYTE = 1000;
// How many places a size written in kilobytes keeps
const KILOBYTE_PLACES = 2;

/** Where the widgets are and how large a widget's own code may be. */
export interface WidgetSizeOptions {
  /** The folder of the site's widgets: a chunk made from a file in it is a widget's. */
  widgetsFolder: string;
  /** The most a widget's own code gzipped may take, in bytes. */
  bound: number;
}

/** A widget's own code: the files that make it, by the name of the chunk, and what they take together gzipped. */
interface WidgetCode {
  fileName: string;
  gzippedBytes: number;
}

/** Whether a build's output is a chunk of code. */
function isChunk(output: Rollup.OutputChunk | Rollup.OutputAsset): output is Rollup.OutputChunk {
  return output.type === "chunk";
}

/** Whether a chunk is a widget's: a dynamic entry made from a file of the widgets' folder. */
function isWidget(chunk: Rollup.OutputChunk, widgetsFolder: string): boolean {
  return chunk.isDynamicEntry && (chunk.facadeModuleId ?? "").startsWith(widgetsFolder + path.sep);
}

/** The bytes of a file gzipped, as the browser is sent them. */
function gzippedSize(source: string | Uint8Array): number {
  return gzipSync(source).length;
}

/** A widget's own code: its chunk and the stylesheets the chunk imports, gzipped together. */
function widgetCodeOf(chunk: Rollup.OutputChunk, bundle: Rollup.OutputBundle): WidgetCode {
  const stylesheets = [...(chunk.viteMetadata?.importedCss ?? [])].map((fileName) => bundle[fileName]);
  const sources = stylesheets.flatMap((output) => (output?.type === "asset" ? [output.source] : []));
  const gzippedBytes = [chunk.code, ...sources].reduce((total, source) => total + gzippedSize(source), 0);
  return { fileName: chunk.fileName, gzippedBytes };
}

/** A size in kilobytes, as it is written in a failure. */
function kilobytes(bytes: number): string {
  return `${(bytes / BYTES_PER_KILOBYTE).toFixed(KILOBYTE_PLACES)} kB`;
}

/** The failure of a widget over the bound: its file, its size and the bound. */
function overBound({ fileName, gzippedBytes }: WidgetCode, bound: number): string {
  return `${fileName} takes ${kilobytes(gzippedBytes)} gzipped, over the bound of ${kilobytes(bound)} a widget has`;
}

/** Fails the build, naming each widget whose own code gzipped takes more than the bound. */
function refuseWidgetsOverBound({ widgetsFolder, bound }: WidgetSizeOptions, bundle: Rollup.OutputBundle): void {
  const failures = Object.values(bundle)
    .filter(isChunk)
    .filter((chunk) => isWidget(chunk, widgetsFolder))
    .map((chunk) => widgetCodeOf(chunk, bundle))
    .filter(({ gzippedBytes }) => gzippedBytes > bound)
    .map((widget) => overBound(widget, bound));
  if (failures.length > 0) {
    throw new Error(failures.join("\n"));
  }
}

/** The plugin that fails a build in which a widget's own code, gzipped, takes more than the bound. */
export function widgetSizeBound(options: WidgetSizeOptions): Plugin {
  return {
    name: "paranin:widget-size-bound",
    apply: "build",
    // After Vite's own plugins, which write the stylesheets into the bundle as it closes
    enforce: "post",
    generateBundle: (_outputOptions, bundle) => refuseWidgetsOverBound(options, bundle),
  };
}
