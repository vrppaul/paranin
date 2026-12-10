# The design

paran.in is Pavel Paranin's résumé: one profile served as an SSH app, a web page, markdown, a man page and a PDF
(PRODUCT.md). The web page follows the rules of the web and looks like the terminal app: one mono face on a grid of
cells, block letters, the Catppuccin palettes, one accent. Its readers are hirers; the page has done its job when they
write to him.

The owner approved this design on 2026-11-17, and on 2026-11-22 the blog's, on the page and in the TUI, with the two
faces made one style. Everything here is the target. What holds today is
`design/tokens.yaml`, `web/stylelint.config.js` and the page itself; the page grew into this design part by part,
each part with the tokens and the rules it draws by; `TODO.md` lists the parts still to come.

- A token named here lives in `design/tokens.yaml`, which writes it into `web/src/tokens/tokens.css`; once it is
  there, the file's value is the one that counts, and this document names it without its value.
- A stylesheet names a token, never a value (stylelint, `.claude/rules/page.md`).
- No size is in pixels or another absolute unit, a media query's width neither (stylelint), so the whole page grows
  with the text size its reader set (owner, 2026-11-18): a fixed length is in rem, a space inside a line in cells,
  `ch`. The only pixels are a picture's own, as the favicon's.

## Content

- Write as the profile writes: plain English, short sentences, numbers as figures.
- The site is its author's: where it speaks, it speaks in the first person, "Write to me", as the headline does; a fact
  states itself.
- Sentence case everywhere. Section names, tabs, fact labels and chips are lower case, as the TUI writes them:
  `experience`, `status`. The block-letter titles are capitals because the font has no others.
- A button's words start with a verb and say what happens: "Write to me", "Copy", "Send". A toast says what was
  done, in the past: "Copied ssh paran.in".
- An error says what to fix: "Write the whole address, as name@company.com." Never "Invalid input".
- No small line over a heading, no numbered markers, no emoji, no "→" after a link. An article's paragraphs are
  numbered, as places a reader links to, not as markers, and the numbers are seen only by a reader who goes by them
  (Article).
- Every fact comes from `content/profile.yaml`. A fact or a point that is only a gap still to fill (`[later]`) is left
  out of the web until the author fills it; a gap inside a sentence shows `faint`.
- Dates are months, `MM/YYYY` (`08/2020`), with the machine's `YYYY-MM` in `<time datetime>`. A range joins two with an
  en dash and spaces, `08/2020 – 01/2022`; a role still held ends in `present`. A post and its versions are dated by
  the day, `21 Nov 2026`, with `YYYY-MM-DD` in `<time datetime>`: the day, the month's short name as the page's
  language writes it in a day, its catalogue's `months`, and the year, `21 нояб. 2026` in Russian.
- A post's tag is its word after a `#`, `#payments`, as readers know a tag that gathers posts. What a project is made
  of is no tag: its words as the profile writes them, the parts of a line.
- A heading joins a title and its subtitle with an em dash, `Seznam.cz — Backend Developer`; a line joins its parts
  with a middle dot, `Python · Browser-based code review`; a label ends in a colon where text follows it.
- A skill has no length of time: every face names it alone (owner, 2026-11-30).

## The grid

- Space is counted in rows of 1.5rem (`row`) and cells of 1ch (`cell`): vertical space in rows, horizontal space inside
  a line in cells. The text read sits on the rows, but for an article's words, whose lines are taller, as a
  proportional face reads best (`reading`); every other style's line is its own (Type).
- The page fills the screen up to `content` with `gutter` either side, `gutter_phone` on a phone. Only running prose is
  held to `measure`, an article's to `column`; the layout itself uses the width.

| token | value | for |
| --- | --- | --- |
| `nudge` | `design/tokens.yaml` | an offset inside a row: an underline's distance |
| `row_half` | `design/tokens.yaml` | gaps inside a component |
| `row` | `design/tokens.yaml` | between a heading and what it heads |
| `row_2` | `design/tokens.yaml` | between two entries, the brief's top |
| `row_3` | `design/tokens.yaml` | between the name and the brief's columns |
| `row_4` | `design/tokens.yaml` | between two top-level sections, above the first screen |
| `cell`, `cell_2`, `cell_3` | `design/tokens.yaml` | a gap inside a chip; a control's side padding; a list's indent |
| `content` | `design/tokens.yaml` | the widest the content runs |
| `gutter`, `gutter_phone` | `design/tokens.yaml` | either side of the content, and on a phone |
| `measure` | `design/tokens.yaml` | the longest line of prose |
| `brief`, `brief_mid` | `design/tokens.yaml` | the brief beside the name, from `wide` and from `phone` |
| `lead` | `design/tokens.yaml` | the longest line of the headline |
| `post_lead` | `design/tokens.yaml` | the longest line of a post's lead |
| `when` | `design/tokens.yaml` | an entry's dates column |
| `span_thin` | `design/tokens.yaml` | a role's bar in the phone's career list |
| `dialog` | `design/tokens.yaml` | the widest a window over the page runs, a Dialog's or a Hint's |
| `pick` | `design/tokens.yaml` | the least width of a Pick's window |
| `textarea` | `design/tokens.yaml` | a message field's least height |
| `rail`, `column`, `aside` | `design/tokens.yaml` | a post's Outline, its text and its sources beside it |
| `title_text_measure` | `design/tokens.yaml` | the longest line of a title set in text |
| `code_in_words` | `design/tokens.yaml` | code among an article's words, a share of their size |
| `tab_stop` | `design/tokens.yaml` | how far apart a tab's stops stand in code |
| `group_name`, `group_name_mid`, `tile` | `design/tokens.yaml` | the blog's list: the groups' names, and below `wide`; the least width of a tile |
| `project_text`, `project_side` | `design/tokens.yaml` | a project's page: the shares of its text and of its side, three fifths and two |

## Sizes

Every control is one of the sizes below; the size fixes its height, its padding, the gap inside it and its words. No
other size: a control that seems to need one is the wrong control.

| size | height | either side | gap inside | words | controls |
| --- | --- | --- | --- | --- | --- |
| regular | `control`, two rows | `cell_2` | `cell` | `strong` for an action, `body` for a value | Button, Choice, Command, Field, Radio, Toast |
| compact | `control_compact`, one row | `cell` | `nudge` | `caption` | ThemeSwitch, Tooltip |
| line | a row less two `nudge`, inside the foot line's row | `cell` | `cell` | `caption`; `small` in a post's head and the blog's | the FootLine's chips, the Switch, the series' Pick |
| tick | three cells, `[x]`, on a row | label `cell` away | | `body` | Checkbox |

- Corners `radius` on buttons, chips, fields and dialogs; bars, rules and the current tab are square.
- Controls side by side stand `cell_2` apart, rows of them `row_half` apart.
- A dialog pads `row` and a half above, `row` below, `cell_3` either side.
- A Radio's row is the regular size, a finger's height, the whole row its target (owner, 2026-11-28).

## Colour

- One palette, Catppuccin Latte for light and Macchiato for dark; every colour is a token named for what it does
  (`design/tokens.yaml`), and nothing else is written.
- `background` is the page; `sunk` lies a shade below it (the foot line, a command chip, code); `deep` below that (a
  pressed quiet control). In the TUI the menu over the command line stands on `quiet`, apart from the page and the
  panel.
- `text` for what is read, `muted` for what stands beside it, `faint` for what a reader may pass over. In Latte `muted`
  is subtext1 and `faint` subtext0, one tone darker than the TUI first had them, so each reads at the least contrast
  `design/tokens.yaml` gives it over the grounds it names there, which `scripts/tokens` holds; `faint`, the lower, is
  never the only ink of something a reader needs. Neither stands on `tint`.
- A fact's label is `muted`. `label` blue rings the focus: blue, at its least contrast over the grounds the tokens
  name, in both themes; in an article it numbers the sources too, in the text and beside it.
- `accent` is spent where the eye should go first: the primary button, the cursor, the current role, the near end of
  the name, and a mark beside words that says where to look (the arrow to a newer version, the Outline's heading
  read). In Latte it is a fill, a display colour and such a mark, never small text (2.64:1); where small text takes
  it, as a repository's owner (Repository), Latte gives `accent_text`, its peach a shade darker as `host`'s mauve is,
  reading at 4.5:1 (owner, 2026-11-26).
- `host` is the site's host and the far end of the name. `tint` marks a result worth seeing first, and the way from an
  older version of a post to the newer. `error` and `passed` only for states, always with words. In Latte
  `host` and `error` are Catppuccin's mauve and red a shade darker, so each reads as small text at the 4.5:1 WCAG asks,
  over the grounds `design/tokens.yaml` names.
- Code colours each kind of word in the hue Catppuccin's own style guide gives it, a token for each (`code_keyword`
  to `code_variable`), each reading at 4.5:1 on `sunk`, the code block's ground. In Latte each hue is a shade darker,
  as `host` and `error` are. Numbers stand in teal where the guide has peach, since `accent` is never small text. A
  comment is `muted`, words read at the contrast small text asks; punctuation `faint`. A line a diff adds is green
  and one it takes away red (`code_inserted`, `code_deleted`), the hues of a string and a builtin, which never stand
  beside them in one block (owner, 2026-12-03); a diff's `diff`, `index` and `@@` lines, which say where a change
  stands, are `muted` as a comment is.
- Borders: `quiet` for rules between parts, `muted` for a control's border and for a pane's or a tile's frame, `edge`
  for the corner crosses and for what lies over the page, a tooltip, a toast and a pick's window. A pane or a tile
  that leads nowhere is framed in `quiet` at half its strength (`quiet_half`).
- An approval card keeps a neutral palette of its own, the `card_` colours, outside Catppuccin: white paper and dark
  ink, greys, one green and one red; in the dark theme the paper is a tone darker than the page (owner, 2026-12-03).
- `scrim` fades the page behind a dialog towards its own ground: Latte's and Macchiato's background at 85%.

## Type

- One face (`face`), monospace, ligatures off, set once on the body for every element to inherit, served from the
  site itself (FOUNDATION §5.6), so every reader sees the face the cells are counted in. A second face, iA Writer Duo
  (`reading_face`), sets an article's words alone, its paragraphs, lists and quotes; everything else on a post's page,
  its title, headings, code and notes, stays in `face`. A third, Golos Text (`card_face`), sets an approval card alone,
  in the `card_` styles, at 400, 500 and 600 (owner, 2026-12-03).
- A text style is its size, its line and its weight, set as three properties (`web/stylelint.config.js`).

| style | size / line, rem | weight | for |
| --- | --- | --- | --- |
| `mail`, `mail_phone` | `design/tokens.yaml` | `design/tokens.yaml` | the mail heading the brief, and on a phone |
| `lead`, `lead_phone` | `design/tokens.yaml` | `design/tokens.yaml` | the headline under the name, and on a phone |
| `heading` | `design/tokens.yaml` | `design/tokens.yaml` | an `h2` on a page that is not the résumé |
| `section_title` | `design/tokens.yaml` | `design/tokens.yaml` | a section's title on a project's page, a step over `heading` (owner, 2026-11-26) |
| `body` | `design/tokens.yaml` | `design/tokens.yaml` | everything read; the default |
| `strong` | `design/tokens.yaml` | `design/tokens.yaml` | a role, a company, a project's name, a button's words, a word made strong |
| `small` | `design/tokens.yaml` | `design/tokens.yaml` | the foot line, a field's hint |
| `caption` | `design/tokens.yaml` | `design/tokens.yaml` | the career line's names and years, a chip's word, a tooltip, a source's number where a line cites it; never prose |
| `title_text`, `title_text_phone` | `design/tokens.yaml` | `design/tokens.yaml` | a title set in text: a post's, and a group's on the blog's list; on a phone |
| `title_text_mid` | `design/tokens.yaml` | `design/tokens.yaml` | a group's title on the blog's list below `wide` |
| `reading` | `design/tokens.yaml` | `design/tokens.yaml` | an article's words, in `reading_face`, on a line of its own taller than a row |
| `source` | `design/tokens.yaml` | `design/tokens.yaml` | a source beside an article's text, `caption`'s size on a line short enough to read as one note |
| `card_text` | `design/tokens.yaml` | `design/tokens.yaml` | the words of an approval card, in `card_face`; its amount takes the weight of `card_strong` |
| `card_strong` | `design/tokens.yaml` | `design/tokens.yaml` | the domain an approval card names, and the weight of its amount and its marks |
| `card_mark` | `design/tokens.yaml` | `design/tokens.yaml` | an approval card's signature mark, its checkbox's line and its outcome's |
| `card_note` | `design/tokens.yaml` | `design/tokens.yaml` | the note under an approval card's payee |
| `card_button` | `design/tokens.yaml` | `design/tokens.yaml` | the words of an approval card's buttons and of its outcome |

