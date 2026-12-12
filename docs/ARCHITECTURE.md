# Architecture

## ADR-0001 — Language and TUI/SSH stack

**Status:** accepted (2026-06-02); amended 2026-11-01, when the TUI was rebuilt: the log is slog's, and the SSH
layer is `charm.land/ssh`, where Charm moved it.

### Context

`paranin` is, in its first phase, a personal résumé served as an interactive
TUI over SSH. A secondary, explicit goal is for the author to **learn Go**, so
the whole project is to be written in Go where reasonable.

### Decision

Use **Go 1.26** with the **Charm v2** ecosystem:

| Library | Import path | Version (at decision) | Role |
| --- | --- | --- | --- |
| Wish | `charm.land/wish/v2` | v2.x | SSH server + middleware |
| Bubble Tea | `charm.land/bubbletea/v2` | v2.0.6 | TUI framework (The Elm Architecture) |
| Lip Gloss | `charm.land/lipgloss/v2` | v2.0.3 | styling & layout |
| Bubbles | `charm.land/bubbles/v2` | v2.0.0 | reusable components |
| Log | `log/slog` | the standard library | structured logging, the one log of every part: JSON lines off a terminal, text on one |
| ssh | `charm.land/ssh` | pinned | low-level SSH session layer |

> **Important:** Charm v2 moved its module paths from
> `github.com/charmbracelet/...` to **`charm.land/...`**. Most tutorials online
> are v1 and will not compile against v2 (notably `View()` returns `tea.View`,
> not `string`; alt-screen is a `View` field, not a program option).

### Rationale

- **Wish + Bubble Tea are built by the same team to compose** — Wish exists
  specifically to serve Bubble Tea programs over SSH. This is what Charm's own
  production apps (Soft Serve, `terminal.shop`) use.
- **Secure-by-default for our use case:** a Wish server with only the Bubble Tea
  middleware serves *the TUI and nothing else* — no shell, no exec, no SFTP, no
  port/agent/X11 forwarding unless explicitly added. "Kiosk, not a shell."
- **Single language** keeps the later phases (web, chat, CV) in Go too.
- **Active, modern ecosystem** with a fast v2 renderer and rich components.

### Alternatives considered

- **`tview` / `gocui` / `termui`** for the TUI — mature but less momentum, and
  no first-class SSH-serving story. Rejected.
- **`gliderlabs/ssh` or `golang.org/x/crypto/ssh`** directly — lower level,
  more plumbing, no middleware. Wish wraps `charm.land/ssh` with sane
  defaults. Rejected for v1.

### Consequences

- Tied to `charm.land/*` v2 APIs (declarative `View`, richer input model).
- Must keep an eye on the still-young v2 indirect deps (`ultraviolet` renderer).

---

## ADR-0002 — Who draws the HTML

**Status:** accepted (2026-11-01). The review behind it: [FOUNDATION](FOUNDATION.md) §3 and §5.1, D9.

### Context

The first version drew its pages with `html/template` from one struct every
template shares, and ran the page's behaviour from one plain script of 1404
lines. The site will grow: articles with interactive widgets, a chat (phase
3), a CV made to a job description (phase 5). The résumé must still read
whole without JavaScript and through `curl`, and the CSP allows no script
but our own (`script-src 'self'`).

### Decision

- Go draws every page, with **templ**: typed components the compiler checks.
- What a reader works on in the browser is an **island of Svelte 5**,
  TypeScript in strict mode, mounted into server markup at a `data-island`:
  the chat, an article's widgets. The contact form is server markup and a
  controller, its salary brackets radios with no island (owner, 2026-11-28).
  Behaviour over server markup that draws nothing of its own is a
  TypeScript controller, as the vim keys' command line is: the server draws
  its places, the controller shows those that fit.
- One CSS library, `ui.css`, gives templ and Svelte components the same
  classes; stylelint refuses those classes in any other stylesheet.
- The page's code lives in `web/`, a pnpm package built by Vite.

### Rationale

- The résumé and the prose of an article are documents, and every face of
  them (markdown, man page, TUI, PDF) is Go's already: Go drawing the HTML
  keeps one process, one binary and one place for the facts.
- The interactive parts are islands with a framework of their own, so they
  can grow without the page's script growing with them. Svelte, since
  claude-review's rules, eslint layers and component library carry over.
- templ removes string comparisons in templates and template errors that
  surface only at run time.

### Alternatives considered

- **SvelteKit on Node, Go as an API.** One component system for the web, but
  two runtimes in production, every page a call from Node to Go, and a proxy
  in front to send `curl` to Go. Rejected; to be weighed again only if most
  of a page comes to be drawn in the browser.
- **Astro or another static generator.** Pleasant for articles, but a second
  brain outside Go, and every post a rebuild. Rejected.
- **Plain JavaScript with JSDoc**, as livereel's stage is written. Rejected
  by D3: it does not hold up as the page grows.

### Consequences

- Two component systems; the shared CSS library and its gate keep one
  element one look.
- templ is a generator with a version to pin; its output is checked against
  its source by a hook. Should templ ever go, `html/template` with a check of
  its parse trees is the fallback.

---

## ADR-0003 — The content store and the document model

**Status:** accepted (2026-11-01): content published without a new binary (D5), one format for every face
(D8), the store, one document model every face draws (D19), and the layers (D20). The document's parts below
are the author's, on Pavel's leave to choose. [FOUNDATION](FOUNDATION.md) §5.2. Amended 2026-11-06: the head
gains a greeting and the title of its opening, for the TUI Pavel chose to redo. Amended 2026-11-07, on Pavel's
choice for a project's page in the TUI, and 2026-11-26 with the page he chose for a project: the head gains a project's
part, what gets the project and what tells about it.
Amended 2026-11-20, on Pavel's choice that each tab is a page of its own, as in the TUI: a page of the site may
name one of its tabs, shown alone. Amended 2026-11-22, with the posts' loader: `content` reads a post once.
Amended 2026-11-22, with the first post served: the posts' blocks and spans, a footnote as a note where a line cites
it, and the post's head. Amended 2026-11-23, with the blog's list: a document in two groupings, its groups sections
holding the posts they name. Amended 2026-11-23, on the owner's choice of its look: a post's pause. Amended
2026-11-23, with code coloured: a block of code holds its text in runs of the kinds of word a reader of code tells
apart. Amended 2026-11-23, with the command line's places: a page's own places are read off its document, `compose`
names each anchor once, the kinds of place are `document`'s, and the page's own ids take a form no anchor takes. Amended
2026-11-23, with the post's pictures: the figure, a picture read from the post's folder into the snapshot. Amended
2026-11-23, with a post's links inside the site: a link's anchor, a target of its own, and the site's check of them.
Amended 2026-11-23, with statuses and dates: `compose` composes for an audience, a moment and whether drafts are read,
the hosts keep what they draw until the next post dated later comes out, and the check runs over each moment the site
changes. Amended 2026-11-23: `compose` splits a snapshot's code once (`Prepare`). Amended 2026-11-24, with the list's
filters: a filtered list is a page of two kinds of its own, which `compose` composes with the site and the web host
draws when first asked for, a head holds the filters it offers, and `routes` reads a request's query into its address.
Amended 2026-11-24, with revisions: `content` reads a
post's revisions with it, the version read is one of three kinds and lists the post's versions, an older version is a
page of its own a post's page names by its revision, which `compose` composes with the site and the web host draws when
first asked for, and a page says whether a search engine indexes it. Amended 2026-11-24, with the feeds: `compose`
composes the blog's feed and each series' with the site, a head names the feeds that follow its page, a feed is a link's
target of its own, `routes` names what the site serves for good and each format's media type, and `face/feed` writes
Atom, each post's body as `face/html` draws it for a feed reader. Amended 2026-11-24, with translations, the model the
owner's, ways weighed below: a snapshot holds an edition in each language, its words
and its posts, a page names the language it is translated into, `routes` writes its every address in that language's
folder, `compose` composes a blog in each language, its frame in its words, whose links read the pages of every
language, and a post's head lists the languages it is read in. Amended 2026-11-24, with the site's words in every
language: an edition holds its series in its language, a catalogue writes a count in each plural form and the months,
read by x/text's CLDR rules, and the frame carries how a day and the manual's headings are written in its language.
Amended 2026-11-24, with a translation's source: `content` holds a translation to the text of its original it was made
from and keeps what it warns of beside a snapshot, and a translation older than its original says so under its day.
Amended 2026-11-24, on the owner's word: a heading's anchor is its words, whatever else its page names alike.
Amended 2026-11-24, on the owner's word: a tag alone filters the list, a filtered list a page of one kind.
Amended 2026-11-24, on the owner's word: `paranin revise` dates the post as updated on its day, `content` writing its
file so.
Amended 2026-11-24, on the owner's word: a widget lands with the blog's first.
Amended 2026-11-24, on the owner's word: no preview status; a post dated later is a draft until it comes out.
Amended 2026-11-24, with the widget block: a widget is a node of a post's tree and a block of the document, its anchor
named by `compose`, a place a link may name.
Amended 2026-11-24, with the first island: a widget's props reach the document as JSON, and a release refuses a post
showing a widget whose code its build lacks.
Amended 2026-11-24, with the props' schema: a release refuses a post showing a widget with props its schema refuses.

### Context

The first version embedded `profile.yaml` in the binary and parsed it once,
so no post could change without a build (against D5). Each face laid the
content out again by hand: the HTML page, the markdown, the man page and the
TUI each picked the facts and their order, and `content` held presentation
and web routes.

### Decision

- **Content lives on disk.** `content` loads a folder (the profile, the
  posts and their series, the notices, the word catalogues), checks it whole and makes an immutable
  snapshot. `release.Store` holds it beside the page's build (ADR-0004) and
  what Typst draws, the cards and the CV (ADR-0005), the three loaded as one
  snapshot, so the pages of a
  snapshot name only files that snapshot serves. A release is built, then
  swapped in: SIGHUP comes, or, under `serve --watch`, the folders
  change; the store loads the three parts and checks them whole, the
  site's own check (below) and the drawn folder's (ADR-0005) among them; composes
  the site once, for the audience the process serves, the public, or the
  author under `paranin serve --drafts`; runs over that one composition
  every drawing a host registered on the store before it opened
  (`release.Register`, typed by the host's drawing, since `release` knows
  no face); and only then swaps the whole, the snapshot, its composition
  and every drawing, in one `atomic.Pointer`. A host reads
  its drawing of the release served by a lookup (`Drawing.Current`), so no
  request or session composes or draws the site, and every host draws one
  composition of a snapshot; a page few read the drawing may draw the
  first time it is asked for, once, so its reader waits for that page
  alone. Where any step fails, a load, a check or a drawing that panics,
  the last good release stays served and the refusal is logged with the
  panic's stack: a reload's by the composition root, a post's coming out
  by the store itself, which then waits for the next reload rather than
  try that post again. A reload composes the public's site once: the
  check's site at the load's moment is the one served; under `--drafts` the author's
  site is composed beside it. The store works
  out one swap at a time, and opens by `Open` alone, so a post
  coming out during a reload lands before it or after it, never mixed with
  it. A page fetched before a swap that asks for a file after it finds the
  file gone, until the files of the snapshot before are kept beside the
  current ones (TODO). The composition root calls `Reload` on SIGHUP, and under
  `serve --watch`, which development runs, on a change in the folders once the
  changes settle; production, which switches a release in by the link and
  SIGHUP, does not watch, so no release is loaded twice. Nothing of the content
  is embedded; tests read fixtures. Way weighed: a memo each host kept of
  the snapshot a reader met, which composed and drew the whole site inside
  the first request after each reload, once for each request racing it,
  and composed it again for each host.
- **A post is read once, by `content`** (amended 2026-11-22), which owns
  the posts' format as it owns the profile's. It decodes a post's front
  matter strictly, parses its body once with goldmark set up as the format
  of FOUNDATION §5.4 says, CommonMark with GFM's tables and footnotes and
  one inline extension, the highlight between two `==`, and refuses what
  falls outside it, each fault at its file and line. The snapshot keeps the body's source and goldmark's tree, which
  `compose` walks into blocks. The tree is read and never changed after
  the load, by no transformer, attribute or id set later, since every
  composition of a snapshot reads it, the check's and each one the store
  makes as a post comes out. One table in `content`
  (`PostKinds`) names the kinds of node a post may hold: the load refuses
  any other (FOUNDATION §5.4), raw HTML among them, and `compose`'s walk
  has a case for each, a test holding the two to one list, so a kind an
  extension brings is refused, never dropped. Ways weighed: `content`
  keeping the text alone for `compose` to parse, two parses of one text
  and the format set up in two layers; `content` turning the tree into one
  of its own, the document model written twice. goldmark keeps to the
  CommonMark spec and is built to be extended; blackfriday and gomarkdown
  keep to none. The posts stand in their slugs' order and the series in
  their names', as their folders list them. A post's revisions, older
  versions of its text (FOUNDATION §5.4, Revisions), are read with it, each
  its own title, lead and body, held to what the post's text is held to,
  and dated by its file's name from the day the post was published on and
  before the post's current version, which its `updated:` dates (amended
  2026-11-24); a picture one of them alone shows is the post's, served
  with it. `content.TakeRevision` writes the revision of the current version
  that `paranin revise` takes, a day after that version came out at the
  soonest, never over a file there, and the post's file dated as updated that
  day, its other bytes as written, in the file's place whole, so the post's
  format is read and written in one layer.
