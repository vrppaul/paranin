// The script every page runs (internal/assets, Site), before the page is first painted: the stylesheet every page
// is drawn in, then the theme, which the page is first seen in, and the switch of the vim keys, which the foot line is
// first seen with; the controllers a page needs only once it is seen load after, by a dynamic import of their own,
// each handed what it waits on from the design's times, and the outline the reading line it measures by; the one that
// runs the buttons' commands on the form's Dialog only in a browser that runs none itself, and the ones that keep it
// over a phone's keyboard and ask its form a question at a time only on a page that has it. A page that shows a widget
// loads the islands, Svelte with them, and at once the code of each widget it shows, found by its name among the
// widgets the build holds, each a chunk of its own.
import type { Component } from "svelte";
import "../ui/ui.css";
import { startTheme } from "../controllers/theme";
import { startVimSwitch } from "../controllers/vimswitch";
import { PICTURE_OPEN } from "../controllers/picturemarkup";
import { WRITE_DIALOG, WRITE_FORM } from "../controllers/writedialog";
import { islandNames } from "../islands/markup";
import type { WidgetProps } from "../islands/widgets";
import { SCREEN_SHARES } from "../tokens/shares";
import { TIMES } from "../tokens/times";

// The system's own theme, which a page follows until its reader chooses one
const SYSTEM_DARK = "(prefers-color-scheme: dark)";
// A window the browser opens over the page, which it closes on Esc after the page's listeners have heard the key: the
// form's Dialog, modal, which leaves the page under it no key, and a way's hint or a series' pick
const MODAL_WINDOW = "dialog:modal";
const OPEN_WINDOW = `:popover-open, ${MODAL_WINDOW}`;
// What a browser that runs a button's command on a dialog itself has; one that has it not, older, needs the script
const RUNS_COMMANDS = "command" in HTMLButtonElement.prototype;
// Every widget's code, by its component's path, each loaded only when called: the folder internal/assets finds a
// widget's code in the manifest by
const WIDGETS = import.meta.glob<Component<WidgetProps>>("../widgets/*.svelte", { import: "default" });

// the system's scheme, which the theme and the widgets both follow
const systemScheme = matchMedia(SYSTEM_DARK);
startTheme(document, () => localStorage, systemScheme);
startVimSwitch(document, () => localStorage);
// what stands over the page, which the tooltips and the command line ask before they answer Esc
const loadedOverlay = Promise.all([import("../controllers/tooltip"), import("../controllers/overlay")]).then(
  ([{ startTooltips }, { Overlay }]) =>
    new Overlay(
      startTooltips(document),
      () => document.querySelector(OPEN_WINDOW) !== null,
      () => document.querySelector(MODAL_WINDOW) !== null,
    ),
);
void Promise.all([import("../controllers/tooltip"), loadedOverlay]).then(([{ hideOnEsc }, overlay]) =>
  hideOnEsc(document, overlay),
);
void Promise.all([import("../controllers/commandline"), import("../controllers/search"), loadedOverlay]).then(
  ([{ startCommandLine }, { HighlightMarks, PageLayout }, overlay]) =>
    startCommandLine(
      document,
      (address) => location.assign(address),
      new HighlightMarks(CSS.highlights),
      new PageLayout(window),
      () => sessionStorage,
      overlay,
      (target, callback) => new ResizeObserver(callback).observe(target),
    ),
);
if (!RUNS_COMMANDS) {
  void import("../controllers/dialog").then(({ startDialogCommands }) => startDialogCommands(document));
}
// the form's Dialog stands on every page but the contact page, whose form is posted as the server draws it; either
// says how its letter was written as it goes
if (document.querySelector(WRITE_DIALOG) !== null) {
  void import("../controllers/overkeyboard").then(({ keepDialogOverKeyboard }) =>
    keepDialogOverKeyboard(document, window.visualViewport),
  );
  void import("../controllers/form").then(({ startForm }) =>
    startForm(
      document,
      (address, init) => fetch(address, init),
      () => performance.now(),
    ),
  );
} else if (document.querySelector(WRITE_FORM) !== null) {
  void import("../controllers/formsigns").then(({ startFormSigns }) =>
    startFormSigns(document, () => performance.now()),
  );
}
// a post's pictures open in a window over the page
if (document.querySelector(PICTURE_OPEN) !== null) {
  void import("../controllers/pictures").then(({ startPictures }) => startPictures(document));
}
void import("../controllers/copy").then(({ startCopying }) => startCopying(document, navigator.clipboard, TIMES.toast));
void import("../controllers/technologies").then(({ startTechnologies }) => startTechnologies(document));
// the components the page's islands show, each one's code loading beside the islands', not after them
const shownComponents = islandNames(document);
if (shownComponents.length > 0) {
  const loading = new Map(shownComponents.map((name) => [name, WIDGETS[`../widgets/${name}.svelte`]?.()]));
  void import("../islands/widgets").then(({ startWidgets }) =>
    startWidgets(document, (name) => loading.get(name), systemScheme),
  );
}
void import("../controllers/outline").then(({ startOutline }) =>
  startOutline(
    document,
    window,
    (callback, options) => new IntersectionObserver(callback, options),
    SCREEN_SHARES.readingLine,
  ),
);