- The page's one `h1`, a tab's title among them, is block letters; a post's title is its page's `h1` in
  `title_text`, since a sentence in block letters would not fit; another page's `h2` is `heading`; every heading
  below is `strong`, its depth shown by the space before it: `row_2` before a subsection's heading, `row` before an
  entry's. Levels never skip.
- Code is told by its `sunk` ground, since the whole page is one face.
- Weights: 400 for text, 700 for what names (a role, a company, a button) and for a word made strong, wherever it
  stands, 800 only for the mail, its @ left at 400.

## Block letters

- The name and the tabs' titles are drawn in the TUI's block fonts, the same glyphs
  (`design/letters.yaml`, written into `internal/look/fonts.go`), as SVG rectangles: they need no font and shrink to their column, never past it.
- Natural size: `name_cell` a cell for the name, `title_cell` for a title.
- One gradient, `accent` to `host`, left to right. `shape-rendering: crispEdges`, so no seam shows between two
  rectangles. A title set in text, a post's and a group's on the blog's list, takes the same gradient softened, each
  end mixed a fifth towards `text` (`title_soft_start`, `title_soft_end`), so a title of letters reads apart from one
  of blocks.
- The title font's X is drawn on three cells (▀▄▀ over ▄▀▄), in the TUI too: on five it read as )(.
- The cursor after the name is an underscore a letter wide on the letters' foot, in `accent`, and it blinks, as a
  terminal's does: the one thing on the page that moves on its own, and it stops for a reader who asks for less motion.
- The element carries the words as `aria-label`; the drawing is hidden from screen readers.

## Shape, depth and motion

- Lines are `hairline`. No shadows: depth is a shade of ground (`sunk`, `deep`) and a hairline.
- What stands over the page as it scrolls lies on a layer of `design/tokens.yaml`, the layers listed lowest first:
  a live tile over a tile to come beside it on `tile`, so the line the two share is the live one's, what is set into
  a tile to come's edge on `tile_name`, the tile the keyboard is on on `tile_focus`, so nothing beside it cuts its
  ring, and the foot line on `foot`, over them all.
- Nothing moves on its own but the cursor. Colours change under the pointer in `quick`; with reduced motion, at
  once. A toast stays `toast`. A Dialog on a phone rises from the screen's foot as it opens and goes back down as it
  closes, in `sheet`, motion that answers a press (owner, 2026-11-28); with reduced motion, at once.

## States

| state | how it shows |
| --- | --- |
| rest | as its component says |
| hover | a quiet control one shade down (`sunk`); the primary turns `host`; a link's underline turns `accent` and `underline_hover` thick; a field's border `text` |
| pressed | one shade further (`deep`); the primary turns `text` |
| focus | a `focus_width` ring in `label`, as far from what it rings, on every control, by keyboard; in the FootLine, on the screen's foot, inside what it rings, at its edge, and on a part reversed with a band of `background` inside it, so it reads at 3:1 or more there too (owner, 2026-11-25) |
| current, chosen | reversed, `text` ground and `background` words, bold, as the TUI's tab: a mark of form, not of colour alone |
| disabled | `sunk` ground or `quiet` border, `faint` words, `aria-disabled`, and the page says why; a pane or a tile its frame in `quiet_half` and no ground, a shade down being the live ones' hover |
| error | an `error` border and words under the control saying what to fix |
| busy | the words say what is happening ("Sending…") and the control waits |

- A visited link looks as any link.

## Layout

- Below `wide` (80rem) the brief narrows to `brief_mid`.
- Below `phone` (53.75rem) everything is one column, the gutters `gutter_phone`, the foot line wraps, the career line
  becomes a list, a table folds (Table). No page is ever wider than its screen.
- The two widths are the only ones a media query may hold, in rem, since a custom property cannot stand in one;
  stylelint holds them from the first media query on, and refuses any width until then. A media query's rem is the
  reader's text size too, so a reader who sets larger text gets the narrower layout sooner.
- A page shows one tab of its document, as the TUI does: the opening at the page's own address, each tab after it at
  its own. Every page has one `main`, then one `nav`, the foot line; with nothing before the main part, it needs no
  skip link.
- A position worked out from data (the career line) is an SVG attribute: the site's policy refuses inline styles.
- A post's page is one grid from its head to its foot: the Outline, `rail` wide, then the paragraphs' numbers, the
  text at `column`, and the sources, `aside` wide. Below `wide` the Outline gives way; below `phone` one column, the
  text from the head's edge with no paragraphs' numbers, and the sources at the text's end (owner, 2026-12-08).
- The blog's list is a grid of two columns: the groups' names, `group_name` wide, `group_name_mid` below `wide`, and
  the tiles, as many in a row as hold `tile` each. Below `phone` the name stands over its tiles and the tiles take one
  column.
- A project's page is one grid from its head to its foot: the text's column, `project_text`, the main thing, since a
  project without a recording is still its words, `row_3` of air, then the side's, `project_side`, what adds to the
  text (owner, 2026-11-26). Below `phone` one column.
- The experience tab is one grid from its head to its foot: the dates' column, `when`, `cell_3`, the positions',
  `project_text`, `row_3` of air, then the technologies', `project_side`, the shares a project's page has (owner,
  2026-11-26). Below `phone` one column.

## Iconography

- No icon set. The page uses the terminal's glyphs: `[x]` and `(*)` for a checkbox and a radio, ❯ before a command
  (`prompt`), the cursor after the name, ✓ in a toast (`passed`), `-` before a point (`faint`), and before the status
  `●` while he is open to offers (`passed`) or `○` while he is not looking (`muted`; the page hollows the dot, Facts)
  (owner, 2026-11-30). The blog adds `#`
  before a tag (`faint`), `↑` before the way to a newer version (`accent`), `▾` after a pick that opens a window
  (`faint`), `▌` before the Outline's heading read (`accent`), `●` before `live` (`passed`) and `*   *   *` for a
  pause (`faint`).
- Three drawn marks, `box` square, one stroke of 1.5 of its 16 units: two inline SVGs in `currentColor`, the theme
  button's half-filled circle and the dialog's close cross; and the hook before a continued row of code, drawn in the
  middle half of its box, a file the code's stylesheet lays as a mask in `edge`, since a pseudo-element holds no inline
  SVG (owner, 2026-12-04). The first screen's corner crosses are drawn the same way, a `cross`
  square with two hairlines across it, the TUI's + on the page. A mark that needs drawing is drawn as these are, never
  taken from a set.

## Components

### Name

The page's `h1`, only on the first screen: PAVEL over PARANIN in the name font, a blank row between, the gradient across
both lines, the cursor after the last letter. Don't recolour a letter, set the name in plain text beside it, or put
anything over it.

### SectionTitle

A tab's title in the title font, the page's `h1`: Experience and Projects, and a project's name on its page. A
subsection is a `strong` heading.

### Mail

The address as the site writes it: the box in `accent`, @ in `faint` at the body's weight, the host in `host`. It heads
the brief in `mail`; elsewhere the same three colours at `body` size. A `mailto:` link; under the pointer the box and
the host underline, `underline_hover` thick, `nudge` below.

### Repository

Where a project's code lives, written in the Mail's colours (owner, 2026-11-26): the host and the slashes in `faint` at
the body's weight, the owner in `accent` (`accent_text` in Latte, small text there), the project in `host`;
`strong`, at the text's size. A Link, underlined as any link in `muted`, `accent` and `underline_hover` thick under the
pointer (owner, 2026-11-26). It breaks after a slash alone, never at a hyphen.

### Favicon

A square of the name's gradient and nothing more: `accent` at its top-left corner to `host` at its bottom-right, the
way the name reads (owner, 2026-11-25), filling it edge to edge, in the light theme's colours for every reader, since
they stand apart from a light tab and a dark one alike. One picture at every size: as SVG, a PNG of 180px for a phone's
home screen, whose corners the phone rounds, and one of 32px at /favicon.ico. The picture a shared link shows is its
Social card.

### Button

Does one thing its words say, verb first.

- Primary: `accent` fill, `on_accent` words; under the pointer `host`, pressed `text`, each with `background` words.
  At most one a screen: writing to Pavel. It opens the Form.
- Quiet: no fill, a `muted` hairline, `text` words. Everything else.
- Regular size, `strong` words. A link that leaves the page is a link, not a button.

### Command

A command the reader can run: ❯ in `prompt`, the command in `text`, then "copy" in `text` and `small` after a `muted`
rule. `sunk` ground and a `muted` hairline, so it shows on any ground; under the pointer the hairline turns `text` and
the ground `deep`. The whole chip is the button; the command stays selectable text. On copy the word turns to "copied"
in `passed` and a Toast says what was copied; the button is as wide as the wider of the two words, so the chip keeps its
width when the word turns (owner, 2026-12-10). A command longer than its column goes on under itself between its
words, each line after the first two cells in, as a terminal wraps a long line, "copy" in sight at its right; a word
alone wider than the line, an address, breaks inside itself; a command is never cut (owner, 2026-11-26). The
button inside it is what a keyboard reaches, and its focus rings the whole chip; without the script the button is
hidden and the command is words to select, and a copy the browser refuses selects the command.

### Link

The `text` colour, underlined in `muted`; under the pointer the underline turns `accent` and `underline_hover` thick.
Never coloured: the underline says it is a link. No arrow after a link's words. A link to another site opens in a new
tab (owner, 2026-12-01); a mail, a page, a section, a file and a feed open where the reader is. A link that is a whole
box, a tile or a pane, is told by its frame, and underlines its title under the pointer.

### FootLine

One line of tmux's at the foot of every page, after its main part: it sticks to the screen's foot as the page scrolls
under it, and on a page shorter than the screen stands at the screen's foot. `sunk` ground, a `quiet` hairline over
it, one `row` tall as tmux's status line is, `small`, on the content's grid. Every part stands in the line's middle,
as much room above it as below, and the window shown is reversed from the line's top to its foot. A ring on a part of
the line stands inside what it rings, at its edge, so the screen's foot never cuts it (owner, 2026-11-25). A part
wraps whole to a row more where the screen is too narrow for the line; a part of the main part the keyboard reaches
scrolls `row_2` clear of it, `row_4` on a phone, and the line's own parts, always in sight, scroll nothing.

- The sessions, as tmux's: `[paran.in]`, leading to where the site begins, and `[blog]`, leading to the blog's list,
  two cells apart; the one the page belongs to in `host`, the other `muted`.
- The document's tabs as windows, as the TUI numbers its tabs: `1:about`, the number `faint`, the name lower case, a
  cell of air either side. The window shown is reversed and bold, as the TUI's tab, and marked `*`, which a screen
  reader skips: the link is the current page. The blog's windows are `1:posts`, its list, and the post read by its
  slug, `2:own-way-to-pay`.
- Under the pointer a session and a window turn `deep`; nothing in the line has a pressed shade, `deep` being the
  lowest ground.
