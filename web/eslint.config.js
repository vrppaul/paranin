// What the page's TypeScript and its Svelte components are held to beyond the type checker: typescript-eslint's strict
// rules over the types, Svelte's plugin's, the layers of src/ (docs/FOUNDATION.md §5.3), and the rules for any code
// (.claude/rules/code.md) a linter can hold. Taken in part from claude-review's frontend/eslint.config.js: its layers,
// its names, its nested helpers, its lookups by id, how it reads a component and what it refuses in one's markup of
// any page, markup handed over whole and a style written in place; what it holds of Tailwind and its own library
// comes here with the parts that need it. typescript-eslint takes TypeScript below 6.1 alone, so web/package.json
// pins TypeScript at 6.0.
import eslint from "@eslint/js";
import svelte from "eslint-plugin-svelte";
import tseslint from "typescript-eslint";
import svelteConfig from "./svelte.config.js";

// What each part of src/ may build on. A part importing one it is not listed with fails here: nothing reaches up
// into what is built on it. A part comes into the list with its first module
const LAYERS = {
  // The scripts a page runs: the stylesheet it is drawn in, the controllers over the server's markup, the islands, and
  // the design's times they wait and shares of the screen they measure by
  entries: ["controllers", "islands", "ui", "tokens"],
  // Behaviour over the markup the server draws, each over one part of it, on the logic of the page and the design's
  // themes
  controllers: ["domain", "tokens"],
  // The page's logic, with no page to touch: the command line's
  domain: [],
  // What runs a component in the markup the server draws: each post's widget, its code handed in by the entry, told the
  // page it is shown in, in the theme the page's rule decides
  islands: ["controllers", "kit", "tokens"],
  // What a widget draws by and the page tells it, in the design's colours: it knows nothing of how the page decides
  kit: ["tokens"],
};
// Every part of src/, those that hold no script among them: a stylesheet is reached by an import as a module is
const PARTS = [...Object.keys(LAYERS), "ui", "tokens"];

/** The imports a part may not use: every part it is not listed as building on, and any path climbing out of src/. */
function outOfReach(part) {
  const others = PARTS.filter((other) => other !== part && !LAYERS[part].includes(other));
  return [...others.map((other) => `../${other}/*`), "../../*"];
}

// A part is named one way, `../entries/site`: `./../entries/site`, `../controllers/../entries/site` and
// `.//../tokens` reach another part by a spelling no pattern of a part would refuse, so a path with an empty, `.`
// or `..` step past the `./` or the `../` steps it opens with is refused everywhere. Those it opens with are taken
// whole, by a lookahead's capture no later step gives back, so the tests' widget's `../../src/kit` passes
const PLAINLY_NAMED = {
  regex: String.raw`//|^(?=(\./|(?:\.\./)*))\1(?:.*/)?\.\.?(?:/|$)`,
  message: "Name a module plainly, with no empty, . or .. step past the ./ or ../ steps it opens with",
};

// The parts of src/ a post's widget builds on (docs/FOUNDATION.md §5.3): the tests' widget stands with the tests and
// builds on them alone, so any path climbing out of its folder reaches one of them, or is refused
const WIDGET_PARTS = ["kit", "ui"];
const TESTS_WIDGET_REACH = {
  regex: String.raw`^\.\./(?!\.\./src/(?:${WIDGET_PARTS.join("|")})/)`,
  message: `a widget builds only on ${WIDGET_PARTS.join(", ")}`,
};

const layerRules = Object.keys(LAYERS).map((part) => ({
  files: [`src/${part}/**`],
  rules: {
    "no-restricted-imports": [
      "error",
      {
        patterns: [
          { group: outOfReach(part), message: `${part}/ builds only on ${LAYERS[part].join(", ") || "nothing"}` },
          PLAINLY_NAMED,
        ],
      },
    ],
  },
}));

// The fewest letters a name may have: `row`, `end`. The rule counts a name's letters alone, so an abbreviation of
// three letters or more (`btn`, `cfg`) passes it, which scripts/coderules refuses in Go; it is the reviewer's to find
const WHOLE_WORD_LETTERS = 3;

