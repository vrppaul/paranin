// What every stylesheet of the page is held to beyond stylelint's standard rules. A colour lives in the design
// tokens alone (.claude/rules/code.md): src/tokens/tokens.css, which scripts/tokens writes from design/tokens.yaml,
// so no other stylesheet writes one, by its value, its name, a system's colour or a function that makes one; it
// names a token. So does a size, a time and a weight: no other stylesheet writes a unit, nor a weight, a line, an
// opacity or a layer of its own.

// CSS's system colours, the browser's own, which are no tokens either: a property that takes a colour, every one
// named for a colour (stop-color, -webkit-tap-highlight-color) and every custom property among them, since one may
// carry a colour to another, refuses a value naming one, in any case, as a word of its own; so a custom property's
// name in a value (var(--field-width)) or a word joined to another by a hyphen passes, and a property that takes
// none (grid-area: mark) is never read
const COLOUR_PROPERTIES =
  /color|^(--|background|border|outline|fill|stroke|text-decoration|column-rule|box-shadow|text-shadow|text-emphasis)/;
const SYSTEM_COLOURS =
  /(?<![\w-])(AccentColor|AccentColorText|ActiveText|ButtonBorder|ButtonFace|ButtonText|Canvas|CanvasText|Field|FieldText|GrayText|Highlight|HighlightText|LinkText|Mark|MarkText|SelectedItem|SelectedItemText|VisitedText)(?![\w-])/i;

const COLOUR_FUNCTIONS = [
  "rgb",
  "rgba",
  "hsl",
  "hsla",
  "hwb",
  "lab",
  "lch",
  "oklab",
  "oklch",
  "color",
  "color-mix",
  "light-dark",
];

export default {
  extends: ["stylelint-config-standard"],
  // Written by scripts/tokens, whose hook holds it to its source
  ignoreFiles: ["src/tokens/tokens.css"],
  // A component's style stands in its file's <style>, which postcss-html reads out of the markup, held to every rule
  // below as a stylesheet is
  overrides: [{ files: ["**/*.svelte"], customSyntax: "postcss-html" }],
  rules: {
    "color-no-hex": true,
    "color-named": "never",
    "function-disallowed-list": COLOUR_FUNCTIONS,
    "declaration-property-value-disallowed-list": {
      [COLOUR_PROPERTIES.toString()]: [SYSTEM_COLOURS],
    },
    // The font shorthand with values sets the face's every longhand again, the page's ligatures off among them, and
    // so do font-variant and all: a text style sets its size, line and weight, and a control takes the page's face
    // whole, by inherit alone. A property's name is read in any case, as CSS reads it
    // A weight, a line's height, an opacity and a layer, numbers with no unit, are tokens too, named by var()
    "declaration-property-value-allowed-list": {
      "/^font(-variant)?$/i": ["inherit"],
      "/^(font-weight|line-height|opacity|z-index)$/i": ["/^var\\(--[\\w-]+\\)$/", "inherit"],
    },
    "property-disallowed-list": ["/^all$/i"],
    // No unit at all: a size or a time is a token of design/tokens.yaml, which tokens.css writes and every other
    // stylesheet names, and a value written here in any unit would be a second source of the design. A unit joins
    // the list with its first user, a cell's ch or a grid's fr, in the chunk that writes it
    "declaration-property-unit-allowed-list": {
      // a drawing is at most as wide as its column: the block letters, a post's picture. The rule takes the first key
      // that matches a property, so each property's own key stands above the catch-all

      "/^max-width$/": ["%"],
      // the main part and a section's blocks are as wide as their column, and the page at least as tall as the screen,
      // so the foot line stands at its foot (DESIGN.md, FootLine)
      "/^width$/": ["%"],
      "/^min-height$/": ["dvh"],
      // the command line's menu holds as many whole rows as the screen has over the foot line (DESIGN.md, CommandLine)
      "/^max-height$/": ["dvh"],
      // the toast stands over the foot line it hangs from, however tall the line is, and the Dialog on a phone over the
      // keyboard, however tall the layout viewport it is laid out in
      "/^bottom$/": ["%"],
      // the Dialog on a phone rises from under the screen's foot by its own height, however tall it is
      "/^translate$/": ["%"],
      // a grid's column takes the room the others leave: a fact's value beside its label, an entry's words beside its
      // dates; and a tile is never wider than its grid, however narrow the screen
      "/^grid-template-columns$/": ["fr", "%"],
      // the rows of an approval card's two head marks are one height, whichever mark is taller
      "/^grid-auto-rows$/": ["fr"],
      // a heading's words beside its block letters are clipped to nothing, half their size from each side, however
      // large they are
      "/^clip-path$/": ["%"],
      "/.*/": [],
    },
    // A media query holds a width alone, in rem, and only the page's widths, since a custom property cannot stand in
    // one (DESIGN.md, Layout): the phone's, below which the page is one column, and the wide screen's, below which the
    // first screen's brief narrows. The rule takes the first key that matches a feature
    "media-feature-name-unit-allowed-list": {
      width: ["rem"],
      "/.*/": [],
    },
    // A pointer is asked of alone whether it is a finger, which tells a screen with no keys
    "media-feature-name-value-allowed-list": {
      width: ["53.75rem", "80rem"],
      pointer: ["coarse"],
    },
    // A container is a post's drawing alone, which picks its layout by the room it has (diagram.css): this rule holds
    // every container's name and a named container query's to it, and lets an unnamed query through; no rule here
    // reads a container query's width or its unit, which a test of internal/face/html holds to the Go that lays the
    // drawing out
    "container-name-pattern": "^diagram$",
    // Never a length fixed in pixels or another of CSS's absolute units, in a declaration or a media query, whatever
    // the lists above come to open: a size is in rem, the text size its reader set, or in a cell's ch, so the whole
    // page grows with it
    "unit-disallowed-list": ["px", "pt", "pc", "in", "cm", "mm", "q"],
  },
};