- At the line's end the ways the site is served, as the line's chips (Sizes): `❯ ssh` and `❯ curl`, ❯ in `prompt`,
  each opening its Hint, reversed and bold while it is open, as the window shown; then the markdown of the tab shown,
  unfiltered, by its file's name, a link, the résumé's on a page that has none (owner, 2026-12-01); then `cv.pdf`,
  the résumé as a PDF, a link, on every page (owner, 2026-11-26). `deep` ground, a `quiet` hairline turning `text`
  under the pointer, `caption` words.
- Then the VimKeys switch and the ThemeSwitch, its Tooltip over it. The Toast stands a row over the line, and the
  CommandLine, open, on the row over it.
- On a phone the sessions and the theme button share the first row, the windows take the rows `row_half` below by their
  names alone, a `nudge` either side, wrapping, and the ways and the VimKeys switch give way to them.

### Hint

A window of tmux's over the foot line, which a way's chip opens: the way's command whole to copy and what it gives.
`ssh` holds the command that opens the page shown over ssh (D26): on a post `ssh blog/<slug>@…` (owner, 2026-12-09), giving "This post in your
terminal." (owner, 2026-11-25); on the blog's lists `ssh blog@…` or `ssh blog/series@…`, giving "The blog in your
terminal." (owner, 2026-11-25); on any other page the site's `ssh …`, giving the résumé as an app. `curl` gives the page
shown, whole, as a manual. The chip in the line reads `❯ ssh` on every page. It stands a `nudge` over the foot line's
hairline, whatever its panel holds, the open command line too, its right edge at the ways' chips', on whatever row
the line wraps them to, so the ThemeSwitch's Tooltip, past the VimKeys switch, shows beside it, never under it; where
the screen leaves it no room there, it starts at the content's left edge. On `sunk` with an `edge` hairline, as all
that lies over the page; it pads as a Dialog does. Its title, the program, bold, and `esc close` in `muted`, turning
`text` under the pointer, are set into its top edge, half above it. Inside, the Command, then what it gives, `small`
in `muted`.

- The browser's own popover: it opens with no script; Esc, a press outside and the other way's chip close it, Esc
  handing the focus back to the chip, and closing it alone, after a Tooltip shown over the line (CommandLine). No
  scrim: nothing is interrupted.
- The keyboard goes from the chip to the copy, then to close.
- A copy closes it, and the Toast says what was copied, as for every copy. A copy the browser refuses leaves it open,
  the command selected.
- On a phone the ways give way to the tabs, and with them the hints.

### VimKeys

`[ ] vim keys` at the foot line's end, before the ThemeSwitch: a checkbox as a terminal writes one, the brackets
`muted`, the tick `x` bold in `text`, then its words; the whole label is the target. Under the pointer it turns `deep`
as a window does; the keyboard's focus rings the label. Ticked, the keys of the CommandLine answer, on every page after
too, and a post shows its paragraphs' numbers (Article); unticked, a page has no keys of its own. The script shows it;
without it, and on a phone, which has no keys, it is gone, and with it the keys, so none answers where the reader
cannot untick them.

### CommandLine

Neovim's command line with no row of its own, as the TUI's: hidden until `:` is typed with the vim keys on, then a row
of the foot line's panel over the line's own, the two one panel, `small`. After the colon what is typed in `text`, the
cursor an underscore in `accent`, as the cursor after the name, which is the field's focus, so no ring; at the right
the keys it names, `tab next` (while a place fits), `↵ go`, `esc cancel`, each key a cap of `caption` words on `deep`
in a `quiet` hairline, `radius`, what it does `muted`.

- The menu of the places that fit what is typed stands over it as soon as the colon is typed and narrows with each
  letter: before a letter the page's tabs but the one shown, then every tab, place of the page's own (The TUI) and
  project's page the letters start, after `:e ` the pages it opens: the projects', `project`, the blog's lists in every
  language, `list`, and on the blog's own pages each post the lists name, `post`, which no other page carries for its
  weight, by the names a terminal reaches them by, as the TUI's `:e`. `:e` opens any name in the blog's folder of any
  language, a post by its number or one no list names among them, by going to its address, where the site answers for
  it. A hairline box in `edge` on `sunk`, as a Tooltip lies over the page, `radius`; each name under where the line
  writes it, a cell of air either side, its kind `muted` in a column of the kinds four cells after the widest name, as
  The TUI names it. The letters typed are bold, underlined in `accent`, which Latte allows as a fill and never as
  small text, on the TUI's menu too.
- Tab and Shift+Tab go round them, writing the one chosen on the line, reversed and bold as the window shown. The menu
  holds as many whole rows as the screen has over the foot line's two, a row of air above, stands a `nudge` clear of
  its hairline, and scrolls in the browser's own thin bar, keeping the one chosen in sight; the page does not move.
- Enter goes where the line says; a command it refuses it names on the line in `error`, as Neovim words it (`E492: Not
  an editor command: x`), until the next key. Esc, Backspace on an empty line and the focus leaving close it.
- `/` opens the same line for a search, as the TUI's: what is typed marks the page's words at once, whatever their
  case, the one the count names on `accent` in `on_accent` words, the others underlined in `accent`,
  `underline_hover` thick, a `nudge` under the letters, as the menu's typed letters are, a phrase a mark or a link
  parts among them but none across two blocks, and brings the page to the first match at or after where it stood,
  `row_2` clear of the panel; the count, `[1/4]`, bold in `text`, stands before `↵ find` and `esc cancel`. Enter
  keeps the search, and the line says `/Python [1/4]` in `text` until the next key; n and N go round the matches,
  from where the page stands once it is scrolled away, saying each; a search that finds nothing says `E486: Pattern
  not found: x` in `error`. Esc while typing puts back the search kept before and the page where it stood; Esc on the
  page puts the search away once nothing stands over it. A search kept marks every page the reader opens after it in
  the browser's tab, as the TUI marks every tab, each match underlined before n or N names one, until Esc on a page
  puts it away; with the vim keys off a page marks none.
- Esc puts away one thing a press, from the top: the line being typed in, then a Tooltip shown, then a Hint or a
  Pick open, then the search kept.

### ThemeSwitch

One quiet button at the end of the foot line: the half-filled circle, no words, a `control_compact` square, no border
and no ground, `muted` turning `text` under the pointer. The page starts in the system's theme; a press turns it to
the other, sets `data-theme` on the root and keeps it for the next visit; a press that lands back on the system's
theme forgets the choice. It is a toggle button named "Dark theme", `aria-pressed` while the page is dark, its name
in a Tooltip over it under the pointer. Without the script it is hidden and the page follows the system.

### Facts

Label and value, two cells apart: the label `muted`, one or two lower-case words as the profile writes them; the value
in `text`, on the label's baseline. On the first screen the status, then the first three the profile lists, its
author's choice (experience, stack, languages): four rows; where he works from stands with the place, not as a fact
(owner, 2026-11-26; the status, owner, 2026-11-30). On a phone a value that is a Command stands under its label across
the whole width.