- **A notice is a page the site writes of itself, read as a post's text is**, the
  privacy page the first (owner, 2026-12-06): `content/notices/<name>.<language>.md`,
  in English and in every language the site has words for, since each language's pages
  lead to their own. A notice is data: another is a file, with no new kind, route or
  field. Its front matter holds its title and its line, its body the posts' format,
  checked as a post's body is, but that it shows no picture and no widget and links
  nowhere inside the site, which only a post's folder and the site's check serve; the
  load refuses a site with no privacy notice, which the form leads to (`content.PrivacyNotice`).
  `compose` reads each into blocks with the post's reader, under a head of its own kind
  (`HeadNotice`), at the page `PageNotice` by its name, `/privacy` at the root of each
  language's folder, which the site's check holds clear of every page's address, of
  `robots.txt` and `sitemap.xml` and of each language's folder. A language's notices are
  its `compose.Blog`'s, served among its pages, so each face draws them in its frame, as
  a post's article with no facts and no panes. No search engine indexes a notice
  (docs/SEO.md); the form's line on privacy, `:e` and `llms.txt` lead to it. Ways
  weighed: its words as keys of the catalogues, a key a sentence and the text's shape in
  Go; a post, which the blog's lists, feeds and numbers would take in; a page of HTML
  under `web/`, one face alone; a kind of page for the privacy page alone, which a second
  notice would ask a new kind, route and field of.
- **`paranin check`** runs the same loader, of the content or of a whole
  release, so CI refuses what the server would refuse. Both hold the
  content to the site's own check more, `compose.Check`, which a release's
  load runs itself, since `release` builds on `compose`: no two pages
  `compose` makes share an
  address `routes` writes, in any format, as a post slugged `series` would
  share the list by series'; and each link inside the site of a post
  leads to a page served at its path and, where it names an anchor, to a
  section of that page, a fault at the post's file and line where not.
  `content` reads a link's form and keeps those inside the site with their
  lines; only `compose` knows which pages are served and the anchors it
  named. The check takes the moment of the load, which the composition
  root reads (amended 2026-11-23): the links of every post served are
  checked over the site as it stands at each moment it changes from then
  on, as each post dated later comes out, and a draft's links and the
  addresses over the site as the author reads it with the drafts once
  every post dated later is out, where it holds the most pages. A link to
  a post that comes out after the one linking it is refused, naming when
  that post comes out, since it would lead nowhere until then; one to a
  post out before it or with it passes. Ways weighed: the check over the site
  as it stands now alone, which sees neither a post dated later nor its
  links; every link to a post dated later let pass, which serves a dead
  link until that post comes out.
- **One document, every face.** `compose` turns content into documents: the
  résumé, a page for each project that has one, each post, the blog's list
  in its two groupings, by year and by series, the index of the
  site that `llms.txt` lists, and the CV as `cv.pdf` prints it.
  Every face draws them, the HTML page included, each part in a layout of its
  own; no face picks the facts or their order again. `compose` is a function
  of a snapshot and of its audience (amended 2026-11-23): the moment they
  read at, which a post dated later stays out until, a draft, and
  whether they read the drafts, as the author does under
  `paranin serve --drafts`; the hosts read the clock and hand the moment
  in. It says until when what it makes holds, the moment the next post
  dated later comes out (`Site.Until`), when the store composes and draws
  the snapshot again in the background and swaps it in, so a post comes
  out on time and no request composes. Ways weighed, on the fixture's one
  post: composing per request, about 3 ms a request to compose and draw
  the site, growing with every post; composing per snapshot and minute, as
  FOUNDATION planned, a composition each minute for the few moments the site
  changes, and a post up to a minute late.
  A composition reads its snapshot through `compose.Prepare`, which splits
  every post's code into its kinds of word once a snapshot. A release's
  load prepares it once, for the check and for every composition after
  (`release.Snapshot.Prepared`), so neither a host nor a site composed
  again as a post comes out lexes the code again. A lexer is slow, and
  chroma's regexps start a clock goroutine of their own (regexp2's
  fastclock), which a test's bubble would see outlive it. Ways weighed:
  splitting the code as `content` loads, which takes chroma out of
  `compose`, against this ADR; each host preparing its own, the code split
  twice.