// A helper is a function of its module, with a name and parameters of its own, not a closure in the body of another.
// A one-line lambda handed to a call is still fine; one with a body of statements is a helper wherever it is inside
// another function, and so is a function declared there, a function expression and a class
const NESTED_HELPER = "A helper with logic is a function of the module, not one inside another.";
const NO_NESTED_HELPERS = [
  {
    selector:
      ":function :matches(ArrowFunctionExpression[expression=false], FunctionExpression, FunctionDeclaration, ClassDeclaration, ClassExpression)",
    message: NESTED_HELPER,
  },
];

// An element is found by what it is, a data-part the server's markup gives it, never by an id, which is page-wide.
// A selector is a named constant, so every string that names an id as a selector is refused wherever it stands:
// `#name` at a selector's start or after a combinator, a comma or a bracket, and `[id…]`
const BY_PAGE_WIDE_ID = "Find an element by its data-part, never by a page-wide id.";
const NAMES_AN_ID = String.raw`/(^|[\s>+~,(])#[A-Za-z]|\[id\b/`;
const NO_PAGE_WIDE_ID_LOOKUPS = [
  { selector: "CallExpression[callee.property.name='getElementById']", message: BY_PAGE_WIDE_ID },
  { selector: `Literal[value=${NAMES_AN_ID}]`, message: BY_PAGE_WIDE_ID },
  { selector: `TemplateElement[value.raw=${NAMES_AN_ID}]`, message: BY_PAGE_WIDE_ID },
];

// A page's colour scheme is chosen by an attribute on its root, which base.css turns into color-scheme: the build
// writes each token's light-dark() pair as variables the stylesheet's rules switch, and a scheme set as a style
// passes them by, so a script never names one, as a property, a key or in a style's text
const SCHEME_BY_ATTRIBUTE =
  "Choose the colour scheme by the root's data-theme, never as a style (src/controllers/theme.ts).";
// The property in any spelling, but not as the end of a media feature, `(prefers-color-scheme: dark)`, which asks
// the system's scheme and sets none
const NAMES_A_SCHEME = "/(^|[^-])color-?scheme/i";
const NO_STYLED_SCHEME = [
  { selector: "MemberExpression[property.name='colorScheme']", message: SCHEME_BY_ATTRIBUTE },
  { selector: `Literal[value=${NAMES_A_SCHEME}]`, message: SCHEME_BY_ATTRIBUTE },
  { selector: `TemplateElement[value.raw=${NAMES_A_SCHEME}]`, message: SCHEME_BY_ATTRIBUTE },
];

// No state at a module's level (.claude/rules/code.md): what changes is held by whoever is handed it, so a variable
// a module declares outside every function, exported or not, is a const. The rule reads the keyword alone: a const
// bound to a value that changes, a Map or an array filled later, passes it, and is the reviewer's to find
const STATE_HELD_BY_ITS_USER = "Hold what changes where it is handed, never in a variable of the module.";
const NO_MODULE_STATE = [
  { selector: "Program > VariableDeclaration[kind!='const']", message: STATE_HELD_BY_ITS_USER },
  {
    selector: "Program > ExportNamedDeclaration > VariableDeclaration[kind!='const']",
    message: STATE_HELD_BY_ITS_USER,
  },
];

// A component is styled by its classes, in its stylesheet, which names tokens: never by a style written in its markup,
// which the page's policy refuses as an attribute and which no stylesheet's check reads as a directive. A number only
// the component knows reaches its stylesheet as a custom property, style:--name
const STYLED_BY_CLASSES = "Style with a class; hand a number the stylesheet needs to it as style:--name.";
// A component's stylesheet is a file the build writes beside its script: one the component asks Svelte to inject into
// the page, by its options or as a <style> of the page's head, the page's policy refuses, and the widget draws unstyled
const STYLED_FROM_ITS_FILE = "Keep a component's style in its own <style>, which the build writes to a file.";
const NO_STYLE_IN_MARKUP = [
  { selector: "SvelteAttribute[key.name='style']", message: STYLED_BY_CLASSES },
  { selector: "SvelteStyleDirective:not([key.name.name=/^--/])", message: STYLED_BY_CLASSES },
  {
    selector: "SvelteElement[name.name='svelte:options'] > SvelteStartTag > SvelteAttribute[key.name='css']",
    message: STYLED_FROM_ITS_FILE,
  },
  {
    selector: "SvelteElement[name.name='svelte:head'] :matches(SvelteStyleElement, SvelteElement[name.name='style'])",
    message: STYLED_FROM_ITS_FILE,
  },
];