The status, his availability as a chat's status shows it, is the first fact, labelled `status` and drawn as the
others, no block of its own (owner, 2026-11-30). Open: `● open to offers · a senior backend role, from 03/2027`, the
dot filled in `passed` and only the dot coloured, the rest in `text`, wrapping in the value's column; what he looks
for is the profile's words, the month the profile's. Not looking: `○ not looking right now`, the ring a chat's mark of
away: the dot's letter at its size on its baseline, hollow, outlined `muted` (`status_ring`). The mark is hidden from a
screen reader, as the words say the status without colour. The TUI draws `●` in `passed` or `○` in `muted`, then the
same words, inside 80×24's first screen; the markdown and the manual write the words alone, `status: not looking right
now`. No status in cv.pdf nor in the page's record (owner, 2026-11-30). The words `status`, `open to offers`, `not
looking right now` and `from 03/2027` are the site's, in its catalogue.

### CareerLine

Every role on one line of time, each as long as it lasted: ended roles in `edge`, the current one in `accent`, its name
bold. Names alternate between two rows, so a short role keeps its name; under the line stand only its ends, the first
year and the site's word for the present (`present`). It runs to the day the page is drawn. Below `phone` it becomes a
list, newest first (owner, 2026-12-10): years in a column as wide as the widest, company, and a bar as long as the role
beside the longest.

### Entry

One role: its dates in a column of their own (`when`), then its heading, `strong`, an `h2` on its tab, under the
page's `h1`. Its points. The current role's dates bold in `text`, ended ones `muted`. Points start
with a `faint` dash, at most `measure` wide. Entries are set apart by a `quiet` hairline, never boxed.

### Table

Rows of a few cells: the first cell `strong`, the rest `text`; cells `cell_3` apart, rows set apart by a `quiet`
hairline; numbers line up (`tabular-nums`). No stripes. A table in a post stands as a block on `sunk`, `radius`, padded
`row_half` and `cell_2` as a block of code, its rows set apart by an `edge` hairline, which reads on that ground where
`quiet` does not (owner, 2026-12-03). A post's table may name its columns: it fills the text's
column and wraps its cells, the naming row drawn as the table's first, in `strong`. On a phone a table that names its
columns stands as a table, as on a wide screen, in the `small` style, where its text fits the phone's room, and folds
where it does not (owner, 2026-12-08). The server works it out from the text, as the face is monospace: a column needs
its longest cell where that is no wider than `table_phrase_least`, else the wider of its longest word and that least,
so a phrase wraps into lines of a few words, which the table holds by giving a column of phrases that least as its
width; the columns' needs and the `cell_2` between them sum to at most
`phone_block_room`, the cells of the `small` style a post's block has across on a phone 390 pixels wide; on a
narrower phone a table near that room scrolls inside itself. A table that folds stands each row's cells one under another: the first cell, which names the row, in `strong` with no column name
over it, each other cell under its column's name in `caption` `muted`, a cell left empty with no name over it, rows
set apart by the same hairline, `edge` in a post, and no rule over the first row, the naming row gone (owner,
2026-12-08). A table that names no
columns keeps each cell but the last to one line, so on a narrow screen it scrolls inside itself; on a phone it
folds: each row's last cell stands under the others across its width, and its first cell may wrap, so it fits rather
than scroll. Whatever scrolls inside itself, a table, shows a thin scrollbar.

### Code

In a line, Code on a `sunk` ground; on lines of its own, a block padded `row_half` and `cell_2`, `radius`. A line
wider than the block goes on under itself, never scrolling and never cut: it breaks between its words, a word alone
wider than the row breaks inside itself, and each row after its first stands two tab stops in, a whole number of them
so a tab on any row keeps the editor's stops, and opens with a small hook in `edge` in its first two cells, drawn as
the page's marks are, as the TUI's `↪ ` opens a continued row (owner, 2026-12-04). A path breaks after its slashes
as a diagram's label does, and a comment's mark stays on the row of the word after it. On a phone the spaces that set
a line's trailing comment in a column close up to one, so the comment's words follow the code on its row; every other
column keeps its spaces, and the copy button copies them all (owner, 2026-12-08). A tab's stops are `tab_stop` apart,
as an editor sets them, not the browser's eight cells; the manual writes a tab as the spaces to the same stops.

### Contents and PageHead

- Contents: the pages a page leads to, one a line, `row_half` apart, each a link by its title, then a colon and its
  line in `muted`. No bullets.
- PageHead: a page that is not the résumé, a project's or the blog's opens with its title as the `h1` in the title
  font, its line in `lead` and its lead.

### Highlight

A result worth seeing first in `tint`; a gap still to fill in `faint`, with its brackets. A gap inside a result is in
the result's `text`, told by its brackets alone, since `faint` never stands on `tint`.

### Field, Choice, Checkbox and Radio

- Field: the label above it in `muted`, a real `label`; a hint in `muted`; the box with a `muted` hairline, regular
  size; a message field at least `textarea` tall and growing. An error turns the border `error` and says what to do.
  A placeholder only shows an example.
- Choice: one choice among up to five short ones, as a row of chips, each a radio inside its label, the chosen one
  reversed. A longer list is Radio.
- Checkbox: `[x]` before its label, as a terminal writes it, the brackets `muted`, the x `text` and bold. The input is
  hidden and stays the control; the whole label is the target; the focus ring goes round the brackets.
- Radio: `( )` before each choice, `(*)` before the one chosen, as `dialog(1)`'s radiolist writes it, a row of the
  regular size each, the whole row the target, `deep` under the pointer; the brackets `muted`, the star `text` and
  bold; the input hidden and still the control; the focus ring round the brackets (owner, 2026-11-28).

### FormStates

Busy: the button's words become "Sending…" and it waits; nothing spins. Sent: ✓ in `passed`, then what happened and
where the answer goes. Not sent: `error` words saying why and what to do, with the mail as the way that always works,
standing over the buttons.

### Dialog

A window over the page, as tmux draws a popup: on `sunk` with an `edge` hairline, as the Hint and all that lies over
the page, the title set into its top edge on the left and the close cross into it on the right, both half above the frame. The page behind fades by `scrim`.
A native `dialog`, opened by its button's own command, with no script: focus moves to what it asks first, Esc or the
cross closes it, focus goes back. The cross is named "Close"; its tooltip says Esc does the same. Never opens on its
own. On a wide screen its top stands four rows down and stays there, and it grows downward as questions are answered,
scrolling inside once it is taller than the screen allows (owner, 2026-12-01). On a phone it is a sheet across the screen's foot, the page in sight above it, `row_4` of it, its buttons at its
foot under the thumb, standing over the keyboard (owner, 2026-11-28).

### Form

Writing to Pavel, in a Dialog the primary Button opens, titled `write me` (owner, 2026-11-28). As a program in a terminal asks: the window runs `❯ mail pavel@paran.in`, in the Mail's colours, which says
where the letter goes, then asks one question at a time (owner, 2026-11-28).

- The questions, in order: the mail, where he answers; the name; what it is about, the profile's `contact.about`; the
  salary a year, asked only of `A role`; the message. The mail and the message are required, the rest `optional`, said
  `faint` after the question (owner, 2026-11-28).
- A question asked: `?` in `accent`, the question bold. A line to type stands after `›` in `accent`, the caret in
  `accent`; a choice is Radio; the message a box of `textarea` at least, growing, on `background` in a `quiet` hairline.
- A question answered stays where it was asked as a line, as a letter's header: ✓ in `passed`, its one word `muted` in
  a column, the answer in `text`, cut with `…` to one line; a question skipped `–` and `skipped`, both `faint`. A press
  on the line asks it again; the next press goes back to where the reader had got to.
- The salary: brackets of the profile's `contact.salary`, from `min` to `soft_max` in four equal steps and the one past
  it, `300k+`; under them `in` and the currencies as Radio in a row (owner, 2026-11-28).
- At the window's foot, in one place on every question: the privacy line, `small` in `muted`, "Only I read it. It is
  kept a year." (how a message reaches him is never named, owner 2026-11-28), and after it the privacy page's title,
  `Privacy`, a Link to it in the form's language (owner, 2026-12-06); then the buttons:
  Skip, quiet, on an optional question alone; Next, the primary, which on an optional question waits, its words
  `faint` with no fill, until it is answered, so the two never do one thing; on the last question Next is Send (owner,
  2026-11-28).
- Keys: Enter does what Next does, Ctrl+Enter in the message; Skip has no key, but Enter on an optional question
  unanswered skips it, as Skip does, where the Next button itself still waits (owner, 2026-12-01). Under the message, on
  a screen with keys, `ctrl ↵ send` as the CommandLine names its keys.
- A wrong answer is said when its question is passed, never while it is typed: a mail that is no address, and a salary's
  bracket with no currency, which is never preselected. The words go as soon as the reader changes the answer; the host
  still checks everything at send. A refused answer gives the keys to the field the problem names: a salary refused
  for its currency, the currency's first radio (owner, 2026-12-01).
- A typo hint: on Next, a mail whose domain is a letter or two from a common mail domain, and is not one itself, keeps
  its question asked and shows under the line, `small` in `muted`, where a problem stands, "Did you mean ", a button
  holding the whole corrected address, underlined as a Link, and "? Press Next again if the email is correct." A press
  on the address, or Enter, puts it in the answer and the hint goes; typing takes it away; Next again on the mail
  unchanged passes it as typed, so the hint never blocks, and the host never refuses a letter for it. The TUI shows the
  same line, Tab or Enter on the address taking it (owner, 2026-12-01).
- Focus: on a line typed the rule under it turns `accent` and `underline_hover` thick, two hairlines, and on the message
  its frame turns `accent`, two hairlines thick; no ring, and nothing below moves. Radio, Checkbox and the buttons keep
  their ring (owner, 2026-12-01).
- Without the script every question stands at once over one Send, a line typed shown by a `quiet` rule under it,
  `error` where it is wrong; the salary still shows only once `A role` is chosen.
- Sent: every question as its line, then FormStates' Sent, and Close.
- A bot's letter never reaches Pavel (owner, 2026-12-09): one sent sooner after its reader's visit began than a person
  writes one, 2.4 seconds, four presses on the contact page's form at the quickest, or one that fills the field no
  reader sees. Its sender sees what the sender of a letter delivered sees, Sent or the problems, so a bot learns
  nothing; the site records it as withheld, by why, and keeps its words nowhere. The time since the visit began stands
  for the form's steps, which the page asks in the browser alone: a letter in the TUI comes only through them, and a
  post straight from a bot comes in a second. The page's script says how long the form's page has been open and
  whether the form came back filled, which the site believes over the visit, so a tab restored after a while, or
  reloaded with what was typed kept, is no bot's. A reader behind a VPN, back after a gap, or not counted on the web is
  never judged a bot's for that alone. Left: a reader with no script whose tab comes back with the contact page's
  answers kept and who sends within 2.4 seconds is judged a bot's.

### Tooltip and Toast

- Tooltip: a word or two about a control, on hover and on focus, two `nudge` over it; `sunk` ground, an `edge`
  hairline, `caption`; never the only place something is said. Esc hides it, in its turn (CommandLine), until
  its control is left.
- Toast: ✓ in `passed`, then what was done, in the past tense, a row over the FootLine for `toast`; regular size,
  `sunk` ground and an `edge` hairline, as the Tooltip's. Its words stand `row_half` from its top and foot, a line or
  several, and wrap at their spaces alone, so a long command breaks between its words, never at a hyphen; the ✓
  stands by their first line, as a mark beside words does. Errors are not toasts: they stand where they happened.

### Frame and Section

- Four crosses mark the first screen's corners, `cross` in `edge`, half a gutter outside the content and `row_2` in
  from its top and foot: only there and round a post's head, which stands as a first screen, and not on a phone, whose
  gutter leaves them no room.
- A tab of the résumé stands as a section: its title in block letters, the page's `h1`, on a row of its own over what
  the tab holds, as ExperienceHead and ProjectList draw it (owner, 2026-11-27); `row_2` of air above and below it,
  `row` on a phone. Its blocks stand a row apart, a subsection two.

### Tag

`#` in `faint`, then the word in `muted`, `small`; tags stand `cell_2` apart and wrap whole. On the blog a tag is a
link that filters the list, told by its hash, not an underline: under the pointer its ground goes `sunk` a `nudge`
past its word and the word turns `text`; the tag the list is filtered by is reversed and bold, its hash too, and leads
back to the list, which a screen reader hears it named as; under the pointer it takes the Link's underline, `accent`
and `underline_hover` thick (owner, 2026-12-01). A post the lists name nowhere, a draft or
one unlisted, keeps its tags as words. On a tile the tags are words of the tile, `caption`, all `faint`. Only posts
have tags.

### Switch

A few addresses of one thing, a post's language or how the list groups its posts: their words in one row of `quiet`
hairline, line size, `radius`, a hairline between each two, the one shown reversed and bold as the window shown; under
the pointer `deep`. They are links, since each leads to an address. A language goes by its tag, `en` and `ru` (owner,
2026-11-24); a post read in one language alone shows none. The TUI and the text faces write the languages as a line by
their tags, `en · ru`, the one read bold and each other a link.

### Pick

A word that opens a window over the page, as the Hint's chip does: a post's versions, its series' parts.

- The version: its date bold in `muted`, underlined in `edge`, then `▾` in `faint`; under the pointer `text`,
  underlined in `accent`; reversed while its window is open, as the series' chip. Its window is titled `versions`, a
  row a version's date, newest first, its state `current` or, for an older one read, `reading`, in `muted`; a post of
  one version lists that one. The window opens under the whole fact, so an older version's way to the newer stays in
  sight.
- The series: the FootLine's chip, its name, then `1 of 11` in `muted` and `▾` in `faint`; reversed while its window
  is open, as a way's chip. In the Panes' heading, which names the series already, it says what it opens, `all 11
  parts`. The chip stays on one line: a name longer than its room is cut with an ellipsis, `1 of 11` and `▾` never;
  the whole name stands in the window it opens, and a screen reader reads it whole (owner, 2026-11-25).
- The window stands as the Hint does, on `sunk` in an `edge` hairline, `radius`, `small`, its title bold and `esc
  close` set into its top edge. A row a line: a part's number `faint` and its title, or a version's date; its state
  at the right (`reading`, `current`, `next`, `soon`). The row read is reversed and bold; a part out is a
  link, `deep` under the pointer; the next part bold; a part to come `muted`, no link. On a phone the window stands
  across the screen over the foot line.

### PostHead

A post's first screen, as the résumé's. Left, over the Outline and the text, its title (`title_text` in `title_soft`,
a few words a line, balanced) and its lead, `post_lead` at most. Right, in the sources' column, its Facts `row_half`
apart: version (the Pick), series (the Pick), language (the Switch, `en · ru`), tags (Tags). An older version says
under its date that a newer stands: `↑` in `accent`, then `newer: 21 Nov 2026` bold in `text`, on `tint`, line size,
`radius`, the whole a link, `tint_strong` under the pointer; the tint grows with words longer than its line. A translation older
than its original says so under its date in the same form, a version's note as the way to the newer is, `↑` then the
site's words, `older than the original`, the whole a link to the original: the plainest form the tokens give
(owner, 2026-12-01); the text faces write it as they write the way to the newer. On a phone one
column, the facts under the lead, a `quiet` hairline under the head. A draft, which its author alone reads under
`paranin serve --drafts`, gives the word `draft` as its version, a fact's value like any other, where a post out gives
its day; the TUI and the text faces write it there too. A post dated later, which its author alone reads until it
comes out, gives its date as a post out does. It is the plainest mark the tokens give (owner, 2026-12-01).

### Outline

A post's headings of its top level in `rail`, `small`, standing in sight as the article scrolls, from its head on:
each `muted`, a link with no underline, `text` under the pointer; the heading read bold in `text`, `▌` in `accent`
hanging before it. Gone below `wide`; the `:` menu holds the headings too. The heading read is the one whose section
holds the place last gone to, by a link or the menu, while that place stands between the screen's top and
`reading_line`, or anywhere on the screen at the page's end; else, at the page's end, the last; else the last whose
top has passed `reading_line`; none before the first has.

### Article

A post's body, in the text's column.

- Its words in `reading`; each paragraph numbered in the margin, `caption` in `faint`, the number a link to the
  paragraph, under the pointer `text`, underlined in `accent`. The number is seen with the vim keys on. Without them
  it keeps its column and is seen only while the pointer is on its paragraph or on it, the keyboard is on it, or the
  address names its paragraph; it comes and goes in `quick`. On a phone no number is shown, whatever names its
  paragraph, and the address still reaches the paragraph (owner, 2026-12-08). Headings: `h2` in `heading` a row below
  the block before it, `h3` in `strong` half a row below, since an article's blocks already stand a row apart. Code
  among the words stands at `code_in_words` of their size. A term where the post defines it is written as a Highlight
  and drawn in bold (owner, 2026-12-04).
- A source: its number raised after the word, `caption` in `label`, no link; beside the text, at the line that first
  cites it, under a `quiet` hairline, its number in `label` and its words `source` in `muted`. On a phone none stands
  beside the text: the sources stand at its end, each once, under a `quiet` hairline, `small`.