- **A document is a head and its blocks.** The head holds what every page has: the
  page it is; the language it is written in; its title and its lead (the résumé's are
  the name and the headline); and by the kind of page a part of its own, one of a
  closed set (`HeadKind`, `//sumtype:decl`), so a face reads a head by a switch that
  names every kind, and a new kind of page, as the contact page, is a fault in every
  face until each says what it does with it. No kind holds a field another leaves
  empty; what several kinds share, a face reads through the head's own methods
  (`Subtitle`, `Description`, `Feeds`, `Languages`), which name every kind too.
  A face that draws one kind of page, the post's or the blog's list, is handed its kind
  beside the document by the one that made it (`compose.Headed`, `ComposedPost`,
  `FeedPost`), never reading it off the head. `Page.Kind` names an address and
  `Head.Kind` what the document holds; a test holds the two to one table of pairs.
  The résumé's head holds a greeting before its title, the author's title as its
  parts (their role), a place (where the author lives, the city as the profile
  names it, each face wording it in its own words), a description, the feeds a
  reader handed the site's address finds, and the blog's latest posts. The CV's
  head (`HeadCV`) holds the role and the place
  alone, as the sheet prints them under the name: the CV's own kind, so no
  kind holds the greeting, the feeds and the latest posts it would leave empty.
  It stands on the CV's own page, which routes writes as `/cv.pdf`. A project's holds its
  tagline, a description and its project part (amended 2026-11-26, the owner's word):
  what gets the project, a repository typed as its address and the site's word for
  it, and each way to install it, the first under the site's word and each later one
  under a note on when to take it; then what tells about it, facts under the site's
  words, each where the profile gives it: its stack, the language it is written in
  first, its releases, a link to the newest and one to their history, and its
  licence. A post's holds its number, its tags as filters of the list, its
  description, the feeds that follow it, the languages it is read in, and the version
  read, a closed set (amended 2026-11-23): out, by when it came out, which each
  face writes its own way, or a draft, by the site's word for one, which a
  face writes where it would write the day; and an older version, which
  names the current one and the site's words round its day that lead
  there, which each face writes its own way (amended 2026-11-24). A version
  out, current or older, lists every version of the post a reader may go
  to, newest first, the one read among them, its current one alone where
  it has no older, each by its page, its day and its name: a post's
  page names an older version by its revision's name beside its slug
  (`Page.Revision`), so a version is a page like any other, and its places
  (`version`) are read off its head as a part's are. Ways weighed: an
  older version as a page of a kind of its own, which every switch over
  the kinds would name again for what is a post; the versions a field of
  `PostPlace`, which a draft, with no version out, carries too.
  The post's head holds too where it stands in the blog: its series, every part with
  where it stands for the post's reader; the posts beside it, which its foot leads
  to; and where it is discussed. `compose` reads them once from every post and
  series of a snapshot, so no face picks a post's neighbours again
  (FOUNDATION §5.4). The blog's list holds the filter in the site's words on a
  filtered list, the tags it offers, a description and its feeds; the index holds
  nothing of its own. A tab of a page, shown alone, and a tab filtered by a word, a
  view, are kinds of their own: each holds the description and the feeds of its page,
  and the view the word. Ways weighed: one head with a field for every kind, which
  most pages leave empty and a face reads by a nil, a post's number on the résumé as
  0; a head that is an interface with a kind's struct each, which a face cannot read
  the page, the title and the lead of without naming the kind. The ways to reach the
  author (mail, the profiles, `ssh`, the CV) are facts of their own kind, in the résumé's first
  section, about the author, which a face finds by that kind and shows
  where it chooses: on the first screen, and at the experience's end once
  it lands (amended 2026-11-26, the owner's word).
  One more is the site's word, which a face shows only where it has a use
  for it, so `Phrases` leaves it out: a greeting before the title. The
  résumé carries it; the TUI and the page show it.
  The résumé has three sections, each a tab, as a reader asks of its
  author (amended 2026-11-26, the owner's word): about them, the summary,
  the facts and the ways to reach them; their experience; and their
  projects. Every face follows them.
  The TUI's opening shows three phrases by its form, as neofetch prints a
  system (amended 2026-11-06, with the look the owner chose): the name in
  the block font where the page has room for it and the font draws every
  letter of it, so a search finds the name only where it reads as text;
  the résumé's first section, where it holds facts, taken into the first
  tab, which its title names, its first four facts as a brief beside
  the name, the author's status and the profile's first three, and
  nothing else of it; and the first way to reach the
  author, the mail, at the brief's head without its label, the other ways
  after its facts. Under them a career's line lays out the roles, the
  entries in any of its top-level sections, then the lead, and the blog's
  latest posts close the tab. The brief is the first four of the first
  section's first details, the status `compose` sets first among them, and the ways the first facts of their kind,
  each found by its kind (amended 2026-11-26, the owner's word). The
  page's first screen opens from the same reading, which
  `document.BriefOf` makes for both faces: beside the name the mail, the
  title, the place, the status and the first three facts in the
  profile's order, the author's choice of which come first (the status,
  the owner's word, 2026-11-30). Nothing of the first section
  stands under the first screen; the blog's latest posts close it, a hint
  of the blog the résumé's head carries and the text faces leave out
  (amended 2026-11-26, the owner's word, `DESIGN.md` Pages, Facts and
  LatestPosts). The text faces write the first section whole (owner,
  2026-11-27). `document.TabsOf` parts a document into its tabs, the
  opening and a tab for each section left, the TUI's; `SlugOf` names
  each, and the ids of the page's sections (amended 2026-11-20, the
  owner's word). Each section of the résumé after the opening stands
  under its title, in a smaller block font where the page has room for
  it, so a search finds a section's title on its page only where it reads
  as text (amended 2026-11-22, the owner's word). A project's page opens
  as the page's head stands, in one column (amended 2026-11-26, with the
  look the owner chose): its name in that smaller font where the page has
  room for it, so a search finds the name on its page only where it reads
  as text; its tagline and description; its repository by its form, the
  owner and name its address's path gives, a link to it, without its
  label, the address written out only where its path gives no owner and
  name; each way to install it, a command in a box under its label; then
  the facts that tell about it.
- **The blocks** are a closed set (`//sumtype:decl`), and every face switches
  over all of them (gochecksumtype), so a new kind reaches every face:
  - the résumé's: a section (a title, an anchor and its blocks), a
    paragraph, a table (each skill group is a section holding one), facts
    (their kind, details or the ways to reach the author; labels and their
    values), an entry (its kind, role or school; a period, a title, a
    subtitle, a place and its points) and a card (a title, a subtitle, a
    tag, a summary, its facts and its page: a project). A kind is a field,
    not a block of its own, as the owner chose for the entry (2026-11-15):
    every face draws both kinds alike, and the one that places them apart
    reads the field;
  - the index's: contents, the pages a document leads to, each by its title
    and a line on what it is, which `llms.txt` lists;
  - a widget (amended 2026-11-24, with the widget block), an island a post
    shows as a block of its own: the component of `web/src/widgets` it
    names, its alt text, its caption, and the live one, the post's page at
    the widget's anchor, which every face that runs no island leads to.
    `content` reads the block as the post is parsed, by a transformer of
    goldmark's tree, into a node of a kind of its own that carries the
    widget, which `PostKinds` names and `compose` walks, and holds its props
    to their form. It writes them as a JSON object in their written order,
    all but the alt text and the caption, which the page draws round the
    widget, and the document carries them to the island, their first reader:
    as JSON, since each widget's own types are the page's (amended
    2026-11-24, with the first island). The post keeps where it shows each
    widget, which `release`, holding the build beside the content, holds to
    the widget's code and its props to the widget's schema (amended
    2026-11-24, with the props' schema; ADR-0004). Way weighed: the widgets
    kept beside the tree by their fenced blocks, as a link is, which every
    reader of a post's code would have to tell from code;
  - a diagram (amended 2026-12-03, with the diagram block), a sequence
    diagram a post shows as a block of its own, written in mermaid's
    `sequenceDiagram` (`docs/FOUNDATION.md` §5.4, Layout of a post): its
    alt text, its caption, its participants in their order across, each
    with its id, its name and whether it is the author's own, its boxes,
    mermaid's `box`, each with its name and its first and last participant
    by id, its messages
    in order, each from and to a participant by its id, with its label and
    whether it is new, and the post's page at its anchor, which a face
    that draws no diagram leads to. The markdown face writes it back as
    mermaid from the block, for GitHub to draw. `content` reads the block
    as the post is parsed, by a transformer of goldmark's tree as a
    widget's, into a node of a kind of its own, which `PostKinds` names and
    `compose` walks. The block holds facts alone. `compose` lays the
    diagram out in cells for a room, when a face draws it, from `look`'s
    cells and its measure of a text, the one the TUI's terminal library
    takes: each participant's lifeline column and box width, each message's
    label column, the diagram's width, and each name and label wrapped by
    words, a path after its slashes, never a word broken, to the room the
    face gives, which the page's SVG and the TUI's box marks both draw
    from. It is worked out
    there since two faces share it and `compose` alone holds both `look`
    and `document`; the document holds no layout and no rule of it, since
    a layout depends on the room, and the room is each face's. Ways
    weighed: a widget, which the page alone would draw, the text faces
    losing it; and mermaid's library, past a widget's bound in size, its
    inline styles against the page's policy, and run by no face but the
    page;
  - a chart, `Chart`, which parts there are and what passes between them,
    written in mermaid's `flowchart LR` (`docs/FOUNDATION.md` §5.4): its
    alt text, its caption, its parts in their order along a chain, each
    with its id, its name and whether it is the author's own, its edges,
    each from and to a part by its id, with its label and the step of the
    chain it is, and the post's page at its anchor. `content` reads a
    mermaid block into a chart's node or a diagram's by the line it opens
    with, holding the edges to the chain and telling each its step, which
    `compose` lays out by and never works out again;
    the markdown face writes the chart back as mermaid. The block holds
    facts alone, and `compose` lays it out as it does a diagram, by the
    same wrapping, in a row where the room holds it and in a column where
    not, each box, stroke and label on the cell grid both the page's SVG and
    the TUI's box marks draw from;
  - a card, the approval card a
    human sees before an agent's payment, a post shows as a block of its
    own (`docs/FOUNDATION.md` §5.4, Layout of a post): the domain asking
    and the state of its signature, what the payment is for, its amount,
    its payee with a note, a checkbox and whether it is ticked, its foot,
    which is the actions it offers or the outcome, or nothing, a choice of
    kinds, its alt text and its caption.
    `content` reads the block as the post is parsed, by a transformer of
    goldmark's tree as a diagram's, into a node of a kind of its own, which
    `PostKinds` names and `compose` walks, and holds its keys to their
    forms, its choices as typed enumerations; the site's words every face
    draws it with are in the catalogue. Ways weighed: a widget, which the
    page alone would draw; and a picture, which no face could translate or
    read aloud;
  - a comparison, the
    sequence diagrams of two variants side by side, a post shows
    as a block of its own (`docs/FOUNDATION.md` §5.4, Layout of a post):
    its alt text, its caption, and each variant's title and diagram. The
    diagram is read by the reading of a mermaid block, its faults at the
    post's lines. `content` reads the block as the post is parsed, by a
    transformer of goldmark's tree as a diagram's, into a node of a kind
    of its own, which `PostKinds` names and `compose` walks, and holds it
    to the table that follows it, which becomes the node's own child, so
    `compose` reads the two as one block. Ways weighed: the table as the
    block's next sibling, which `compose` would find again and join; and
    the variants as cells of the table, which a cell cannot hold a diagram
    in;
  - a fold, the place where a quote
    folds: a paragraph of an ellipsis alone in a quote, which `content`
    reads as the post is parsed, by a transformer of goldmark's tree, into
    a node of a kind of its own that holds no words, which `PostKinds`
    names and `compose` walks. What stands before it in the quote is shown
    and what stands after it is folded until the reader opens it, up to a
    second such paragraph that ends the fold, after which the quote is
    shown again (not approved). Way
    weighed: a flag on the quote kept beside its blocks, which a text face
    would have to find and skip;
  - the posts' (step 8): a list, in order from its first number or not,
    whose items hold blocks; a quote, holding blocks; code with its
    language, its text in runs of the kinds of word (below); a pause, a
    thematic break standing between two of the post's own blocks, never
    inside a quote or a list nor at the body's start or end (amended
    2026-11-23); and a figure (amended 2026-11-23), a picture standing as a
    paragraph of its own: its file beside the post, by the page and its
    name, its alt text, its caption, which is the picture's title, none
    where it has none, and its size in pixels. `content` reads each picture
    a post shows from the post's folder as it loads, its bytes, its type and
    its size, into the snapshot with the post, so a reload swaps a picture
    with the text and a page names only pictures its snapshot serves; the
    web host alone serves them, at the post's address. A release's folders
    are read through `os.Root`, one opened for each load and closed after
    it, so no read leaves them, by a link inside among others, and every
    file of a load comes from one release, one switched in by a link read
    whole at the next load. Ways weighed: a picture as a
    span, which no face draws among words; a caption from the paragraph
    after the picture, a convention of no format, where the title is
    CommonMark's own and markdown writes it back as it was; the pictures
    read from disk as a request asks, which a reload would not swap with
    the text. A WebP's size is read by `golang.org/x/image/webp`, which
    depguard keeps to `content`; its cost: the binary grows by 170 KB, and
    its init registers WebP with `image.Decode` for the whole program. Ways
    weighed: reading WebP's head by hand, three forms of it to write and
    keep; leaving WebP out, as AVIF is, whose size Go reads by no package.
    A table gains a header row, and a post's headings nest into sections, each
    holding what follows it up to the next heading of its level or above;
  - the blog's list's (amended 2026-11-23): posts, the block a group of the
    list holds, a section under the group's name, a year's, a series' or the
    posts' in no series: a series' line, how many posts it holds in the
    site's words, and each post it names, out, by its page and when it came
    out, or a part still to come, by the site's word for it, a closed set
    of two, with its title, its lead,
    its part and its series' title where its group does not name it, and its
    tags. Its head is the blog's name, its line and the tags of the posts it
    lists; its page is one of two kinds, the list by year and by series. Ways
    weighed: a record of the list beside no document, which the text faces
    and the TUI could not draw as they draw every other page; a group as a
    block of its own with its title, which would leave the text faces'
    sections and the manual's to write a second time.
    A filtered list (amended 2026-11-24, 2026-11-27) is the list by year
    of the posts a tag keeps, the list's page with the tag as its filter
    (`Page.Filter`), as the experience tab filtered by a technology is,
    its head the list's with the filter in the site's words as its
    subtitle: every face draws it as the list. The page says it filters the list
    (`Page.Unfiltered`), and so that no search engine indexes it
    (`Page.OwnAddress`, `Head.Indexed`), which a face and the web host
    read to send it with `noindex` and name no canonical address, since a
    part of the list is no copy of it. The head of a list and of
    a post holds its filters (`HeadList.Filters`, `HeadPost.Filters`), which `compose` works out
    once: each tag, where it leads and whether it is the filter shown,
    then named to a screen reader as the way to the whole list; a tag of a
    post the lists name nowhere, a draft's or an unlisted post's, leads
    nowhere, since it may filter none. The faces draw the
    filters in that order and the list's places are its tags among them,
    so no face works out where a tag leads. `compose` composes one for
    each tag, with the site, so no request composes; the web host draws
    each filter's formats inside the release's drawing the first time a
    request asks for one, once however many ask at once (`sync.OnceValue`),
    so its reader waits for that one page, never the site, and no release
    holds pages nobody reads: on 72 posts, 45 tags and 2 series, drawing
    them all with the site took 52 ms and 53 MB of allocations a snapshot,
    not 23 ms and 27 MB. A view of a tab and an older version of a post are
    drawn so too. Ways weighed: every filter drawn with the release, which
    doubles what each release holds for pages few read; the filter a field
    of every page, which every page written by
    hand would carry; a filter composed per request, a request that
    composes; the TUI filtering the list's buffer in place, a list no
    other face could name; a filter by series too, which repeated the
    series' group on the list by series.
- **The feeds** (amended 2026-11-24, FOUNDATION §5.4, Feeds) are the blog's
  and each series' with a part out, which `compose` composes with the site
  (`Site.Feeds`, `compose.Feed`): each its newest posts the lists name,
  twenty at most, the document of each post's current version, when the
  post came out and when that version did, the start of its `updated:` day
  in the post's own zone, never before the post (`compose.FeedPost`); a
  blog that lists no post has no feed. A feed is a target of its own
  (`document.Feed`), its address `routes.FeedPath`'s, so a post's link
  inside the site may lead to one, and a head names the feeds that follow
  its page (`Head.Feeds`), a series' first where the page shows the series,
  the blog's on the résumé too, which the page's head links for a feed
  reader to find. A feed and each post are named for good by a tag URI
  (RFC 4151), which `routes` writes (`Site.TagURI`) under the site's tag
  authority, the profile's `site.tag_authority`, which `routes.New` takes,
  and the path it is served at, a post by its number's,
  `tag:paran.in,2026:blog/12`, so neither the site's address nor a post's
  folder moving renames them. The media type of each format is named once,
  in `routes`. `face/feed` writes Atom through typed structs `encoding/xml`
  escapes, and takes each post's body from a `BodyWriter` the host hands
  it, `face/html`'s `FeedWriter`, which writes text inside a block as the
  page does, every address whole, and the blocks plain, with none of the
  page's own parts, since one face never builds on another. Ways weighed:
  a template, whose text could slip past the escaping; a library, a
  dependency for a few structs; a post's address as its id, which moves
  with the site; the page's article as the body, whose notes stand twice
  and whose buttons and numbers show in a reader as stray words; the
  summary alone, which a feed standing in for a newsletter cannot be.
- **Translations** (amended 2026-11-24, FOUNDATION §5.4, Translations; the
  owner's model). `content` loads one profile
  and an edition in each language it has words for,
  English's apart from the rest (`Snapshot.Own`, `Snapshot.Translations`),
  so no place in a list says which is English: that language's words, its series and the posts
  written in it, a translation with its original's number, tags and
  discussions and its own text, status, dates and revisions
  (`Post.Translation`). A language's tag is stored once, in its words;
  `Words.Translation` reads it as a page names it, none for English. A page
  names the language it is translated into (`Page.Translation`), as it
  names an older version (`Page.Revision`), so a target, a head and a link
  name a page in any language by one value; `routes` writes every address
  of a translated page in its language's folder, `/ru/blog/<slug>` and a
  feed's `/ru/blog.atom`, and reads a folder back only for a language the
  site is translated into, which `routes.New` takes from the snapshot.
  `compose.SiteOf` composes one site, its index and pages
  once, and a blog in each language (`Site.Own`, `Site.Translations`) by the code that composes
  the English, each with its frame in its words and its own lists, filters,
  posts, versions and feeds, all their links read among the pages
  of every language, so a post may link to a translation; `Check` holds
  every blog's links and addresses together. A post's head lists the
  languages its reader may go to (`Head.Languages`), the one read and each
  the lists name it in, which the page draws as its Switch, its `hreflang`
  alternates and `og:locale:alternate`, and the other faces as a line of
  links, and offers among its places (`document.PlacesOf`), each by its
  tag. A frame names its language once, as a page does, by its words
  (`words.Words.Translation`, `document.Untranslated` for the site's own),
  which each host keys its frames by and its list's groupings are worked
  out from (`compose.Groupings`). Every frame holds the one list of the
  pages `:e` opens in every language (`Frame.Pages`), so the page's `:e`
  and the TUI's open the same pages, and the page names each language's
  blog folder (`routes.Site.BlogFolders`). The hosts draw each blog in its
  own frame: the SSH host builds, once a release, the holdings every
  session shares from every blog's documents (`Blog.Served`) and each
  frame (`tui.Drawing.Frames`, `tui.HoldingsOf`), and the TUI lays
  a page out in its language's frame, opens a page of any language by its
  terminal name, which `routes.Site.BlogNamed` reads a language's folder
  off, and holds the blog's session in the language of the list it shows,
  a post read going where its head's language leads. Ways weighed: the
  language as a kind of page, which every switch over the kinds would name
  again for each kind; a `routes.Site` for each language, whose targets
  could name no page in another, so no Switch; a site and a snapshot per
  language, each carrying a copy of the profile, the series, an index and
  pages none but English has; every language read off a path by its form,
  which read `/de/blog` as a language the site has not; the faces reading
  the words of a document's language off it, which would carry the frame's
  words into every head.
  A translation names the text of its original it was made from (amended
  2026-11-24, FOUNDATION §5.4, A stale translation shows), `source:
  en@<hash>`, the hash of the original's version's text, its title, lead
  and body, the text a revision keeps (`Revision.text`), which `content`
  holds the source to: one of no form is a fault, and one that names any
  other text a warning, a fault of the content that refuses nothing, kept
  in the snapshot (`Snapshot.Warnings`), which `paranin check` prints and
  `paranin serve` logs, and the translation stale (`Post.Stale`). `compose`
  says so in the current version's head (`VersionOut.Outdated`), the site's
  words and the original's page and language, where the Switch offers the
  original, and each face writes it under the day, as it writes an older
  version's way to the newer. Ways weighed: the source as a hash of the
  file whole, which a status or a day changes; the note a version of its
  own kind, which every switch over the versions would name again for what
  is a version out.
  A series is read in each language (amended 2026-11-24, `Edition.Series`), its own
  words where its translation's file writes them, its original's where
  none does, so `compose` reads a blog's series as it reads its posts. The
  site's words in a language are its catalogue's alone, and they are not
  facts: `internal/words`, under every other part and reading no file,
  holds them as one typed value (`words.Words`), a field for each word,
  phrase and count under the key its catalogue writes it, which `content`
  hands each catalogue's document to decode and a face reads by its name.
  The decoding is strict: a key the site has no word for, a word left out
  or empty, a phrase with another count of places than its values, a count
  missing a form its language gives a whole number or holding one it never
  gives, each is a fault of its kind at its key and line, which `content`
  turns into a fault of the content. A phrase is a type for each count of
  places (`words.Phrase`, `words.PhraseOfTwo`), so a call fills it with as
  many values as it holds, which the compiler holds, and its decoding
  knows the count to hold the catalogue to; a count (`words.Count`,
  `words.CountOfTwo`) is written in each plural form the language's CLDR
  rule gives a whole number, which `words` reads from
  `golang.org/x/text/feature/plural` with the language's tag, depguard
  keeping x/text to `words` and to those two packages; and the months a
  day writes (`words.Months`), which the frame writes as `DESIGN.md` has a
  day (`Frame.Day`), for the page and the TUI alike. A new word is a field
  and a line in each catalogue; a new language, a catalogue. A word no face
  reads any more is found by its field's references (gopls), since no
  linter here reports an exported field unread; a gate that does waits on
  the owner's word. The frame is structure, the site's
  name, its sessions, the pages `:e` opens and the projects', and carries
  the words of its language whole (`Frame.Words`); its methods put words
  and structure together where every face does alike, a command's button,
  the way a terminal reaches a page, a day, the list's groupings, and no
  face copies a word out of it. The web host hands `face/text` the words
  with the site's addresses for the manual's headings, and draws the page
  of no page in a language's folder in that language's frame. Its cost:
  the binary grows by 0.36 MB. Ways weighed: a table of plural rules of
  our own, each language a grammar copied by hand and waiting on code; the
  words as keys of a closed set beside a map of texts, a word written in
  three places and checked by a decoder of our own; one phrase type
  carrying its count of places, which a call could fill with too few
  values; the series' words in the catalogue, which every catalogue would
  have to hold for every series; the manual's words in the document's
  head, which carries the frame's words into every head.
- **Text inside a block** is a tree of spans, a closed set too: emphasis,
  strong, a link, a highlight (`==result==`), a note and parts hold spans;
  text, code and a gap (`[text]`, still to fill) are leaves. A gap may sit
  inside a highlight, as the profile has it. The profile's marks and a post's
  markdown become the same spans, and a post writes a highlight where it
  defines a term.
- **Parts** are words that stand as wholes one after another (`Parts`): the
  author's title, what a project is made of, what tells about it, a role's
  technologies. Each face writes them with its own mark between two, by one
  routine of its own, and breaks a line only after a mark, never opening
  one; inside a part only where it is wider than its line, its mark kept on
  its last word. The role breaks only between its parts (owner, 2026-11-30).
  The mark is the face's; plain text, a record's or a fault's, writes
  `PartMark`.
- **A block of code is runs of kinds of word** (amended 2026-11-23): its
  text whole in runs, each one kind of a closed set, a keyword, a string, a
  number, a function's name, a type, a builtin, an operator, a variable, a
  comment, punctuation or plain, so a face colours each kind from the tokens
  and none reads a language. `compose` splits the text by chroma's lexer of
  the language, the highlighter Hugo uses, for the languages one table of
  `compose` names, each held by a test, since a lexer runs whenever a
  snapshot's posts are composed, at every load by `compose.Check`, in
  `paranin check` and on a reload, and again as the hosts draw the
  snapshot, and some never end on text they do not expect; code in any
  other language, or in none, is one plain run. Three languages are split
  by lexers of our own: chroma has no lexer for a log (`log`: a time, an
  arrow and a tree's marks) nor for an agent's session in a terminal
  (`session`: the human's line after `❯`, the agent's turns and tool
  calls after `⏺`, a call's result after `⎿`), and its HTTP lexer hands a message's body to
  any lexer chroma registers, past our table, so an HTTP message's head
  is read by ours and its body by the language its `Content-Type` names in
  the table. depguard keeps chroma out of every part but `compose`, and
  lets `compose` take its lexers alone. Its cost: the binary grows from
  18.4 MB to 22.2 MB, and `paranin check`'s peak memory from 13.2 MB to
  19.5 MB. Ways weighed: Shiki in the browser, which a reader without
  script, the manual and the TUI would never get; a lexer of our own for
  each language posts hold, a second highlighter to write and keep, taken
  for `log`, `session` and `http` alone; chroma's own HTML, drawing in `compose` in
  colours outside the tokens.
- **A footnote is a note where a line cites it** (amended 2026-11-22): a
  span holding its number, the order of the first citations, and its words,
  alike at each citation. A face sets it beside the line, as the page and a
  wide TUI will, or gathers the notes at the end (`document.NotesOf`), as
  markdown and the manual do and a narrow TUI will, so no list of notes is
  kept in step with the blocks. A note is one paragraph and cites no other,
  which the load holds a footnote to: a source set beside a line reads as a
  line, and a span holds no blocks. Ways weighed: a block of notes at the
  document's end, each citation a span naming its number, which keeps two
  lists in step and leaves a face that sets notes beside the line to find
  each one; a note holding blocks, which puts blocks inside a span.
- **A page's places are read off its document** (amended 2026-11-23): the
  places its command line goes to by name beside its tabs and the projects'
  pages, a post's headings and its series' other parts out, the posts out
  the blog's list names, its tags and their series (`document.PlacesOf`), as its tabs
  and notes are, so no list of places is kept in step with the blocks. A
  heading's section carries its anchor, which `compose` names once, by the
  heading's words, counted only where an earlier heading of the post took
  them, so an anchor holds whatever else the page comes to name alike
  (amended 2026-11-24); a series' group carries the series' name, and a post
  the list names its series' name. Every face reaches a section by that
  anchor: the page writes it as the section's id, and the TUI keeps the
  line it stands at. The page's own ids, its menu's, its hints', its
  paragraphs', open with a mark `SlugOf` never writes, so no anchor takes
  one. A widget carries its anchor too (amended 2026-11-24), which `compose`
  names once, by the widget's name, counted where an earlier widget of the
  post took it, which the page writes as the widget's id and a link inside
  the site may name, as a heading's: it opens with a capital, which no
  heading's anchor holds, and with no mark of the page's own ids. Way
  weighed: an anchor by the widget's place among the post's, which a widget
  written before it renames. The kinds of place are `document`'s words, and
  `compose` hands every face the pages `:e` opens in one list, by every name
  it reads, a post's number among them, each saying whether Tab offers it.
  A name two places share stands once where both lead to one place, as the
  post read and the list's own post do, and for each, by its kind, where
  they lead apart, as a tag and a series named alike do, or a heading
  named as a window, a project, a part, a version or the TUI's `help`
  (amended 2026-11-24); Enter goes to the one Tab chose, or runs the
  command the line names, or goes to the first. A place is no anchor, so
  none takes a count. Ways weighed: the places a field of the head, which
  kept a second list beside the blocks; each face naming its anchors,
  which named a heading twice and let the page rename one its own ids
  took; a heading's anchor kept clear of the page's other places, which a
  new part, project or version named alike renamed, breaking every link to
  it.
- **A period is a type**: a start and an end, each a known month, and the
  end may be current; the kinds of month are a closed set too. Each face
  writes a known month its own way (`2024`, `01/2024`); the end of what still
  goes on carries the site's word for it, `present`, which every face writes
  as it is. `document` imports nothing of `content`, so `compose` carries the
  months across.
- **A link names its target**: an address outside the site, a mailbox by
  its address, which a face may part at its at and `routes` writes under
  `mailto:`, a file served beside a page, a post's picture, by the page and
  its name, in any format (amended 2026-11-23), or a page of the site by its
  kind and slug, and the tab of it shown alone where it names one, with a format
  where the link names one (the CV as PDF, `index.md`, `llms.txt`), or a
  section of a page, by the page and the section's anchor, its own target
  beside the page (amended 2026-11-23), so a page stays the one value a
  head and a link both name. A section's anchor is the one a link names.
  A post's link inside the site, written as a path from the root, is read
  back into the page served at that path, or into a section of it, by a
  table of the served pages by their paths, which `compose` builds from
  the addresses `routes` writes, so no reading of a path is kept in step
  with `routes`. `content` reads each such link once, at the load, and
  keeps it by its node. `compose.SiteOf` composes a snapshot's pages for
  an audience, its lists, its frame and then its posts once, keeping the
  table, and every host draws on that one composition, which the store
  makes once a release, `compose.Check` on one for each moment it checks.
  Ways weighed: the anchor a field of the page, which every comparison of a
  page with a head's would have to leave out; `routes` parsing a path back into a page, a
  second copy of its paths; a list of the served pages made apart from
  their composition, a second account of which tabs a page has; the
  table built on its own and handed beside the documents, which composed
  the pages once for it and again for the hosts. The kinds
  of page are `document`'s type; `routes` builds on `document` and writes
  a target's address in each format (`/projects/claude-review`,
  `/projects/claude-review.md`, `/experience.md`, `/experience`,
  `/blog/<slug>#<heading>`), so the markdown face
  links to markdown and the TUI can open the page in a buffer. A tab is
  named by its title (`document.SlugOf`).
- **The islands' text is a document's too.** The extra of the vim mode
  (`:hire`) is a document, which the page
  draws on the server for the island to show. What no person reads comes
  typed: a widget's props, each widget's own type, and a record `compose` makes for JSON-LD
  and the sitemap's dates. No face imports `content`; depguard refuses it,
  from the first face on.
- **What lands when.** The head, the résumé's blocks and its spans (text,
  code, link, highlight, gap) land with `compose` and the résumé, and the
  site's word catalogue with them, since `compose` writes the first word of
  the site. The head's page lands with `routes`, its language (the tag of
  the words' catalogue, which a page's `lang` names) and its description
  with `face/html`, the CV among the ways with `face/pdf`; a link's
  format with the first link that names one, and a section of a page as a
  link's target with a post's links inside the site (2026-11-23); project
  pages and the index with `face/text`, the first face to serve them; the
  head's greeting with its redesign
  (2026-11-06), a project's tags and repository with its page
  there (2026-11-07), the entry's and the facts' kinds and the five
  sections with the owner's word (2026-11-15); the records for JSON-LD,
  the person's and a project's, with `face/html`, the feeds with
  `face/feed` (2026-11-24), and the sitemap's dates with the sitemap, a
  post's and a list's alone (`docs/SEO.md`, Crawling); a widget with
  the blog's first (FOUNDATION §8, step 8), drawn by every face with no
  script (2026-11-24), its props with the first island; the posts' blocks
  and spans, but the figure, and a post's head with the first post served,
  in the text faces (2026-11-22); the HTML face's and the TUI's drawings of
  them with each face's post, the figure with the post's pictures, in every
  face (2026-11-23); the
  blog's list with its page and its text faces (2026-11-23), the TUI's with
  its blog session.
- **`routes`** writes every address. A filtered view is the site's one
  address with a query, `/blog?tag=go` and `/experience?technology=python`
  (amended 2026-11-24, 2026-11-27), and `Filtered.Requested` reads a
  request's path and query into the address `Path` writes, by the one
  encoding both use, so the host only looks the address up: on a page a
  reader filters the filter the query names under its kind's key, every
  other key passed over; a filter named twice, an address no page has. An older version of
  a post stands in the post's folder by its revision's name, a day, its
  formats beside it, `/blog/<slug>/<date>.md` (amended 2026-11-24), and a
  picture by its name, which ends in its type's ending: neither reads as
  the other. A page says whether a search engine indexes it
  (`Page.OwnAddress`, `Head.Indexed`), which a filtered list and an
  older version do not, so the web host and the page read one rule. `compose` composes each older
  version of a post out with the site (`Site.Versions`), its links read
  among the pages served, a link to it among them, and the web host draws
  each the first time a request asks for it, as it draws a filtered list.
- **The layers**: `words`, the site's words as a typed value, and `atomicfile`,
  the write of a file whole that `content` and `assets` share, on nothing of
  ours, under every other part; `clients`, what counts as one client and as
  one allocation of clients, which the inbox rates letters by and the SSH
  host caps connections by, on nothing of ours; `typst`, Typst run on a face's template and
  its facts, on nothing of ours, under the faces that draw with it and kept
  from every part that knows no face; `content`, on `words`, `document`, `look`
  and `assets` (the page's build) at the foot, side by side, a face reading
  `words` and never `content`; `letter`, what a hirer's letter holds and
  how it is checked, with no file or network, on `content`, so the form
  and the inbox read one list of fields (owner, 2026-11-29); `routes` on
  `document`; `compose` on the foundation and `letter`, whose questions it
  asks, and on `routes`, through which it finds two pages at one address
  and reads a post's links inside the site back into targets; `alert`, the
  platform's alert contract, by which the inbox, the outbox and the release
  tell the owner of a happening or a problem, on nothing of ours; `outbox`, on
  the foot with `words`, on `alert` alone, which delivers what leaves the
  process, retrying a failed attempt until it takes or is refused for good,
  over a store its caller owns; `inbox`, which keeps a letter in its
  journal, each delivery a mark appended to it and a compaction its one
  rewrite, the one owner of what is pending, and has the outbox deliver it, on
  `letter` and `outbox`, beside `compose`, `routes` and the faces, which a
  host hands a way to it typed in `letter`; `indexnow`, IndexNow's
  pinger, on the same `outbox` and on `routes`, which names the site's
  host and key file, with the addresses it holds in memory, which a
  restart loses, since a crawler finds the pages through the sitemap all the
  same; `keepapi`, the private API between the site and the keep
  (ADR-0006), on `letter`, which it carries, and `indexnow`, whose
  refusals it answers by; the faces and `brain` side by side on
  those, no face on another; `release`, which loads the content, the build
  and what Typst drew as one snapshot, checks it, composes it and runs the hosts'
  drawings over it, on `compose` and `routes`, beside the faces and the
  inbox, none of which it reads nor they it; `hosting` over everything but
  the composition root (owner, 2026-11-29). depguard holds each
  border once its package lands (`.golangci.yml`).

### Rationale

- A snapshot swapped whole means no request sees content half loaded, and a
  bad push leaves the site as it was.
- With one document a test can hold the rule the first version kept by
  discipline: every fact of a document appears in every face. The HTML page
  differs from the TUI in layout and in its own words, never in the facts it
  shows.
- A head, typed periods and typed links keep faces from finding the name by
  position, and keep date formats and addresses out of `compose`, in the
  faces and in `routes`, which own them.

### Alternatives considered

- **A database for content.** Content is text people edit in git (D6);
  rejected. Runtime state (chat sessions, cost caps) gets SQLite with the
  brain.
- **Keeping an embedded copy as a fallback.** Two sources of the same facts;
  rejected.
- **The HTML résumé drawn from `content`'s types, `compose` giving it only
  the order of the sections**, as this ADR's first draft had it. Two paths to
  one page, and the HTML held to the facts by a test of its own; rejected.
- **The blocks of markdown alone**, the résumé written as headings, lists and
  paragraphs. The TUI's columns and the HTML layout would read the structure
  back out of text; rejected.
- **The islands' text from `content`, as the first version's client data
  carried it.** One text on two paths, and a face importing `content` that
  only a reviewer could tell from one that should not; rejected.

### Consequences

- The binary cannot start without a content folder; development points it
  at the repository's own.
- A face draws from documents and from `compose`'s records alone; the HTML
  face reads beside them the page's build (`assets`, ADR-0004), for the
  files its pages link, and chooses which entry each page links.
- A new kind of block or span is a change to every face, which the compiler
  and gochecksumtype point at.
- A month's shape is written twice, in `content` and in `document`, and so
  are a check's levels: the price of layers that stand side by side.

---

## ADR-0004 — Publishing, and the one front-end build

**Status:** accepted in part: publishing without a new binary, posts in this repository, the four statuses, one
format and translations later (D5–D8, D12) on 2026-11-01; the one front-end build on 2026-11-03 (D22); the
pipeline on 2026-12-06, Coolify building main's image at the owner's button. [FOUNDATION](FOUNDATION.md) §5.3 and §5.4.

### Context

Posts must go live without a new binary (D5), live in this public repository
(D6), carry a status (D7) and be written once for every face, the SSH TUI
included (D8). Their widgets are code, built by the page's toolchain.

### Decision

- **One format**: CommonMark with GFM tables, YAML front matter and widget
  blocks (a fenced ` ```widget Name ` block with its props as YAML, `alt`
  required). `paranin check` refuses anything else, raw HTML first.
- **Status**: `draft` (never shipped), `published`, `unlisted`. A
  `published` date in the future keeps a post a draft until then, worked
  out from the time, the site composed again as the post comes out
  (ADR-0003; tests hold it in `testing/synctest`; FOUNDATION §5.4,
  Status).
- **One front-end build**: one Vite build takes the site's entries and every
  post's widgets, and writes hashed files, one manifest and each widget's
  props as JSON Schema into the release folder. Go serves every front-end
  file from there and embeds none. Loading a snapshot checks the manifest
  holds every entry the pages name, the code of every widget a post shows
  (amended 2026-11-24, with the first island), and every post's props
  against their schema. Development runs `vite build --watch` into the
  same shape, so the strict CSP holds there too.
- **Props' schema** (amended 2026-11-24): a widget's schema is written once,
  in valibot, beside its component (`PageCache.props.ts`), which infers
  its props' type from it. A plugin of the build (`web/plugins/`) turns
  each into JSON Schema, draft 2020-12, written by the widget's name into
  `props.schema.json` beside the manifest, which names no such file, so the
  site never serves it. It refuses a schema by which a typo would pass, an
  object not strict, and a default, which no reader applies. `assets`
  compiles each schema as the build loads, by santhosh-tekuri/jsonschema,
  reading no schema from disk, and `release` holds every post's props to
  it, a fault at the widget's line. The island takes the props as they
  stand: the release held them already. Ways weighed: a parse in the
  browser, valibot in each widget's chunk to check props checked once;
  a schema in the component's module script, which the build would run
  Svelte to read; xeipuuv/gojsonschema, with no release since 2019, and
  kaptinlin/jsonschema and google/jsonschema-go, younger and before 1.0,
  where santhosh-tekuri's, at 6, passes the JSON Schema test suite of
  every draft but its optional tests.
- **Pipeline** (amended 2026-12-06, owner): a push to main runs CI's gates,
  `paranin check`, the types, the build and the image among them. A post
  goes live as the owner presses Coolify's Deploy button, which builds the
  image from main, its content, page and cards with it, and starts it
  (Deployment architecture). Rolling back deploys an older commit. The
  earlier proposal, rsync into `releases/<commit>/` and a SIGHUP, gave way
  to the image, which holds the release whole.
- **Translations**, when they come (D12): a file per language beside the
  original, an address per language under its prefix, `hreflang`, a status
  per translation, the original's hash in each to show a stale one, and word
  catalogues every face reads, there from `compose` on.

### Rationale

- Files in git published by CI, release folders behind a link, reload on
  SIGHUP keeping the old state and a language per subpath are each common
  practice ([FOUNDATION](FOUNDATION.md) §5.4 names
  where). What is ours is one post drawn in a browser, `curl` and SSH.
- One build and one manifest, so Svelte and the widget kit are built once,
  and a change to the islands ships like a post.

### Alternatives considered

- **Posts in a private repository.** Not needed: drafts being public is fine
  (D6), and one repository type-checks the widgets with the kit they use.
- **An admin screen.** Git is the editor.
- **Vite's dev server.** Its scripts come from another origin, which the CSP
  refuses, and it would be a second way of writing script tags.

### Consequences

- The image's build needs Node, Typst and Go on the server, which Coolify
  runs: no new binary written by hand does not mean no build.
- A broken draft fails the commit, since every post is checked.

---

## ADR-0005 — Typst for the PDF and the cards

**Status:** accepted (2026-11-01); amended (owner, 2026-11-25): the build
draws the cards and `cv.pdf`. [FOUNDATION](FOUNDATION.md) §5.2, D10.

### Context

The first version printed `cv.pdf` and captured `og.png` with headless
Chrome from a running server, by hand. Phase 5 makes a CV per job
description on request, and every page and post needs a card of its own.

### Decision

- **Typst** draws `cv.pdf`, the tailored CV and a social card per page and
  post, as PDF and PNG, with JetBrains Mono from the repository.
- **The cards are drawn by the build**, beside the page's (ADR-0004): a
  command of ours composes the site as a release would and has Typst draw
  each card into a folder of its own, which the release holds and
  `hosting/web` serves, each at an address that changes with what it shows,
  so a cache keeps it for good and a preview fetches a changed card anew.
  It draws a card for every page that will show a preview, a post dated
  later among them, which comes out on the clock with no build (ADR-0004);
  loading a snapshot checks each has its card, as it checks every widget
  has its code. CI draws them on every push; development keeps them as it
  keeps the page's build, by the same command watching. The server draws
  nothing and runs no Typst.
- **A card is a template and its facts**: the template, in Typst, lives in
  the repository and holds the look (`DESIGN.md`, Social cards); `face/card`
  hands it a card's facts as data, its title, its line, its day and series,
  its way in, written from the document model like any face's. Typst
  measures the words it sets, so the template, not Go, fits a title to its
  lines.
- `cv.pdf` is drawn by the build as the cards are (owner, 2026-11-25). A
  tailored CV is drawn on request by a bounded worker with a per-IP limit,
  and Typst, pinned in the runtime image, comes to the server with it.
- Typst is pinned in CI and in development; the command refuses another
  version. `internal/typst` holds the pin and the faces Typst reads, and
  compiles a face's template beside the design's tokens with its facts as
  data, so the cards and the CV run one Typst.
- The text of the PDF is checked by a test, as `pdftotext` checked it.

### Rationale

- One tool for PDF and PNG, with no browser in production or in the build.
- A card shows only what the content says, so it is a build's output, as
  the page's files are: the server reads a finished folder and builds
  nothing (ADR-0004), with no worker or cache for the cards or `cv.pdf`.
- A template is Typst written once and read as Typst; facts as data need no
  escaping of what an author writes into Typst's markup.

### Alternatives considered

- **Headless Chrome**, as the first version did: heavy for a request in
  production, and a browser in the path of every card. Rejected.
- **Drawing the cards with a Go image library.** Possible for cards, but the
  PDF would still need a second tool. Rejected.
- **The server draws the cards** when a snapshot loads, into a disk cache,
  by a worker, or on a card's first request into memory. Either puts Typst, a worker and a cache on the server for
  what the build can draw once. Rejected (owner, 2026-11-25).
- **Go writes each card's Typst markup**: every author's word escaped into
  markup, and the look split between Go and Typst. Rejected.

### Consequences

- A second program in the runtime image, with its version to pin; a new
  version can move the layout, so its text check and a look at the PDF come
  with every bump.
- Typst in every developer's setup, for the cards; a bump of it is looked
  at on the cards as on the PDF.

## ADR-0006 — The public site and the keep

**Status:** accepted (owner, 2026-12-05).

### Context

One process served the web, the SSH TUI and the contact form, and kept
the letters' journal and the Telegram bot's token. A break-in through any
reader's request reached every letter a hirer wrote and the token that
writes to the owner. The owner wants a break-in to the public part to
yield nothing, on one server (owner, 2026-12-05).

### Decision

- **Privilege separation**, as OpenSSH's privsep and qmail draw it: the
  **site** (`paranin serve`) serves the web, the TUI and the form, holds no
  letter and no token, and reaches nothing outside; the **keep**
  (`paranin keep`) holds the journal and the token, takes no connection
  from outside, and does all outbound work: Telegram and IndexNow. Both
  run on one server, as two containers of one image.
- **A private API** joins them: HTTP/1.1 and JSON over a unix socket, as
  Docker's own API is, its paths versioned (`internal/keepapi`):
  `POST /v1/letters` takes the fields, the offer and the client and
  answers the letter's outcome as JSON of its kind;
  `POST /v1/changed-addresses` takes the addresses alone a search engine
  should read again; `GET /v1/health` answers that the keep serves. A body
  is one JSON value, bounded, naming no field the API does not take. The
  site's client and the keep's handler share the one definition, and the
  most connections the client opens is the most the keep serves at once.
- **The keep is the one authority on letters**: it reads each, holds it to
  the rates and the cap on one wording, keeps and delivers it. The site
  checks nothing it hands on; a letter it judges a bot's by its reader's
  visit, which the site's record alone knows, it hands on not at all
  (the record of readers, owner, 2026-12-09).
- **The socket** is made by the keep at `PARANIN_KEEP_SOCKET`, mode 0660,
  in the group `PARANIN_KEEP_SOCKET_GROUP` names, the site's user's, so no
  other user opens it (`internal/hosting/keep`). The keep refuses to
  start where it cannot make it so, where another keep answers there, or
  where something else stands there; a socket a stopped keep left is
  replaced. The keep bounds each request's body, its times, and the
  connections it serves at once.
- **Which keep the site reaches is configuration**: with the socket named,
  the client of the API; without, a keep in process, the inbox and the
  pinger as before, so development and `paranin serve` alone work
  unchanged. A keep on another server is a third kind: a client of the
  same API over another transport, added by code. A site that names the
  socket refuses to start where it is also handed a variable of the
  keep's own, the letters' file or Telegram's, so no deploy leaves the
  token where the site reads it.
- **IndexNow** splits in two: `hosting/reindex` diffs the releases, which
  the site holds, into the addresses that changed, and hands them to a
  submitter; `internal/indexnow`, the pinger, sends them with retries.
  The pinger names the site's host and key file itself, from the site it
  is configured with: the keep's `PARANIN_SITE_ADDRESS`, or the release
  the store serves where it runs in process. It refuses an address on
  another host, or longer than an address may be (400), so a broken-in
  site cannot spend the key on another host, and holds one set of
  addresses, each once, at most IndexNow's 10,000 in one submission, past
  which it refuses more (503) until IndexNow takes what it holds. The key
  is public, served by the site at `/<key>.txt`, and both read it.
- **Failures**: a keep that is down answers a letter as not kept and the
  site serves on; the site starts without it and logs whether it answers,
  as no dependency gates a start. A reply lost after the letter was kept
  is mended by the reader's resend, which the inbox answers as sent and
  keeps once. Both sides come from one image, so their versions never
  skew; the versioned path is there for the day they might.

### Rationale

- What the public part holds is what a break-in takes: with no letter, no
  token and no route outward, it takes the content, which is public.
- A unix socket is reached only through the file system, so its mode and
  group are the whole of its access control, checked by the kernel, with
  no port to scan and no address to spoof.
- HTTP and JSON over the socket are Go's own `net/http` and
  `encoding/json`: no new dependency, and a body any tool can read.

### Alternatives considered

- **Two processes in one container**: one break-in to the container reaches
  both, and the container's file system holds the journal. Rejected.
- **TCP on the containers' own network**: an address any process in that
  network reaches, so its access is a token's or a certificate's to hold.
  Rejected.
- **gRPC**: a schema compiler and a dependency for three calls a JSON body
  carries. Rejected.
- **Encrypting the journal alone**: the process that reads the letters holds
  the key, so a break-in into it reads them all the same. Rejected.
- **Two servers**: the cleanest separation, at twice the cost. Declined by
  the owner (2026-12-05).

### Consequences

- The site holds nothing secret: its environment names the socket and the
  IndexNow key, which is public. A break-in to the site can still send
  letters through the keep, and names their client: the keep takes the
  client on the site's word, so the rates by client and allocation do not
  hold such letters. The cap on one wording holds them, and a ceiling on
  letters from everyone together, 300 an hour, ten times the busiest day
  of real mail, which refuses the rest as too many and logs an alert at
  Error the first time in its hour (owner, 2026-12-06); the alert reaches
  Telegram with the monitoring (`TODO.md`).
- A letter written while the keep is down is not kept; its reader is told
  so and may send it again.
- Between the socket's making and its chmod, its mode is the umask's; the
  socket's folder, the keep's user's and the shared group's alone (0750,
  Dockerfile), lets no other user reach it in that moment.
- The keep gives up the addresses it held for IndexNow in memory when it
  stops, as the notifier did; a crawler finds the pages through the
  sitemap.
- The keep is told the site's address by its own variable as well as the
  site by its profile; the two must name one site, or IndexNow is told of
  none of its addresses, each refused as of another host.

---

## System overview — one source, many faces

```
cmd/paranin
  hosting/web · hosting/ssh · hosting/reindex · hosting/keep
    face/html · face/text · face/feed · face/tui · face/card · face/pdf · release · inbox · keepapi
      compose · routes · indexnow
        letter
          document · content · look · assets
            words · typst · outbox
              alert
```

Each part builds only on those below it, as ADR-0003 draws them; what each
does is in the project layout below. A face draws documents and the site's
words in their language, and never reads the content they are made from,
nor the release a host hands it; `release`
stands beside the faces, on `compose` and `routes`, `compose` building on
`routes` to find two pages at one address. It composes each snapshot once
and runs over that composition every drawing a host registers on its store,
each drawn by a face, so the hosts bring the faces and the release
together. `face/pdf` prints the CV, which `hosting/web` serves at
`/cv.pdf`. `inbox` stands beside the faces as well, on `letter`, which reads
a letter against the content's offer, and `outbox`, which delivers it; a
host hands it each letter written, but one its record judges a bot's, and
draws what came of it. Run as the keep
(ADR-0006), the inbox and IndexNow's pinger serve the site through `keepapi`
on `hosting/keep`'s socket, and the site's hosts hand each letter and each set
of changed addresses to the API's client in their place. The parts still
to come land with their steps of [FOUNDATION](FOUNDATION.md) §8, where §5.2
places them: the brain beside the faces.

## Phase 1 component design (SSH TUI)

```
   ssh client ───TCP:23234────▶ ┌─────────────────────────────────────┐
                                │ internal/hosting/ssh (Wish)         │
                                │  middleware chain (outer→inner):    │
                                │   logging → recover → activeterm →  │
                                │   bubbletea.Middleware(open)        │
                                └───────────────┬─────────────────────┘
                                                │ per connection
                                                ▼
                                ┌─────────────────────────────────────┐
                                │ internal/face/tui (Bubble Tea)      │
                                │  a buffer of tabs for each document │
                                │  laid out once a size, painted once │
                                │  a theme and a search, from look    │
                                └─────────────────────────────────────┘
```

**Connection flow:** Wish accepts the TCP connection, runs the middleware chain,
and the Bubble Tea middleware starts a fresh `tea.Program` bound to that
session's PTY. The program runs The Elm Architecture: `Init → Update(msg) →
View` until the user quits, closes the session or disconnects: a session's
program ends with its channel. A connection opens one session, and a second is
refused; it ends with that session, or once it has started none in its time to
start one (SEC-5). The size of the terminal a client asks for, and each size it
changes to, is bounded as the session's requests come in, before
`charm.land/ssh` reads them, so no session draws a screen larger than the bound
(SEC-7); Wish forwards each change into the program as `tea.WindowSizeMsg`. A
session's input reaches the program at a reader's pace, its flood waiting in the
channel's window, and its environment takes only the variables the colour profile
reads, each once and short (SEC-7).

**Per-connection isolation:** each session gets its own model instance; a panic
in one session is contained, by Bubble Tea inside the program and by the recover
middleware around it, and does not affect others or crash the server. No
session's program answers the server's own signals: the server alone ends its
sessions on a stop.

## Phase 2 component design (web)

```
   browser, curl, agent ──HTTP──▶ ┌──────────────────────────────────────┐
                                  │ internal/hosting/web (net/http)      │
                                  │  GET, HEAD at the addresses of WEB   │
                                  │  own address: Accept, else agent →   │
                                  │    HTML | markdown | manual          │
                                  │  its .md, .txt; llms.txt, each built │
                                  │    file, the icon: one format each   │
                                  │  POST /contact: a letter read, to    │
                                  │    internal/inbox, answered as the   │
                                  │    contact page | JSON               │
                                  └──────────────────┬───────────────────┘
                                                     │ for each snapshot of
                                                     ▼   internal/release's store
                     internal/compose, internal/routes: documents, records,
                       the site's addresses; internal/assets: the build
                                                     │ handed to
                                                     ▼
                     internal/face/html (templ) · internal/face/text
```

- `cmd/paranin` runs the SSH and HTTP servers in one process over one
  `release.Store`, the content folder, the page's build and the drawn folder,
  reloads it on `SIGHUP`, and under `--watch` once a change in the folders
  holds still for a look (`release.Watch`), and stops both on `SIGINT` or
  `SIGTERM`.
- `hosting/web` registers its drawing on the store, which hands it each
  release's one composition before the release is served, and hands the
  documents and the build to the faces to draw. A request only reads the
  drawing, but for a filtered list, a view of a tab and an older version,
  each drawn once, the first time a request asks for it, and the page of no
  page, drawn for each request, since it quotes the path asked for.
- `face/html` draws each document with templ, in the build's stylesheet
  and running its script, with the frame round each page (`compose.Frame`,
  which holds the language's `words.Words`), and its record as JSON-LD, and the site's
  icon its pages link, in SVG and in PNG, a square of the name's gradient;
  `face/text` draws the markdown, the manual, `llms.txt` and its own page
  of no page. `routes` writes every address, the icon's among them.
- templ compiles the templates into Go, and no file is embedded. `web/`
  is the page's pnpm package: Vite builds it into `build/web` with a
  manifest (ADR-0004, D22); `internal/assets` reads the manifest and every
  file it names into memory, and `hosting/web` serves each at its path for
  a cache to keep for good, its name changing with what it holds. The
  site's script, `src/entries/site.ts`, is the build's one entry so far, the
  stylesheet among what it imports; `assets` works out once what a page
  includes for it, as Vite's guide to backend integration walks a manifest.
  The islands come with the blog's first widget. What `paranin draw`
  draws with Typst (ADR-0005), each page's card and the CV, stands in a
  folder of its own, `build/drawn`, with one manifest naming each page's
  card and the CV; `assets` writes that folder, taking away what the
  manifest names no more and refusing a folder that holds anything else,
  and reads every file the manifest names, refusing a folder with no CV or
  one that is no PDF; `hosting/web` serves each card at `/cards/`, kept for
  good as a built file is, and the CV at `/cv.pdf`, asked for again.
- Every answer tells a browser what it may do: a strict
  `Content-Security-Policy` and `nosniff`, set where every request passes.
- The contract between the server and its readers is [WEB](WEB.md): each
  address and what it answers, the headers, and what the page does in a
  browser.

## Project layout

```
cmd/paranin/main.go      # check the content, serve it with the build and what was drawn (both servers, IndexNow, the signals, the stop), or revise a post
cmd/paranin/draw.go      # draw the cards and the CV of the content with Typst, again as it changes under --watch, and hand them to assets to write
cmd/paranin/keep.go      # run the keep (ADR-0006): the inbox, Telegram and IndexNow's pinger served on its socket; and which keep serve hands letters to
cmd/paranin/health.go    # a part's health check: the site's web, its SSH handshake apart, or the keep's socket
cmd/paranin/publish.go   # copy the content a reader may read, every draft left out, which the image holds
internal/hosting/reindex/ # each address that changes, as a reload takes or a post comes out, handed to a submitter: the pinger, or the keep's client
internal/hosting/keep/   # the keep's socket, its mode and group, a stale one replaced, and the server of the private API on it, its bounds set
internal/keepapi/        # the private API between the site and the keep: its paths, the site's client, the keep's handler
internal/indexnow/       # IndexNow's key and its pinger: one set of the site's changed addresses, each once and bounded, sent and retried by the outbox
internal/hosting/ssh/    # Wish server construction, middleware, security policy
internal/hosting/web/    # HTTP: each page drawn once a snapshot, the format the reader's Accept ranks, else its agent (D21)
internal/face/tui/       # Bubble Tea model: a buffer per document, its tabs laid out and painted
internal/face/html/      # templ pages: each document, its record as JSON-LD, the page of no page, the icon
internal/face/html/clientdata/ # what the server hands the page's script beside the markup; tygo writes its TypeScript
internal/face/text/      # markdown, the manual for curl, llms.txt, the page of no page as text
internal/face/feed/      # what a machine polls: the blog's feeds in Atom, the sitemap, robots.txt
internal/face/card/      # a page's card: its facts from the document, drawn by internal/typst on the template beside them
internal/face/pdf/       # the CV as cv.pdf: its facts from the CV's document and the frame, printed by internal/typst on the template beside them
internal/compose/        # content → documents and their records
internal/routes/         # every address of the site
internal/inbox/          # a letter kept in its journal, then handed to the outbox for each adapter, each delivery a mark appended; a refusal no retry mends waits for the next start
internal/outbox/         # delivery over a store the caller owns: a worker and a queue for each adapter, waits that grow, a refusal that stops
internal/alert/          # the platform's alert contract: a happening told once, a problem fired, told again while it lasts and resolved, each a line of the log
internal/letter/         # what a hirer's letter holds and how each field is checked
internal/release/        # the content, the build and what was drawn as one snapshot: load and check, a card for every page a preview shows among it, the store that composes and draws each release before it swaps it in, the watch
internal/document/       # the face-neutral model
internal/content/        # the content folder: load, check; a post's markdown parsed once; take a post's revision, the one writer of the format
internal/atomicfile/     # a file of a folder written whole: beside it, then renamed over it
internal/clients/        # who a client is: the address a connection came from, the block of addresses that counts as one client, the allocation that holds it, and which HTTP client is a terminal's
internal/events/         # the record of what readers do: an event's envelope and its detail of each kind, the recorder that never waits, the sink of JSON lines
internal/visitors/       # the one place an address enters the record: the reader named for the day, placed by DB-IP's databases, their network's kind and their agent by the embedded tables, the address let go
internal/words/          # the site's words in one language, a field for each, decoded strictly from its catalogue
internal/look/           # what of the design a terminal draws by too, generated from design/tokens.yaml: its colours, lengths in cells, shares of the screen's height and counts; and its block fonts, written from design/letters.yaml
internal/assets/         # the page's build and what Typst drew, the cards and the CV: each folder's manifest and files, read and checked; the drawn folder, the one writer of its format
internal/typst/          # Typst at its pinned version, in the repository's faces: a template and its facts compiled to PNG or PDF, beside the design's tokens.typ
internal/fixtures/       # the shared fixtures, the content's and the build's, for tests alone
internal/fixturesite/    # where the fixture site stands, its folders and its day, read by the fixtures and by scripts/pages
scripts/tokens/          # the generator of internal/look, the page's tokens.css and Typst's tokens.typ, and its check
scripts/typst/           # Typst at the version internal/typst pins, its download held to its sha256
scripts/pages/           # the fixture site's pages as the server draws them, for the page's own tests
scripts/templates/       # templ's format and generated Go, checked or written
scripts/clientdata/      # the page's script's types of the client data, as tygo writes them, checked or written
scripts/coderules/       # the code rules no linter here holds
scripts/check_instruction_files.py  # claude-review's gate of the instruction files
scripts/cut_extrabold.py # the mail's ExtraBold, cut to a mail's characters from the face as released, checked or written
content/                 # the site's content: the profile, the site's words
design/fonts/            # the faces, each under its own licence, as released: those the site serves, the ExtraBold its cut is made from, and the TTF Typst reads, which reads no woff2
design/tokens.yaml       # the design's colours, lengths in cells, shares of the screen's height and counts, which internal/look and the page's tokens are written from, and the page's mixes of the colours, faces, text styles, other lengths, times and layers, which only the page takes
design/letters.yaml      # the block fonts, which scripts/tokens checks and writes into internal/look/fonts.go (`go generate ./internal/look`)
web/                     # the page: Vite, its stylesheet, the tokens' CSS; built into build/web
monitoring/dashboards/   # Grafana's Readers and Site's health, as Grafana exports them, which the platform provisions
deploy/fetches.yaml      # the files the host fetches into the IP data's folder: each one's URL, format and largest size
monitoring/totals.yaml   # the daily totals' LogsQL queries, which the platform runs each night over each day of the lines
Dockerfile               # the one image the site and the keep run: the page, the drawings, the binary, on distroless static
deploy/compose.yaml      # the site and the keep as Coolify builds them from main and deploys them: the build, users, the socket's group, volumes, bounds, runtime, health
deploy/compose.local.yaml # a local run of it: the image built here under its own name, runc, a port and folders of the developer's own
```

Each part is held to its layer by depguard (`.golangci.yml`, `.claude/rules/go.md`).

## Configuration

MVP reads from env with sane defaults (12-factor). With `PARANIN_KEEP_SOCKET`
set, `paranin serve` refuses the letters' file and Telegram's two
variables: `paranin keep` reads them, and both read the IndexNow key
(ADR-0006).

| Var | Default | Meaning |
| --- | --- | --- |
| `PARANIN_KEEP_SOCKET` | unset | the unix socket the keep serves the site at, and the site reaches it by; unset, `serve` keeps the letters and tells IndexNow in its own process, and `keep` refuses to start; a path where the keep cannot make the socket, or another keep answers, refuses the keep's start; set, `serve` refuses to start where `PARANIN_MESSAGES_PATH`, `PARANIN_TELEGRAM_TOKEN_FILE` or `PARANIN_TELEGRAM_CHAT` is set too |
| `PARANIN_KEEP_SOCKET_GROUP` | the keep's own | the group the keep gives its socket to, by name or number as chown takes them: the site's user's, so it alone of the other users opens the socket (mode 0660); a group there is none of refuses the keep's start |
| `PARANIN_SITE_ADDRESS` | unset | read by the keep alone: the address the site is served at, as its profile's `base_url` writes it, an origin of http or https; IndexNow is told the host and key file of it, and an address on another host is refused; with `PARANIN_INDEXNOW_KEY` set and this not, the keep refuses to start |
| `PARANIN_SSH_ADDR` | `localhost:23234` | SSH listen address |
| `PARANIN_SSH_HOST_KEY` | `.paranin/ssh_host_ed25519_key` | host key path (persisted, gitignored); the default is made when missing, and a path set here that holds no key refuses the start |
| `PARANIN_HTTP_ADDR` | `localhost:8080` | HTTP listen address |
| `PARANIN_INDEXNOW_KEY` | unset | the IndexNow key, 8 to 128 of `a–z`, `A–Z`, `0–9` and `-`: served at `/<key>.txt`, and IndexNow told each address that changes; none under `--drafts` |
| `PARANIN_MESSAGES_PATH` | `data/messages.jsonl` | the journal the letters written to the owner are kept in for a year while it has room, his alone (0600): a line for each letter with the adapters to deliver it and, once compacted, those that delivered it, and a line for each delivery made; full, its oldest letters an adapter delivered and none waits for go first, and a letter still to deliver never (owner, 2026-12-05), nor one no adapter delivered, as one kept while none ran |
| `PARANIN_IP_DATA` | `.paranin/ipdata` | the folder the record of readers reads its IP data from, as the host fetches them: DB-IP Lite's `dbip-city-lite.mmdb` and `dbip-asn-lite.mmdb`, each list of published addresses the table of agents names (`internal/visitors/agents.yaml`), and each list of a relay's addresses the table of networks names (`internal/visitors/networks.yaml`), iCloud Private Relay's, about 12 MB, held as some 14 MB of runs, read again within ten minutes of a change, each whole into memory; a file missing or refused leaves what was read before, or nothing, and refuses no start |
| `PARANIN_SALT_DIR` | unset | the folder the record of readers keeps the day's salt in, a file named by the UTC date, its owner's alone (0600), written whole and linked to its name, so the first written is the one every site of the day reads, and the days before's removed as a day's first reader comes, so a restart names a reader alike for the rest of the day; the host's memory (tmpfs), never a disk, so no salt outlives a boot; unset, the salt lives in the process's memory alone and a restart names the day's readers anew; a fault of the folder logs one warning a day and keeps that day's salt in memory, and refuses no start |
| `PARANIN_PROBES_PATH` | unset | the file the SSH face writes each probe to, a refused connection or a session that showed no page, as a JSON line of its time, address, kind and the user name it tried, for the host's blocker; its owner's to write and its group's to read (0640); past 8 MiB moved aside to `<path>.1`, replacing the one there; the host's memory (tmpfs), never a disk; unset, none is written; a fault writing it logs a warning at most once a minute and refuses no connection and no start |
| `PARANIN_TRUST_PROXY` | off | `1` counts a letter's rate by the client the proxy in front names last in `X-Forwarded-For`, which only a proxy the server sits behind may write; unset or empty trusts no proxy, and any other value refuses to start |
| `PARANIN_TELEGRAM_TOKEN_FILE` | unset | the file that holds the token of the bot Telegram delivers each letter by, read once at the start, the spaces and line ends round it cut, so no listing of the environment shows the token (systemd's `LoadCredential=`, a container's secret); a file that cannot be read or holds no token of Telegram's form refuses the start; the token never logged; set with the chat or not at all (owner, 2026-11-29) |
| `PARANIN_TELEGRAM_CHAT` | unset | the chat the bot writes each letter to; with neither set the letters are kept and delivered nowhere, which the log warns of (owner, 2026-11-29) |

No secrets in the repo. Future API keys (Phase 3+) come from env only.

## Deployment architecture

```
   ssh client ──TCP 22──────────────────────────▶ site  :2222  (the TUI)
                                                    │ unix socket, its folder 0750
   browser, curl ──80/443──▶ Traefik (Coolify) ──▶ site  :8080  (the web)
                             ends TLS, Let's Encrypt  │
                                                    keep  (no port: letters, token,
                                                           Telegram, IndexNow)
```

One Hetzner VPS runs Coolify, which builds and deploys `deploy/compose.yaml`
from main at the owner's Deploy button (owner, 2026-12-06): two
containers of one image (ADR-0006), each its own non-root user, the
socket's group the one both share. No Cloudflare stands in front (owner,
2026-12-05): DNS names the server, Traefik, Coolify's proxy, ends TLS with
Let's Encrypt, and no cache holds an answer whose format `Accept` chooses.

- **The image** (`Dockerfile`): the page built at its lockfile's tools, the
  cards and the CV drawn by Typst at its pin, a static binary at the
  toolchain `go.mod` pins, and the release they make checked, all on
  distroless's static image (Debian 13, `nonroot`): the binary, the
  content, the page's build, what Typst drew, and CA certificates, with no
  shell and no package manager. Every base is pinned by digest; distroless
  is signed keylessly and verified so. The build reads the commit alone
  (`.dockerignore`), and one commit builds the same files: `-trimpath`, no
  build id, and every time stamp inside from `SOURCE_DATE_EPOCH`, which
  Coolify passes none of, so it stays at the epoch. The layers' own stamps
  are the build's, so two builds of one commit differ in digest alone.
  Distroless rather than Chainguard's static image, whose free tier offers
  only its latest tag: distroless keeps a tag per Debian release, as free.
  The content it holds is what `paranin publish` copies, every draft left
  out (content's `Unpublished`), and the drawings and the release's check
  are made of that, so a public image holds no post its author has not let
  out.
- **The compose file** writes out every value that bears on what runs or
  where: the image and its build, the runtime, the published port and the
  host's paths. The site's service builds the image from the repository's
  root by the `Dockerfile`, named `paranin:main`; the keep runs that image,
  and neither is ever pulled (`pull_policy: never`), so the image is built
  once and no registry is asked for it: Coolify builds the services that
  have a build and pulls none whose image one of them builds. Coolify reads
  the file with Base Directory `/deploy` and Docker Compose Location
  `/compose.yaml`, as it resolves a relative path from the base directory,
  so the build's context, `..`, is the repository's root, as in a local
  run. No variable picks the image; the variables name no path and no
  power, the bot's chat and the public IndexNow key. A hand on Coolify's
  variables so changes no image, runtime or path. A local run builds the
  working tree as `paranin:local` and overrides the runtime, the port and
  the paths by `deploy/compose.local.yaml`, for development and its checks
  alone.
- **The site** serves the web on 8080, which Traefik alone reaches, by the
  domain Coolify names with Redirect HTTP to HTTPS off: plain http answers
  `curl` with the manual, and the site sends a browser to https itself
  (WEB.md). It trusts Traefik's `X-Forwarded-For`. The TUI listens on 2222,
  published as the host's 22; the host's own `sshd` moves to another port.
  The host key is a volume mounted read-only, made once on the host; a key
  missing refuses the start.
- **The keep** publishes no port. It holds the letters on a host folder of
  a noexec filesystem, a bind keeping the noexec a named volume's mount
  cannot ask for; the bot's token comes as a compose secret, a file read
  through `PARANIN_TELEGRAM_TOKEN_FILE`. Its memory is bounded by the
  journal's index alone: the index holds each letter's facts and where its
  line lies, never its words, which a worker reads from the journal for
  each attempt, and a load and a compaction read and write the journal a
  line at a time. With a full journal of 64 MB its heap stays near 12 MB,
  so its bound is 64 MB.
- **Both** run with a read-only root, every capability dropped,
  `no-new-privileges`, a small noexec `/tmp`, bounds on memory, processes
  and open files, `GOMEMLIMIT` under the memory's, and a restart after
  every stop, however many. Their runtime is gVisor's `runsc`, whose
  `--host-uds` lets the keep make its socket on the host and the site open
  it (set in Docker's `daemon.json`). Each has a health check,
  `paranin health site` or `keep`, run in its container: the site's web
  answers its root; the keep answers on its socket. The site's health is
  its web's alone, as Traefik routes the web to a healthy container alone
  and a flood that fills the SSH server's openings must not take the web
  out; `paranin health ssh`, a handshake with the site's own host key that
  opens no session, is a monitor's to run apart. The site has a network of
  its own with IPv6, so a reader's IPv6 connection keeps its address where
  Docker's proxy would hand it on as the gateway's, and its default route
  goes by that network, whose bridge the host lets start no connection;
  it looks no name up, and its resolver forwards to its own loopback,
  where nothing answers, as Docker's would ask the host's resolvers from
  the host's side of the firewall. The keep is not on it: it has a network of its own, IPv4 alone, which
  carries its default route and whose one way out is the host's egress
  proxy, at `host-gateway`'s address, which lets out Telegram's API and
  IndexNow's alone (`HTTPS_PROXY`); the proxy resolves those names, and
  the keep looks none up, as its resolver forwards to its own loopback,
  where nothing answers. They log to standard
  error, JSON lines off a terminal and text on one, and the site writes
  the record of readers to standard output; Docker's journald driver
  hands both to the host's journal, each line tagged by its service,
  never waiting on it, the oldest lines past a buffer of 4 MB dropped
  rather than a server stalled. The SSH face's log holds no address
  (owner, 2026-12-07): a session that showed the TUI is logged as it
  closes, by the name its record keeps it by, and how long it lasted.
  A refused connection, or a session that showed no page, is a probe:
  its time, address, kind and the user name it tried go as a JSON line
  to a file in the host's memory, which the host's blocker reads
  (`PARANIN_PROBES_PATH`), from a writer of its own, so no connection
  waits on it; past 8 MiB the file is moved aside, replacing the one
  before. The log sums the probes up once a minute while there are
  any, and once more at a stop: their counts by kind, the user names
  tried and the networks they came from, each past 32 names counted
  as others, and the requests the probe sessions refused, which write
  no line of their own.
- **The record of readers** (owner, 2026-12-06): the site records what
  each reader does on every face, a page read, any other answer by its
  status and kind, each answer of the web with how long the site took
  to write it (owner, 2026-12-07), a letter taken, a session over SSH,
  its pages, commands, searches, the form's steps, a copy and the
  theme, as JSON lines of flat keys (`internal/events`). A move says
  why it moved, to https or from a known address, and the page the
  reader ends on, as reading that page records it; a path the site
  does not serve is the asker's own text, and named by no page. The
  record never waits on the sink: a writer of its own hands the sink
  each batch, a count of what was written and what dropped is logged
  each minute even while the sink is stuck, and a stop waits for the
  sink 5 seconds at most (`events.StopGrace`). The record knows visits
  (owner, 2026-12-07), as gap-based sessionization does: the
  recorder's one goroutine, as it takes each event, stamps it with its
  reader's visit, so an event and its stamp never part and no second
  stream says a step twice. Each event says whether it is a step of
  its visit, the kind of the page it is on by the name the content's
  model gives it (`document.PageKind`), and whether that page has an
  address of its own, as an older version of a post has not
  (`document.Page.OwnAddress`), so a dashboard copies neither the rule
  of a step nor the paths of the routes. A visit is a
  reader's on one face, kept by the day's name on the web and by the
  session over SSH. It opens at a page read, a file fetched, never one
  fetched ahead, or an SSH session's opening, and closes after 30
  minutes with no act, at the end of the UTC day it opened in, at its
  session's close, or, cut, at the site's stop. Its close writes one
  event more, `visit.end`: its first event's envelope with no reader's
  name, its start and end, its entry and exit pages, its steps, whether
  a letter was sent, and a verdict, a person, a bot or unknown, worked
  out from its own events alone, so it can be worked out again from the
  stored events. Its agent can make it a bot on any face, and so can a
  letter of its withheld as a bot's; on the web so
  can the pace and the count of its steps, over SSH neither, as a step
  there is a key press. On the web so can a browser in a hosting
  provider's network, where programs run, as the approved design asks
  (infra's `docs/design/apps-and-security.md`, §4.2): a table the site
  embeds as data (`internal/visitors/networks.yaml`), written by hand
  from the record and the well-known clouds, lists hosting networks by
  their numbers, and companies' web gateways with networks of their own
  apart, Akamai's network for Private Relay among them; an address
  iCloud Private Relay publishes, a file of the IP data, is a relay's
  whoever's network holds it, and until that file is read every address
  of the networks that carry it is, so a file not fetched judges no
  person a bot. Cloudflare and Fastly carry programs beside Private
  Relay, so their other addresses are hosting: a person on Cloudflare's
  WARP, a commercial VPN, a
  gateway leaving from a cloud, as Prisma Access does, or a desktop in
  one, as AWS WorkSpaces and Azure Virtual Desktop, is judged a bot
  unless a person's sign comes. Two refinements are the site's own: a
  hosted browser is unknown where its visit bears a person's sign,
  another site or a page of this one that sent it, a campaign's link
  or a letter sent; and a visit that enters by `robots.txt`, which a
  crawler reads first, at the address the composition root hands the
  recorder, is a bot on any agent. Each event says its network's kind,
  as a later table can tell hosting again by `asn` but not an address
  a relay published. The site keeps at most 4096 visits open, and the
  moments of at most 100 steps of each; a visit of more steps is a bot.
  A letter is judged by its reader's visit before a host hands it on
  (owner, 2026-12-09), by the minimum fill time used against form spam:
  one sent sooner after the visit began than a person writes one, 2.4
  seconds, four presses on the quickest way, the contact page's form
  open at once, the mail taken from the browser's offer, the message
  pasted and sent, each after reading what to press, is a bot's, as is
  one that fills the field no reader sees, the trap. The time stands for
  the form's steps, which the page asks in the browser alone and the
  TUI's letter cannot skip. The page's script writes into the letter how
  it was written, in the form on any page and on the contact page alike,
  and a host believes it: a page open the least time at least, as a tab
  restored after the gap says, whose page opens a new visit; or a form
  come back filled, its fields holding text before any input on the
  page's load, as a reload, a discarded tab or a restored session says,
  which starts the page's time again. Either is never judged too soon,
  and a bot that runs no script says neither. The recorder answers the
  host from its visits, taking first the acts still waiting, a visit
  opened after the letter came not counting, and a host waits for it a
  second at most.
  On the web a reader with no visit open, back after the gap or not
  counted, is never judged so; over SSH every session has its visit, a
  reader not counted too. A network is never a reason. A bot's letter
  reaches no inbox: the host records `letter.withheld`, by why, and logs
  it, answers its sender as if the inbox took it, sent or refused for
  its problems, so a bot learns nothing, and its visit is a bot's. The
  trap alone let through a bot that leaves it empty; a captcha costs
  every person a step and loads a third party's script, which the page's
  policy refuses. What it lets through: a bot that posts with no page
  read first has no visit, nor does one that asks not to be counted, and
  both reach the inbox. What it may refuse: a person with no script whose
  tab comes back, by a reload or after the gap, the contact page's
  answers kept, who sends within 2.4 seconds; with the script, no person.
  No address is kept: the one place an address enters
  (`internal/visitors`) names the reader for the day by a keyed hash
  of their client's block and agent under a salt made each day, places
  them by DB-IP Lite's city and network databases (CC BY 4.0), knows
  their agent by an embedded table checked against the addresses its
  owner publishes, and lets the address go. The day's salt is kept in
  a file in the host's memory, never on a disk, so a restart keeps a
  reader's code for the day, and the day before's is removed as the
  new day's first reader comes (owner, 2026-12-07). The table names
  crawlers as data and chooses no format
  (owner, 2026-12-06); a terminal's HTTP client is told by the one list
  the web chooses the manual by (`internal/clients`). No text a client
  types is kept: not a letter's words, nor the name an SSH session
  connects by, nor an unlisted agent's name, nor the path of an address
  the site does not serve, nor a referrer's host given as an address,
  nor a campaign's value of any form but a word of small letters,
  digits and `._-`. A reader whose browser sends `Sec-GPC: 1` or
  `DNT: 1`, or whose SSH client sets `DO_NOT_TRACK=1`, has no name for
  the day and is recorded by agent alone, so their web events belong to
  no visit; an SSH session of theirs still carries its session's id and
  its visit, which group that session's acts alone and name nothing
  beyond it. The IP data are files of the host's folder
  `/srv/paranin/ipdata`, mounted read-only, which the host fetches (`deploy/fetches.yaml`),
  writing each beside its place and renaming it over it; the site reads
  each whole into memory and takes it only where it places a known
  address, keeping what it read before on any fault, so no write of the
  host's reaches a lookup. The site reaches nothing outside. No browser
  beacon, no cookie, nothing of a third party; the collector beyond the
  journal is the owner's own.
- **The dashboards** (owner, 2026-12-07): the site keeps its Grafana
  dashboards, Readers and Site's health, in `monitoring/dashboards/` as
  Grafana exports them, each by a fixed uid, reading the record of readers
  and the logs in VictoriaLogs by the datasource and the labels the
  platform's contract names. The platform copies the folder into a Grafana
  folder of the site's, read-only: a dashboard changes here, and one edited
  in Grafana is exported and committed. Beside them the site keeps the
  definitions of its daily totals, `monitoring/totals.yaml`: each a name and
  a LogsQL query the platform runs nightly over one UTC day of the site's
  lines and keeps 13 months as `paranin_daily_<name>`, none holding a
  reader's code.
- **The pipeline** (`.github/workflows/gates.yml`, job `image`): the image
  built on every run, as Coolify builds it, by the compose file's build, so
  a change that breaks it fails there. CI pushes nothing and holds no
  credential of a registry or of the server.
- **The deploy** is the owner's, by Coolify's Deploy button (owner,
  2026-12-06): Coolify clones main of the public repository, builds the
  image on the server with `docker compose build`, and starts both
  containers from it. Its application is set with Base Directory
  `/deploy`, the variables runtime ones alone, its injection of build
  arguments into the `Dockerfile` off, so the build is the commit's
  `Dockerfile` as written, and no preview deployments. Branch protection on
  main, changes by pull request alone, comes with the push to the remote:
  it is the guard against a stolen token pushing to main, since what main
  holds is what the button deploys.
- **What was given up** (owner, 2026-12-06): the image pushed to GHCR,
  signed by cosign with the workflow's identity, its SLSA provenance
  attested, and the host's own deploy verifying both before it deployed.
  A build from main by the server proves as much as that signature did:
  the signature said the workflow built main, which the server now does
  itself, and both trust what main holds. It also took a registry, a
  token of Coolify's API on the host and a script run as root.
- **The host**, as the owner's homelab builds it from cloud-init:
  Hetzner's firewall opens 22, 80 and 443 and the admin's `sshd` on 2222
  alone; the host lets no connection start from the site's network, whose
  bridge `deploy/compose.yaml` names, nor from the keep's but to its
  egress proxy, which tunnels to the names the platform's list of apps
  gives the keep and no other, nor from any container to the host
  itself, and bounds the new connections one address opens to the TUI a
  minute (SEC-6); gVisor's `runsc` with `--host-uds`; Docker's `userland-proxy`
  off, so a connection to the published port keeps its source however it
  comes; the letters' folder noexec, which under gVisor stops a binary but
  not a script, and the image has no interpreter; the token's file made
  with its owner; the host key made once and kept on the owner's machine
  too (SEC-10); journald keeping the logs 180 days; the IP data fetched
  each month and the crawlers' lists each day.

## Testing strategy

How tests are written, at which level and when they run: `.claude/rules/tests.md`. Every gate a
commit runs: `.pre-commit-config.yaml`.