// The syntax the rules for any code refuse in every script, the page-wide id's lookups aside
const REFUSED_SYNTAX = [...NO_NESTED_HELPERS, ...NO_STYLED_SCHEME, ...NO_MODULE_STATE, ...NO_STYLE_IN_MARKUP];

export default tseslint.config(
  eslint.configs.recommended,
  ...tseslint.configs.strictTypeChecked,
  ...svelte.configs.recommended,
  {
    // The rules that read types read them from the TypeScript program a file is in, which tsconfig.json names: the
    // page's, a component's script among it, or the build's
    files: ["**/*.ts", "**/*.svelte"],
    languageOptions: {
      parserOptions: {
        projectService: true,
        extraFileExtensions: [".svelte"],
        tsconfigRootDir: import.meta.dirname,
      },
    },
  },
  {
    // A component's script is TypeScript, compiled as svelte.config.js says, and so is a module of runes
    files: ["**/*.svelte", "**/*.svelte.ts"],
    languageOptions: {
      parserOptions: {
        parser: tseslint.parser,
        svelteConfig,
      },
    },
  },
  {
    // The type checker knows every name a module and a component use, the runes among them, better than eslint does
    files: ["**/*.ts", "**/*.svelte"],
    rules: {
      "no-undef": "off",
    },
  },
  {
    // The configurations are JavaScript no TypeScript program holds
    files: ["*.config.js"],
    ...tseslint.configs.disableTypeChecked,
  },
  ...layerRules,
  {
    files: ["tests/widgets/**"],
    rules: {
      "no-restricted-imports": ["error", { patterns: [TESTS_WIDGET_REACH, PLAINLY_NAMED] }],
    },
  },
  {
    files: ["**/*.svelte"],
    rules: {
      // Svelte's recommended rules refuse markup handed to the page whole, {@html}, so a widget's props reach it as
      // data alone (docs/REQUIREMENTS.md §5.5). What a button does is written on it: there is no form for it to submit
      // by default
      "svelte/button-has-type": "error",
    },
  },
  {
    files: ["src/**/*.ts", "tests/**/*.ts", "plugins/**/*.ts", "src/**/*.svelte", "tests/**/*.svelte"],
    rules: {
      "id-length": ["error", { min: WHOLE_WORD_LETTERS, properties: "never" }],
      "no-restricted-syntax": ["error", ...REFUSED_SYNTAX, ...NO_PAGE_WIDE_ID_LOOKUPS],
      // A handler is one expression here, a body of statements being a helper of its own, and what it hands back is
      // nobody's to read
      "@typescript-eslint/no-confusing-void-expression": ["error", { ignoreArrowShorthand: true }],
      // No number with a meaning in an expression: it is a named constant, with a comment saying what it is
      "@typescript-eslint/no-magic-numbers": ["error", { ignore: [0, 1, -1], ignoreArrayIndexes: true }],
    },
  },
  {
    // The tokens' modules are written by scripts/tokens, whose hook holds them to design/tokens.yaml: a colour there,
    // #rrggbb, names no id, and every other rule holds
    files: ["src/tokens/**"],
    rules: {
      "no-restricted-syntax": ["error", ...REFUSED_SYNTAX],
    },
  },
  {
    // The page takes a widget's props as the release checked them, so a widget's schema reaches the page as a type
    // alone: a value imported from it brings valibot into the browser's chunks (plugins/widgetprops.ts)
    files: ["src/**/*.ts", "tests/**/*.ts", "src/**/*.svelte", "tests/**/*.svelte"],
    ignores: ["tests/plugins/**"],
    rules: {
      "@typescript-eslint/no-restricted-imports": [
        "error",
        {
          patterns: [
            {
              group: ["**/*.props"],
              allowTypeImports: true,
              message: "Import a widget's schema as a type: the page never parses props.",
            },
          ],
        },
      ],
    },
  },
);