- A quote: a bar of `edge`, `underline_hover` wide, at its left; who said it under it, `small` in `muted`. A quote that
  folds shows its first part, then a line, `small` in `muted`, ▸ in `faint` before it, that opens the whole quote, ▾
  once open, no script; under the pointer the line turns `text`, underlined in `accent`. Open, the whole stands where
  the shown part stood, the words of the part it showed on `tint`, as a Highlight is (owner, 2026-12-03). What the
  quote shows again after its fold, who said it, stays under the line shut and open.
- A pause, a thematic break: three stars as a book sets them, `*   *   *`, in `faint` in the page's face, in the
  middle of the text's column, a row of air above and below on top of the row its block before keeps; no paragraph's
  number.
- Points as the résumé's, a `faint` dash hanging in the margin; a list in order, its numbers `faint` in the dash's
  place, standing to their right edge. An item that opens with a block, a picture, code, a quote, a table or a list,
  hangs its mark beside that block's top, as the TUI stands it on the block's first line.
- Code: in a line, Code; on lines of its own, Code's block in `small`, its language in `faint` and `copy` in `muted`
  at its top right, under the pointer `text` underlined in `accent`, copying as a Command does, as wide before a copy
  as after; the page copies by the button alone, so a reader selects the lines. Each kind of word in its colour
  (Colour): a keyword mauve, a
  string green, a number or a constant teal, a function's name and a YAML key blue, a type yellow, a builtin red, an
  operator sky, a shell's variable maroon, a line a diff adds green and one it takes away red, a comment `muted`,
  punctuation `faint`, every other word `text`. Code in a language the site does not colour, or in none, stands in
  `text`.
- A picture: a block of its own in the text's column, as wide as its file and never wider than the column, its shape
  kept and its room held before it comes; its caption under it, half a row below, `small` in `muted`. A press or a tap
  on it, the cursor over it `zoom-in`, opens it as the picture alone on the page faded by `scrim`, over the page
  (owner, 2026-12-09): no hint, frame, caption, status line or visible close button. Esc, and a press or a tap anywhere,
  close it; a screen reader names the close. On a wide screen it is as large as fits the screen and never above its
  file's pixels at the scale the shot is taken at, twice a CSS pixel; on a phone, where fitting would leave it as small
  as in the text, it keeps that size, half the file's pixels, and scrolls sideways inside the view; pinch zoom is the
  browser's own.
- A diagram: an SVG in `face` at `small`, on the grid of cells its layout gives for the text's column, its labels and
  names wrapped to fit it, by words and a path after its slashes, never a word broken, sized in ems so it grows with
  the reader's text. The
  participants as boxes on its first rows, as many as their longest name has lines, their names bold and their lines
  centred in the boxes' rows, each box on `background` in a `hairline` of `edge`, `radius`; the one that is ours in
  `accent`, `underline_hover` thick. The participants a box holds stand in a frame round their boxes (owner,
  2026-12-04): a `hairline` of `edge`, `radius`, no fill, from a row above them to a row under them, never down the
  messages; its name `small` in `muted` set into its top edge at the left, never wrapped, the frame as wide as the name
  needs (owner, 2026-12-05). A lifeline in `quiet` from each box down to the foot. A row of air under the boxes, then
  each message on a row for each line of its label, its arrow along the foot of the last, then a row of air, so a
  label reads with the arrow under it (owner, 2026-12-08): its label `small` in `text`, two cells past the lesser of
  its lifelines, its arrow a `hairline` of `edge` from the sender's lifeline to the receiver's, with an open head of
  two strokes as the site's marks are drawn; a message to itself a loop a row tall out of its lifeline and back. A name
  or a label is centred on its row as a line of text is, its baseline set from the face's own measure, a name in the
  middle of its box (owner, 2026-12-08). A message
  new in this picture: its line and head in `accent`, its label in `accent_text`; a refusal, new or not, its line, head
  and label in `error` (owner, 2026-12-04). The whole on `sunk`, `radius`, padded
  `row_half` and `cell_2` as a block of code, as wide as it is, no bar and no words over it; its caption under it as a
  picture's. A diagram stands across the text's and the sources' columns above a phone, as wide as it is, so the room
  it is laid out for, the column at its full width, is there while the grid squeezes the column (owner, 2026-12-04).
  Wherever it is wider than its room it shrinks to fit, its strokes kept a `hairline`, down to three quarters of its
  size, its text then 10.5 pixels at the browser's default, about the least a phone reads unzoomed; past that it
  scrolls inside itself (not approved). Where its room is narrower than the column's room at three quarters, as on a
  phone, it stands laid out again for a phone's column, `phone_block_room` cells, wrapped as that asks; the page then
  carries both layouts (not approved). A screen reader hears it once, by its alt text (owner, 2026-12-03).
- A chart: drawn as a diagram is, on the same ground, its boxes, names, labels and arrows in the diagram's look, a
  part that is ours in `accent`, no lifelines (owner, 2026-12-04): its parts in a row, each step's arrow from a box's right
  edge to the next box's left with its label over it, a loop under its box with its label beside it, the return from
  the last box's bottom to the first's under them all with its label under it; where the row does not fit the column
  even wrapped, the parts one under another, each arrow down with its label at its right, a loop out of the box's
  right side, the return up the left.
- A card: the approval card a human sees before an agent's payment, a figure with a look of its own, not the
  site's, at the owner's word (owner, 2026-12-03): a slip in `card_face` on `card_paper`, a `hairline` of `card_line`,
  `card_corner`, `card_width` wide at every width of the screen and never wider than the column, no phone variant;
  its palette is the `card_` colours, white paper and dark ink, one green and one red, in the dark theme the paper a tone
  darker than the page. The head: the domain `card_strong`, at its right the signature's mark, `card_mark`, ✓ in
  `card_ok` then its words, ✗ in `card_bad` then its words, or the words alone in `card_grey` where the domain signs
  nothing. Under the signature's mark, at the right, a second mark of the same size where the card names the payee's
  place in the registry of trusted payees: a shield with a check in `card_ok` then "in the registry", or a shield with
  a cross in `card_bad` then "not in the registry", the shield `card_shield` square (owner, 2026-12-05); the two marks
  stand `card_note_gap` apart. Under a hairline the rows: the item at the left and the amount at the right in
  `card_text` at the strong weight, the payee's label `card_grey` and never wrapping, the payee at the right with its
  note under it, `card_note` in `card_grey`; long words wrap inside themselves. Under a hairline the checkbox where the card has one, a drawn square, ticked
  filled with `card_ink` and a check in `card_paper`, its words `card_mark`. Under a last hairline the foot: the
  buttons in the author's order, `card_button_height` tall, `card_button_corner`, declining outlined in `card_border`,
  confirming filled in `card_primary`, one alone as wide as the card; or what a human did, ✓ or ✗ then its word, the
  time at the right in `card_grey`; or nothing. A card that is read is words, not controls, and its words are its
  text: no alt text is written beside them. Its caption under it as a picture's. The states are a signature that
  holds, a signature that fails, a domain that signs nothing, a payee seen before, a tick ticked, one button, a
  payment let go and a payment stopped.
- A comparison: one panel, never a figure and a table apart (owner, 2026-12-03): on `sunk`, `radius`, padded `row_half`
  and `cell_2` as a block of code, in `small`, across the text's and the sources' columns above a phone, as a diagram
  (owner, 2026-12-04). Two
  columns with a `hairline` of `edge` between them the panel's whole length: the variants' titles `strong` on the
  first row, their diagrams drawn as a diagram's on the second, each laid out for half the room, the labels of the two
  wrapped together on one grid, then for each criterion its name across both columns, `caption` in `muted`, over a
  `hairline` of `edge`, and the cells of the variants under it. On a phone the columns stack: the first variant's
  title, its diagram and its criteria, each a name in `caption` `muted` over its value under an `edge` hairline, then
  an `edge` hairline and the second variant's the same. Its words are its text: no alt text is written beside them,
  and its diagrams are hidden from a screen reader, which reads the titles and cells; its caption under it as a
  picture's.
- A widget: a window as tmux draws a popup, a `muted` hairline on the page's ground, `radius`; its name bold, `small`,
  set into its top edge at the left, `● live` at the right, the dot in `passed`, the word `muted`; live inside. A pick
  among a few is a Choice; an answer stands on `sunk`, its verdict in a state's colour, always with its words. Where
  nothing runs, its alt text and a link to it.

### Panes

A post's foot, after a `quiet` hairline: a heading in `strong` saying where the panes lead, `Other parts of stint` with
the series' Pick, or `Other posts` with a link to the list; then two panes as tmux splits a window.

- Each pane square, framed in a `muted` hairline, the two sharing the line between them; the whole pane is the link,
  `sunk` under the pointer, its title's underline then `accent` and `underline_hover` thick; the keyboard's ring parts
  where the name is set in, as the frame does.
- Its name set into its top edge, bold, `small`: `part 4`, `older`. Its title bold, underlined in `muted`; the side
  after's title, the next part's or the newer post's, in `heading`. Its lead `small` in `muted`; beside other posts, a
  post's date `caption` in `faint` at the pane's foot, since the blog orders them by date.
- A part to come, a title its series names under `to_come`: its title `muted`, `soon` after it, no link. A side with
  none: framed in `quiet_half`, its name and its words `faint`, `none: this is the first part`.
- Under them where the post is discussed: `discuss` in `muted`, then the links.
- On a phone one pane under the other, the next first, the empty side last.

### BlogHead, Group and Tile

- BlogHead: BLOG in the title font, the gradient across it, in the names' column; beside it the blog's line in `lead`, and under it `by` in
  `muted`, the Switch of `years` and `series`, and the Tags, each a filter of the list. On a phone the tags take a row
  of their own. On a filtered list the Switch shows `years`, the grouping it filters. A filtered list's page is called
  `blog — posts tagged go`.
- Group: its name in `title_text_mid` (`title_text` from `wide`), `title_soft`, staying in sight at the top while its
  own tiles scroll, but on a phone, where it stands over them; under it what it
  holds, `small` in `muted`: `6 posts`, or a series' line and `6 of 11 out`. By year, newest first, at `/blog`;
  by series at `/blog/series`, the posts in no series last, as `other posts`.
- Tile: a post as a pane, square, framed in a `muted` hairline, the tiles sharing their lines, no gap. Its date set
  into its top edge, `small` in `muted`, or in a series' group its part, bold in `text`, then the date. Its title bold,
  balanced; its lead `small` in `muted`. At its foot, apart from the post, where it stands: its series where the
  group does not say it, `part 6 · stint`, the part bold in `text`, the dot `faint`, the name `text`, a long name
  wrapping, the name a Link to the series' group on the list by series, standing over the tile's; then its Tags, or on
  a project's page the releases it covers in their place (ProjectEnd). The
  whole tile is the link, its title's, which holds its date set into the edge, stretched over it, `sunk` under the pointer, its title underlined in `accent`; the keyboard's
  ring parts where the date is set in, as the frame does. A
  part to come: framed in `quiet_half`, its date and title `faint`, not bold, no link.

### LatestPosts

The blog under the résumé's first screen, a hint of it, not a part of the résumé (owner, 2026-11-26).

- At the left `blog`, bold in `heading`, and under it `all posts`, a Link to the list, in the text's size.
- Right after them the row to the page's right edge in three equal places, each holding one of the three latest
  posts as a small Tile, newest first; fewer posts stand in the first places, as wide. The Tiles' top edge stands level
  with the top of `blog`'s letters.
- A small Tile: its date set into its top edge, as a Tile's; its title alone, bold, at its left and in its middle
  height, a row clear above it, from the line its date is set into, and a row below (owner, 2026-12-10); on one line,
  cut with `…` where it runs longer, so every Tile stays one height.
  No lead, no series, no tags. The whole Tile is the link to its post, as a Tile's.
- With no post out, no LatestPosts.
- On a phone `blog` and `all posts` stand over the Tiles, which take the width one under another.

### ProjectHead

A project's first screen, on its page's grid (Layout), the four crosses at its corners (owner, 2026-11-26).

- Its name in the title font, the page's `h1`, on a row of its own, no wider than the text's column; nothing stands
  beside it.
- Under it, level with each other: in the text's column the tagline in `lead` and the description in `muted`, held to
  `measure`; in the side's, first what gets the project, the Repository and its install line as a Command, a word on
  installing with its own Command under it where the profile gives one; then, under a `quiet` rule, what tells about
  it as Facts: `stack`, its words joined by ` · `, each whole; `release`, `latest`, a Link to its newest release,
  and `changelog`, a Link to its history, no number, which would go stale; `licence`, a word.
- `row_4` from its last line to the first section's title.
- On a phone one column: the name, the tagline and description, then the side's two groups.

### ProjectSection and Side

The body of a project's page, its sections in two groups (owner, 2026-11-26).

- A section: its title in `section_title` on a row of its own across the whole width, a Link to the section itself;
  a row under it, its words in the text's column, `reading`, held to `column`: paragraphs, and points as the résumé's;
  beside them, in the side's column, what adds to the section, its top level with their first line, held in sight
  while they scroll past, until the section ends. A section with nothing to add leaves the side empty.
- First the story: what the project does, each with its Clip where it has one, then the author's own section, why he
  built it, which stands only where he has written it. Then, under a `quiet` rule across the grid, the details a user
  looks up, their titles in `heading`; where a project has none, no rule.
- What the side holds: a Clip; Links, one a line, `row_half` apart, each a link by its name, then a colon and its line
  in `muted`, as Contents. The posts about the project stand at its end (ProjectEnd).
- Clip: a recording of the project at work, which the site never hosts: its still, a frame of the recording, the site's
  own small image, framed in a `quiet` hairline, a Link to the project's README on GitHub, where the recording plays at
  its top; under it `▶ watch on GitHub` bold, ▶ in `accent`, then what it shows, `small` in `muted`; no length. The
  still and the words open the README in a new tab, as every link to another site does; the keyboard reaches the
  words (owner, 2026-12-01).
- On a phone one column: a section's title, its words, then its side.

### ProjectEnd

Where a project's reader goes next, under a `quiet` rule, on the page's grid (owner, 2026-11-26). In the text's column
first each series of the blog about the project, the series' file naming it: its title in `strong` and `all 3 parts in
the blog`, a Link to its group on the list by series, then its parts out as the blog's Tiles, newest first, each its
part and its day set into its top edge, its title and its lead, and at its foot the releases of the project it covers,
the first and the last joined as a range, `1.9.0 – 1.9.1`, in `muted`; no tags, no part to come; with no series about
the project, none of it (owner, 2026-12-09). Then, `row_2` under the tiles, `Other projects` in `strong` and `all
projects`, a Link to the projects' tab, then each other project with a page of its own as a pane of Panes: its name,
its tagline `small` in `muted`, its stack `caption` in `faint` at its foot. In the side's column the Mail in `mail`,
level with the first heading, and under it the primary Button, "Write to me". On a phone the series' tiles one under
another, the panes, then the Mail and the Button.

### ExperienceHead

The experience tab's first screen, on its page's grid (owner, 2026-11-26). Its title in block letters on a row of its
own; under it, in the dates' and the positions' columns, the one line the author wants a reader to keep, in `lead`,
held to `measure`; in the technologies' column, level with it, what he puts forward: each technology bold in `lead`,
one a line, its name alone (owner, 2026-11-30). No rule under it: the first Position follows.
On a phone the line, then the technologies on one line joined by ` · `, wrapping between two names, each name bold and
still a link (owner, 2026-12-08).

### Position

A role on the experience tab as a row of its page's grid, each row set apart by a `quiet` hairline (owner,
2026-11-26).

- In the dates' column, `when` wide, its dates as an Entry's, the current role's bold in `text`.
- In the positions' column the company in `heading`, the title under it in `muted`, then its points as an Entry's. No
  place: every role stands where the first screen says he lives.
- In the technologies' column, its top level with the company, what the role worked with, in `lead`: one line of names
  joined by commas, `Python, FastAPI, asyncio`, breaking only between two names, each name whole and the comma outside
  its link (owner, 2026-11-30). Where the profile names none the column stays empty, on every face (owner,
  2026-11-30).
- Where the author wrote the role's long description, a line under the points in the points' own grid: `+` bold in
  `accent` where a point has its dash, then `read more about my Kiwi.com experience`, bold, underlined as a Link, its
  underline `accent` under the pointer. Pressed, the `+` turns `−`, the words `hide`, and the description stands under
  it, its paragraphs in `reading`, held to `column`, a row apart, from the points' text. It opens and closes without
  the script and from the keyboard.
- A technology, in a role or in the head, is a link that filters the roles by it: the roles that name it stay, the
  rest turn `edge`, the technology `accent` wherever it stands, and the page's address names it, so a link sent opens
  filtered; `show all roles` beside the head's technologies takes the filter off. Under the pointer a technology turns
  `accent` wherever the page names it.
- The CareerLine on its side: down the page's gutter, beside each role's row and as tall as it, a bar as thick as the
  line's, `edge`, the current role's `accent`, the bars of the roles meeting as one.
- On a phone one column, the career line not drawn: the current role's dates are `accent_text`, bold. A role's head is
  one block with no gap: the company in `heading` with the body's line height, the title under it in `muted`, the dates
  under that in `muted`. Then, each `row_half` under what stands above, the points, the description's line, and the
  technologies the role worked with, in `small` in `muted`, joined by commas, each still a link. A role has `row_half`
  of air above and below, the hairline between roles kept (owner, 2026-12-08).

### ExperienceEnd

Under the Positions, three rows of one form on the same grid, each under a `quiet` hairline: its name bold in
`heading` in the dates' column, the way to more under it, its parts across the others (owner, 2026-11-26).

- `contact`: the Mail in `mail` in the positions' column, `cv.pdf · GitHub · LinkedIn` under it; the primary Button,
  "Write to me", in the technologies' column, level with the Mail.
- `projects` and `all projects`: three projects across both columns as panes of Panes, each its name, its line `small`
  in `muted`, its stack `caption` in `faint` at its foot, each name whole; the whole pane its link where the project has
  a page of its own.
- `blog` and `all posts`: the line the author gives it, in `muted`, then the latest posts as the blog's list draws its
  Tiles, whole.
- On a phone each row's name over its parts.

### ProjectList

The projects tab, its projects in the three levels the profile gives each, featured, auxiliary and told in words alone,
with no name over a level: size and weight tell them apart (owner, 2026-11-27).

- Its title in block letters on a row of its own, as Experience's; under it the line the author gives his projects, in
  `lead`, held to `measure`.
- Featured: a detailed tile each, three across the page's width, sharing their lines as the blog's tiles do, nothing
  set into their edge: the name in `heading`, bold, underlined as a Link; its line, bold; its description whole, in
  `text`; at its foot what it is made of, its language first and once, each name whole, joined by ` · `, in `muted`.
  The whole tile leads to the project's page.
- Auxiliary: a small tile each, a row under the featured ones, half a featured tile wide so their edges meet: its name
  bold and its line, both `small`. The whole tile leads to its repository.
- Told in words: under a `quiet` rule, no frame and no link: its name bold, its line in `text`, its description in
  `muted`, held to `measure`.
- On a phone the featured tiles one under another, the auxiliary two across, the told ones one under another.

## Pages

- The first screen: left, the greeting, the Name and the headline in `lead`, the words naming his two kinds of work
  each a Link to the tab that holds them, `backend services` to experience and `tools` to projects; right, `brief`
  wide, the Mail, the role, the place with where he works from, `Based in Prague · remote worldwide`, the Facts, the
  primary button and the Command, then cv.pdf, GitHub and LinkedIn. Below, the CareerLine across the whole width; the
  four crosses at the corners. Under it LatestPosts, and no section more: the rest of the résumé is its tabs, each a
  page of its own (owner, 2026-11-26).
- The résumé's tabs: `about`, the first screen; `experience`; `projects` (owner, 2026-11-26). What a skills tab and a
  contact tab held stands on these: the technologies beside each role, the ways to reach him on the first screen and
  at the experience's end.
- Experience: the ExperienceHead, its Positions, newest first, and the ExperienceEnd (owner, 2026-11-26).
- Projects: the ProjectList (owner, 2026-11-27).
- The address of no page (owner, 2026-11-27): its status in block letters, in English as HTTP writes it; under it, in
  `lead`, the site's line saying what to fix, "Check the address, or start from paran.in.", the host a link to the
  start; then a block as Neovim answers an `:e` of a file it cannot find, on `sunk` in a `muted` hairline, `radius`,
  held to `measure`: `:e` in `muted` and the path asked for, its query left out, in `text`, and under it `E447: Can't
  find file "<path>" in path` in `error`, `small`. Nothing in it answers a key. The foot line in the words of the
  language whose folder the address opens with, as on every page, with no windows; no apology and no joke.
- The blog's list: the BlogHead, then its Groups of Tiles; a tag filters it, the filter reversed in the head.
- A post: the PostHead, the Outline beside the Article, the Panes; an older version the same, its head saying a newer
  stands.
- A project: one page, no tabs, so the foot line shows one window (owner, 2026-11-26): the ProjectHead, its
  ProjectSections, the story and then the details, and the ProjectEnd.
- `/contact`: where a send without the script lands, and an address of its own (owner, 2026-11-28): WRITE ME in block
  letters, the page's `h1`; under it in `lead` "Write to me here, or at pavel@paran.in.", the mail a link (owner,
  2026-11-28); then the Form's questions at once, held to `measure`, with no `❯ mail` line, which the lead says
  already. Sent, it shows the letter as its lines, where the answer goes, and a Link back to the page the reader wrote
  from, or to paran.in where the site cannot tell it, the simplest way (owner, 2026-11-28). The foot line with one
  window, `1:write me`, as a project's page; the text faces give it one line, "Write to me at pavel@paran.in.";
  search engines index it, with a description of its own; its card is the résumé's (owner, 2026-11-28).
- `/privacy`: the privacy notice, drawn as a post's Article with no facts and no Panes; the foot line with one window,
  as a project's page; search engines do not index it (owner, 2026-12-06).

## Social cards

Each page's `og:image`, as the owner picked it from a storyboard (owner, 2026-11-25): 1200×630, Macchiato alone,
drawn by Typst (ADR-0005). A card is read on a phone in a feed, 500px wide, so it holds only what reads there: every
word at least 42px, 17.5px on the phone, and nothing in the outer 40px, which a feed may crop. Its rem is 28px, the
page's 16px grown by 1.75.

- Two looks, so the résumé and the blog read as two sides of the site:
  - **The résumé's side**, the résumé, a project and the blog's list: a title in the name's block letters, the
    gradient across it, and the line under it. The résumé's title is the name on two lines as the profile breaks it,
    the cursor an underscore after it as on the page; a project's its name, on one line where it fits, else broken
    after one hyphen onto two lines, where the wider of the two is narrowest; the résumé's name and a project's both
    in cells of 22px, smaller only where a line would not fit; the list's BLOG in cells of 40px. A name the block
    letters cannot draw stands in words, as a post's title (owner, 2026-11-25). The line under it, in `text`: the role, a
    project's tagline, none where it has none, the blog's line.
  - **A post**: a header, BLOG in `faint` block letters at its left, cells of 11px, and the day the post came out ·
    its series in `muted` at its right, the dot `faint`, each centred on the header's height by its ink, and a
    `quiet` hairline under it, 132px down, across the whole card. Under it the title in `title_soft`: 103.6px where
    it stands whole on one line, else 89.6px on two lines at most; the lead under it in `text`, two lines under a
    title of one line, one under a title of two.
- BLOG, the cards' mark, is the blog's name in the site's own language, in block letters on every language's card,
  since they draw no Cyrillic (owner, 2026-11-25); a mark they cannot draw is refused as the card is drawn.
- One set of spaces and sizes on every card: 64px over the title, from the card's top or from the header's rule; one
  gap, 37.8px, between the title and its line; every word but a title at 42px; the way in, the command that reaches
  the page over ssh, `ssh paran.in` on the résumé and a project, the user the session opens a page of the blog for
  on the blog's, `ssh blog@paran.in` on the list and `ssh blog/1@paran.in` on a post by its number, which a reader types from an image and a slug would run past the card's edge (D26), as the page's Command
  chip, ❯ in `prompt` and the command in `text` on `sunk` in a `muted` hairline with the `radius`, 36.96px of room
  at its sides and 23.1px over and under its words, 506px down; all of it from the left margin, 100.8px in.
- Words longer than their lines, a post's title, a line, a lead, are cut after the last whole word that fits, an
  ellipsis after it; a word wider than the card is cut inside it, the ellipsis after the last letter that fits.
  Block letters are never cut.
- No foot line, greeting, headline, place or corner crosses: on a phone each is 12px or a speck.
- A tab of the résumé and a project's page show their page's card. An older version, a filtered list, a draft and the
  address of no page show no preview and have no card.

## cv.pdf

The résumé as a PDF a hirer downloads, prints and gives to a screening tool, as the owner picked it from a frame,
https://claude.ai/artifact/J7GpnYn5bafcGTfYWtM31j (owner, 2026-11-29), its layout as he picked it again (owner,
2026-11-30): A4, Latte alone, drawn by Typst (ADR-0005), in `face` at 9pt, `small` 8pt, a heading 10.5pt, the name
22pt, 12mm margins at the top and the sides, the foot's height more at the bottom. One page where the facts fit, a
second where they do not.

- Every row holds the main thing at the left and, 7mm from it, what adds to it in a column 48mm wide, standing at its
  right edge: the summary | the skills put forward, then the languages; a role, its company and dates over its title
  and points | its technologies; a project, its name over its line | what it is made of. The head's column for the
  ways to reach him is 58mm, its words at the right too: the name, the title and the place | the ways.
- A role's technologies and a project's stack are one line of names joined by commas, `Python, FastAPI, asyncio`,
  breaking only between two names, each name whole.
- Beside the summary no list is named. The skills put forward, by their names alone, in a line joined by commas in
  `text`; under them the languages, joined by the site's mark, `muted`.
- The name in bold capitals, its cursor an underscore a letter wide in `accent`, drawn, so a reader of the text meets
  the name alone. Under it the title, bold, as everywhere; then the place, `muted`. No phone.
- A section's name, lower case and in `edge`, as faint as the `quiet` hairline it runs into, to the sheet's margin:
  `summary`, `experience`, `projects`, names a screening tool knows.
- Roles newest first, a `role_rule` hairline between two, lighter than `quiet` as the frame draws it. A role stands
  whole, by its heading alone (company, dates, title, technologies), or not at all, as the profile marks each.
- The featured projects, then the told ones, drawn alike: the name bold over its line, a link to its repository where
  it has one. A project stands whole or not at all, as the profile marks each; the auxiliary ones are left to the
  site.
- A point that is only a gap is left out, and a gap among words shows `faint`, as on the page (Content).
- The foot is the FootLine across the whole sheet at its very bottom, 6.5mm tall, `sunk` under a `quiet` hairline, in
  `small`: `[paran.in] ❯ ssh paran.in` in `host`, `[blog] ❯ ssh blog@paran.in` in `muted`, then `❯ curl paran.in`
  at its end; each session a link to where it starts.
- Corner crosses `+` 4mm in, of two `edge` hairlines, at the sheet's corners above the foot. The foot
  and the crosses stand on every page where the résumé runs to two.
- A screening tool reads the text in order: each row's main part, then its side, the foot last. No address wraps, the
  cursor and the crosses are drawn and never typed, and the PDF is tagged and titled with the name.
- Served at `/cv.pdf`.

## The TUI

The TUI draws this design in a terminal, as Neovim inside tmux: the same tokens, each kind of text and part of the
frame painted in one (`internal/face/tui/paint.go`), in full colour, 256 or 16. What a cell cannot hold, a size, a
second face, a hover, it leaves out; what the page and the TUI both draw, they draw alike.

- Frames are tmux's, square, `┌┬┐├┼┤└┴┘`, each in one colour, round a command, the window of keys, panes, tiles and
  code. A command's label, a pane's and a tile's name stand set into the top edge at the left.
- A tab's title, a project's name too, is in the title font in the gradient, or in text in the gradient where the
  letters do not fit. A post's title is bold text.
- A post's tags as the page's: `#` in `faint`, the word in `muted`. What a project is made of as the page's
  ProjectHead writes it, words joined by ` · `, not chips.
- A project's page as the page's, as far as a terminal can draw it (owner, 2026-11-26): in one column, its name, then
  what it is, what gets it and what tells about it, then its sections and their sides, each side under its section's
  words, then its end; one window. A Clip, which a cell cannot hold, stands in by a line each: what it shows in
  `text`, its address in `faint`, both links to it.
- The projects tab as the page's ProjectList (owner, 2026-11-27): the featured projects as the blog's list lays its
  tiles, as many in a row as hold one, their edges shared; in each the name bold, a link to its page, its line under
  it, its description `muted` and what it is made of `faint` at its foot, the name alone bold, since a cell has no size
  to set it apart. The auxiliary ones in rows of their own under them on the same grid, edges shared, saying their
  name, bold, and their line alone. The told ones in words under a `quiet` rule. j and k go from featured tile to
  featured tile, the tab opening on the first; Enter or a click opens the project's page in the TUI. An auxiliary tile
  leads out of the TUI by its name's link alone, which the terminal's own click follows, as the first screen's GitHub.
- The experience tab as the page's (owner, 2026-11-27). On a page 90 cells wide or more, the page's three columns: the
  dates, the role, what it worked with; narrower, one, as the page on a phone, the dates over the company and the
  technologies in a row joined by ` · ` under the title. The head: the line, and beside it the technologies he puts
  forward, bold, one a line, names alone (owner, 2026-11-30). A role: its dates, the company bold and its title `muted` under it, its
  points, its technologies one a line; the roles set apart by a `quiet` rule. The career's bar hangs in the page's
  margin beside each role, `▌`, the role still held `accent`, the rest `edge`, meeting as one. A role's description
  folds under `+` and the site's words for it, `−` and `hide` while open; Enter opens and closes it. Enter on a
  technology filters the roles as the page's: those that name it stay, the rest turn `edge`, the technology `accent`
  wherever it stands, and `show all roles` under the head's technologies takes the filter off. j and k go from link to
  link in reading order, the tab opening at its top, the keys on its first link. Its end as the page's: `contact`, the
  mail and `cv.pdf · GitHub · LinkedIn`, the primary button, "Write to me", on the accent level with the mail, which opens the
  Form as `:hire` does; `projects` and `all projects` over the featured projects' tiles; `blog` and `all posts` over the
  latest posts' tiles. j and k stop at each of its links in reading order, the button, `all projects`, each project's
  tile, `all posts`, each post's tile, and Enter or a click follows each as on the first screen (owner, 2026-12-01).
- Code in a line stands in `text` on `sunk`; a block of it in a `quiet` frame, its language in the edge, coloured as
  the page's. A line wider than the frame goes on under itself, never cut: each row it goes on in opens with `↪ ` in
  `faint`, as Neovim's showbreak marks it. A command is a box in a `muted` hairline with its label in the top edge,
  `❯` in `prompt` before the command, as the page's Command; y copies it once a search has found it, as it copies any
  value.
- A term where the post defines it is written as a Highlight and drawn in bold, as the page draws it (owner,
  2026-12-04).
- The blog is a session of its own. The footer opens with `[paran.in] [blog]`, the one shown in `host`, then its
  windows: on the blog `1:posts` and the post read, `2:own-way-to-pay*`. `:e blog` and `ssh blog@paran.in` open the
  list; `:e blog/12` and `ssh blog/12@paran.in` the post, the list in the first window; h and l go between the two;
  q on a post goes back to the list, and on the list back to the résumé. The first window keeps the list's grouping
  the reader chose, by year or by series, beside a post; the page, which keeps no state, leads it to the list by year.
- The blog in another language is reached as on the web, by its folder: `ssh ru/blog@paran.in`, `:e ru/blog/12` (owner,
  2026-11-24). It is drawn in its words, its session too, `[блог]` and `1:посты`; the TUI's own words stay as Neovim
  and tmux write them. The session reads one language: a page of another takes both windows there, the post read in
  its translation, or its window closed where it has none.
- The blog's pages run wider than the résumé's column where the screen has room, 132 cells at most, the text still
  held to its measure.
- The résumé's opening as the page's: the headline's two kinds of work links to their tabs, the place with where he
  works from, the brief ending in `cv.pdf · GitHub · LinkedIn`, each a link by its name, and LatestPosts under the
  career line, its small Tiles framed as tmux's panes (owner, 2026-11-26). Its links lead inside the TUI as the list's
  do: j and k go from link to link, the headline's two, the primary button
  beside them (owner, 2026-11-30), `all posts`, then the tiles; the link chosen as on the list, but the primary button,
  which then shows reversed: on `sunk`, its words bold in `accent` (owner, 2026-12-01); Enter or a click follows
  it, a tab's link to its tab, the button to the Form, a tile to its post in the blog's session, `all posts` to the
  list. The opening stands at its top, the name in sight, until a key moves to a link (owner, 2026-11-27).
- The list: BLOG in the title font, as the page's; the groups' names in a column, 22 cells wide, 18 under 132, the
  year in the title font in the gradient,
  staying in sight at the top while its tiles scroll; under 100 cells the name stands over its tiles as one line in the
  gradient. The tiles as the page's, at least 31 cells each. j and k go from link to link in reading order: the
  head's groupings, its tags, then the tiles, newest first; the list opens on its first tile, or on its first link
  where it has none. The link chosen stands on `sunk`, its words underlined in `accent`, a tile's its title; the
  grouping shown and the tag the list is filtered by keep their reversal under it. Enter follows it as the page's link
  leads: a grouping to the list grouped so, a tag to the list it filters, the tag filtering it to the whole list, a
  tile to its post (owner, 2026-11-25). A move that takes the page from the link chosen chooses one in sight: G the
  last tile, gg the first grouping, a search's match its own tile.
- A post's version is its date among its facts, as the page's; the TUI has no Pick, so the other versions are places of
  the `:` menu, `version`, each by its date as its address writes it. An older version says under its date that a newer
  stands, as the page's: `↑` in `accent`, then `newer: 21 Nov 2026` bold on `tint`, painted as a result worth seeing
  first is, a link to it by OSC 8; a translation older than its original says so in the same form. Nor has the TUI a
  Switch: a post's other languages are places of the `:` menu, `language`, each by its tag, `ru` (owner, 2026-11-24).
- A post's lists stand inside the text's column, so their marks never read as the paragraphs' numbers: a point's dash
  `faint`, an ordered list's numbers `muted`, the words after the widest mark; an item that opens with a block stands
  the block's first line, a code frame's top among them, on its mark's.
- A post: the Outline (`rail`) on a page 132 cells wide (a screen of 140), the paragraphs' numbers (4), the text (66),
  the sources beside it (`aside`) on a page 106 cells wide (a screen of 114) and at the text's end under a `quiet`
  rule where narrower, each column four cells clear of the text. Its head's facts beside the title where the sources'
  column is, under the lead where not; its lead held to `post_lead` at every width, as the page's. The Outline stays
  in sight as the post scrolls, the heading read marked `▌` in `accent` hanging before it in the page's margin, as the
  page marks it (Outline). The panes side by side, filling the text's and the sources' columns, on a page 106 cells
  wide, one under the other narrower, the next first.
- A picture, which a cell cannot hold, is an image block (owner, 2026-12-09): a code frame's square `quiet` frame
  across the text's column, `image` in `faint` set into its top edge as a code frame's language, a row of room
  inside, its alt text in `text` wrapped to the frame, then its whole address in `faint`, a link to the picture by
  OSC 8, broken after its slashes where it is wider than the frame, a row of room and the bottom edge; its caption
  `muted` under the frame, as the page sets it.
- A post's links are chosen as lynx chooses them (owner, 2026-12-09): every link of the post in reading order, its
  head's, its tags opening the list they filter, its text's, its sources', its image blocks, which are their address,
  its quotes' folds, the way to all posts, to the blog's list, or to all parts, to the series' group on the list by
  series, its panes and the places it is discussed, so the way on is reached without a mouse; where the sources stand beside the text each column
  keeps its own links whole. j chooses the next link where it is in sight below the one chosen, or below the page's top
  where none is; where none is in sight below, j scrolls a line, so text with no link reads as before; k the same
  upward. The post opens with none chosen. The link chosen is marked as the list marks its own, on `sunk` with its
  words underlined in `accent`, an image block on `sunk` across its inside, its address underlined, a pane as the
  list's tile; a move that takes it out of sight chooses the link in sight nearest where the page went, and none where
  none is in sight. Enter on the link chosen, or a plain click on a link or anywhere inside an image block, does what
  the link leads to: a link to a page of the site, or to a section of one, opens that page as `:e` does; any other,
  which the server cannot open in the reader's browser, copies its address to the reader's clipboard over OSC 52, as y
  copies a value, and the command line says `copied: ` and the address, as y's does; a fold opens or shuts. Ctrl or
  Cmd, with Shift where the TUI takes the mouse, and a click stays the terminal's own OSC 8.
- A post's block of code is a stop as a link is (owner, 2026-12-09): j and k choose it, marked as an image block is,
  on `sunk` across its inside; Enter on it, or a plain click inside its frame, copies its code as written, not as the
  frame wraps it, over OSC 52 as y does, and the command line says `copied: ` and the code where it is one line, and
  how many lines in the site's words, `copied: 12 lines`, where it is more.
- A link in a post's text and its sources stays underlined (owner, 2026-12-09), in `muted`, as the page's Link. With
  sixteen colours or none, where `sunk` has no colour of its own, what colour tells is told by reversing or
  underlining too: the text link chosen, which the underline marks at rest, and the inside of the block of code or
  the image block chosen, which no underline marks, are reversed; the list's tiles and the panes, underlined only when
  chosen, keep their underline alone.
- A widget is its frame, its name and `● live` in the edge, and inside its alt text and the address of the live one.
- A diagram is drawn in box marks on the cells the page's drawing stands on, in `muted` (owner, 2026-12-03): each
  participant a box of a top, a row for each line of the longest name, and a bottom, `┌─┐`, `│name│`, `└─┬─┘`, its
  lifeline `│` leaving its bottom and running to the foot; the participants a box holds in a frame round their boxes
  (owner, 2026-12-04), of the same marks, `┌─ name ─┐` on a row above them, its name set into it, and `└──┼──┘` on a
  row under them, a lifeline crossing it, in `muted`, its name too (owner, 2026-12-05); each message a row for each line of
  its label, then its arrow's from the sender's lifeline to the receiver's, `├───▶` or `◀───┤`, over the lifelines it
  crosses; a message to itself its label's rows, then `├──┐` out and `◀──┘` back. A label and a name wrap to the room by words, a path after
  its slashes too, never a word broken, and a name's lines stand centred in the boxes' rows, in whole rows. A name bold
  in `text`, a label in `text`;
  no frame, no bar, the caption under it `muted` as a picture's. A message new in its picture, its arrow in `accent`
  and its label in `accent_text`, and the box of the participant that is ours in `accent`, each underlined too with
  sixteen colours or none; a refused message's arrow and label in `error` (owner, 2026-12-04). A diagram wider than the text's column takes
  the room the page gives it, from the text's left edge to the sources' right edge where they stand beside the text,
  starting a blank row below the last row a source beside the text above takes, the sources' column empty beside its
  own rows; the text's column alone where the sources stand at the text's end. One wider than that room even wrapped
  stands in by a line each, its alt text in `text` and the address of the post's page in `faint`, both links there,
  since a wrapped picture is no picture.
  The manual writes the same rows as text, in its page's width, and stands in on the same rule.
- A chart is drawn in the diagram's box marks, its colours and its rule for the room (owner, 2026-12-04): each part a box
  `┌─┐` `│ name │` `└─┘`; each arrow leaves its box by a tee, `├──▶` across or `┬` `│` `▼` down, a loop `┬` `└─┘` `▲`
  under its box or `├─┐` `◀─┘` beside it, and the return `┬` down, `└──…──┘` back and `▲` up into the first box, or up
  the left side and `┌▶` into it; the manual writes the same rows.
- A card is lines in the text's column, at its left, as wide as 38 cells and no wider than the column (owner,
  2026-12-03): the domain bold with its signature at the right, `✓` in `passed` or `✗` in `error` then the signature's
  words `muted`, or the words alone where the domain signs nothing; a `quiet` rule of `─` across the card; the item
  with its amount bold at the right; a rule; the payee's label `muted` with the payee at the right and the note under
  it, `muted`, at the right; a rule; the checkbox, `[ ]` or `[x]`, its brackets `muted`, its words going on under
  themselves; a rule; and at the foot, at the right, the buttons in the author's order, Decline on the `quiet` ground
  and Confirm on the accent, as the Form's Skip and Next, or what was done with it, `✓` or `✗` and its word, and the
  time at the right, `muted`. A part the card leaves out leaves out its rule; the caption under it `muted` as a
  picture's. The manual writes the same lines with no colour, the buttons as `[ Decline ]  [ Confirm ]`. Where the
  card names the payee's place in the registry, a line under the signature's, at the right, holds its mark, `✓` or `✗`
  and its words, drawn as the signature's are (owner, 2026-12-05).
- A quote that folds shows the blocks before its fold, then a line as a role's fold stands, `▸` bold in the accent and
  the site's words for the rest, a link, under the bar with them (owner, 2026-12-03). Enter, or a click, on that line
  opens it, `▾` in its place with the site's word `hide` and the folded blocks under it, and again shuts it; with no
  link chosen, Enter takes the first fold whose line is in sight, and the window of keys names it. What the reader opened lasts as a role's fold does, till the session ends. The manual writes the quote whole, with no fold.
- A table as the page's (owner, 2026-12-09), by the page's rule for when it stands as a table, in the room from the
  table's left edge to the text's right edge, its cells `cell_3` apart. Where its columns fit, it stands across that
  room: each column at least its least, as the page gives it, the cells left over shared in proportion to how much
  wider than that least its longest cell is, so each cell wraps by words inside its own column; the naming row in
  `strong`, a `quiet` rule of `─` across the table under it, then the rows a blank row apart, each its first cell in
  `strong`, as it names the row, the others in `text`. Where they do not fit, it folds, the naming row gone: each row
  its first cell in `strong` on a line of its own, then each other cell, a cell left empty passed over, on a line of
  its column's name in `muted`, padded to the widest of those names and `cell_2`, then the value in `text`, wrapping
  under itself; the rows a blank row apart. The first column's name is never shown in a fold, as its cell names the
  row. Where the names leave a value less room than `table_phrase_least`, each value stands under its name, as the
  page folds it (owner, 2026-12-09). A table that names no columns always folds, its values one under another. With
  sixteen colours or none, where `muted` is the text's own colour, a column's name is dimmed too (owner, 2026-12-09).
- A comparison is its variants' diagrams, each under its title in bold, then a `quiet` rule of `─` and the table the
  Article draws (owner, 2026-12-03), its caption under the table. The diagrams stand side by side, a gap of four cells
  between them, each wrapped to its share of the room a diagram may take, where that holds them; else one under the
  other, each wrapped to the whole room, under its title; and where that room holds not even one wrapped, they stand
  in as a diagram does, the table still under them. The manual writes the diagrams one under another with their
  titles, then the table, and stands in on the same rule.
- A digit chooses its tab at once; no key takes a count before it, as the page's vim keys take none (owner,
  2026-11-23).
- The key `s` switches the session, `[paran.in]` and `[blog]`, showing the other as the reader left it, as a click on
  the footer's session does; the window of keys names it, `s  switch session`, where there is a session to switch
  to, as a site with a blog has (owner, 2026-12-01).
- The TUI takes the mouse, as Neovim and tmux do with theirs on (owner, 2026-11-25). A click on a window of the footer
  chooses it, as its digit does; on the session not shown, `[blog]` or `[paran.in]`, shows it as the reader left it,
  as tmux switches a client; on `? keys` opens the window of keys. A click on a link of the blog's list stands the keys
  on it and follows it, as Enter does; one on a post's link chooses it and does what Enter on it does. The wheel scrolls three lines a step, as Neovim's `mousescroll`. The mouse
  works in normal mode alone: typing after `:` or `/` a click does nothing, and with the window of keys open a click
  closes it. A reader selects text with Shift held, and follows a link with Shift added to the terminal's own click
  for it, Option in iTerm2, as in any terminal program that takes the mouse.
- The `:` menu names each place by its kind: on a post `tab`, `heading`, `part`, `version` and `language`; on the list
  `post`, `tag` and `series`. The page's CommandLine offers the same places on the blog's pages. A heading goes to its
  heading, a series to its group on the list by series, a tag to the list it filters, shown in the list's window, and
  on that list back to the list; the list's head shows the filter reversed, as the page's does. A name two places
  share stands once where both lead to one place, as the post read beside the list and the list's own, and for each,
  by its kind, where they lead apart, as a tag and a series named alike, or a heading named as a window, a project, a
  part, a version or `help`, Tab going round both. On the page and in the TUI alike, Enter goes to the place Tab
  chose, while the line holds the name Tab wrote for it; else runs the command the line names, as Neovim's `:e` and,
  in the TUI, `:help`, whatever place shares its name; else goes to the first the menu lists by the name typed.
- The Form as the page's, in the window of keys' frame and place (owner, 2026-11-28): tmux's frame, `write me` and
  `esc close` over a rule, on the panel's ground, at the page's foot, its right edge by the page's right crosses.
  `:hire` and Enter or a click on the primary button open it. A choice is `( )`/`(*)`, the one the keys stand on
  underlined in the accent. Skip on the `quiet` ground, Next on the accent, reversed while the keys stand on it as the
  primary button is (owner, 2026-12-01), `faint` on `quiet` while it waits. Esc
  closes it and drops what was written, which the form opened again asks afresh, while the page's Dialog, closed,
  keeps its answers (owner, 2026-11-29).
- The Form's keys in the TUI (owner, 2026-12-01): in a list of choices ↑ and ↓, j and k choose; in the salary's answer
  ↑ and ↓, j and k choose the bracket and ← and →, h and l the currency, wherever the keys stand in it, a currency
  none chosen taken first by → and last by ←. Tab goes from the question to Skip and Next; Enter does what Next does.
- The Form's keys row (owner, 2026-12-01): at the window's foot over the privacy line, each key a cap as the
  CommandLine names its keys, what it does after it: `↑↓ (jk) bracket   ←→ (hl) currency   ↵ next` on the salary,
  `↑↓ (jk) choose   ↵ next` on a list of choices, `↵ next` on a line typed. It names what Enter does where the keys
  stand: `↵ skip` in the answer of an optional question unanswered and on Skip, and no `↵` while the keys stand on
  Next and the question waits, since Enter then does nothing. On every question with a passed question's line above
  it, `⇧tab back` stands at its end, as Shift+Tab reaches the line and Enter asks it again.
- The Form's message is lines in a `quiet` frame, Enter a new line, and Ctrl+D sends it, as `mail(1)` ends a letter,
  since a terminal tells no Ctrl+Enter from Enter; its keys row names that key alone (owner, 2026-12-01).
