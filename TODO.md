# TODO

The order of work is `docs/FOUNDATION.md` §8; each item is one chunk, started on the owner's word. An item done is removed, not ticked off.

## The foundation

- A project's page as `DESIGN.md` draws it (owner, 2026-11-26): the projects' words from their READMEs, their links,
  details and clips, with the owner. A post beside a section, the blog's post tagged with the project, comes with the owner's first such post.
- The experience's words, its line and each role's technologies and description, and the line over the blog at its
  end, come from a talk with the owner.
- At 53.75 to about 60rem wide the foot line wraps to two rows, more than the command line's menu keeps back (`row_3`), so in a window under about 175px tall the menu's top row is cut. Keeping back the line's real height would need the script to measure it; rare enough to leave until a reader meets it.
- A tab's name keeps every letter of its title, so a site in another script serves its tabs at addresses in that script.
- A fault in a widget's props stands at the line YAML counts, which a body holding U+2028 or U+2029, a break YAML reads and markdown does not, sets a line or more past the line markdown counts: no check refuses either character.
- The blog (§8, step 8), as `docs/FOUNDATION.md` §5.4, D23 to D27 and `DESIGN.md` have it; its look was approved on 2026-11-22. Left to build for a widget, with the owner's first post, not before (owner, 2026-11-24): the window's room kept before the widget comes, which the widget's size gives (the page moves today as a widget comes alive); the page's language handed to a widget, its words in a typed table per language. `kit`'s controls, play, pause, step and a slider, wait for a look the owner picks.
- The widget size bound (`web/plugins/buildsize.ts`) leaves out a chunk only where all its modules are the named runtime, and no widget has been built yet: with the first widget, a test that the real build's runtime chunk is read as runtime, so a widget is not charged for it.
- The commit hook `content-check` runs `paranin check content` with no build, so neither a widget whose code the build lacks nor props its schema refuses fails a commit: only CI and the server refuse them.
- A widget's schema's `pattern`, which valibot's `regex` writes in JavaScript's dialect, is compiled by Go's `regexp`, so a lookahead or a backreference refuses the build as its load compiles it: the validator takes another engine (`UseRegexpEngine`), regexp2 among them, once a widget needs one.
- A Latte hue darkened to its least contrast is written into `design/tokens.yaml` by hand, so two tokens of one hue carry one value twice (`code_inserted` and `code_string`, `code_deleted` and `code_builtin`) and hand values drift (`error` `#d10e39` beside `code_builtin` `#d10d38`): the generator could derive the darkening from the hue, the ground and the least contrast, or a token name another's value.
- A picture drawn in dark ink with no ground of its own vanishes on the dark theme's ground: whether a picture gets a ground of its own, or the writer gives it one, is the owner's word.
- A letter typed in a search costs the TUI a few milliseconds on the largest terminal, 2.8 ms on a long post, as it paints the tab again, so a client flooding at the input's pace spends up to about half a core a session: SEC-7 of `docs/REQUIREMENTS.md` bounds what one connection costs, and SEC-6 how many connect, but at the cap on sessions (`sessionCap`, `cmd/paranin/main.go`) such a flood could ask for half a core for each. A cheaper search key, or a pace counted by what an input costs rather than by its bytes, is still to weigh.
- The TUI keeps one kind to a run, so emphasis inside strong text, or inside a post's highlight, takes the place of the bold (`internal/face/tui/words.go`, `read`): the words read in italics alone where the page draws them bold and italic.
- The content, changed together with the owner (§8, step 9).
- Hosting's rest (`docs/ARCHITECTURE.md`, Deployment): `X-Forwarded-*` trusted from Traefik's address alone, a prefix of peers the web trusts in place of one word, as the audit's F5 proposed; the keep's 64 MB bound measured again under `runsc` with a full journal, as gVisor's own kernel is charged to the container's memory; the host key's copy off the owner's machine, encrypted, in the backups' bucket (SEC-10); branch protection on main, changes by pull request alone (owner, 2026-12-06), the guard against a stolen token pushing to main, its form to settle with the owner, as one that binds him changes how main is merged; the files of the snapshot before kept served beside the current ones, so a page fetched before a reload finds its stylesheet and chunks after it (ADR-0003); the SEO of hosting (`docs/SEO.md`, At hosting).
- At hosting, with the monitoring: `paranin health ssh` run apart from the container's health check, which is the web's alone so a flood of the SSH server's openings never takes the web out of Traefik's routes.
- At hosting, with the monitoring: the ceiling's alert, the keep's Error line "the ceiling on letters from everyone refused a letter" (`ceilingAlertLog`, `internal/inbox/inbox.go`), sent on to the owner's Telegram, as the log alone holds it now (owner, 2026-12-06).
- The site's memory measured again under `runsc` with both IP databases read, beside the sessions' 1 GB.
- Site's health (`monitoring/dashboards/health.json`) shows the containers' memory against their bounds and their restarts once the platform's metrics carry them, a later step of the infra repository's `docs/design/apps-and-security.md` (§4.6, §14).
- The record of readers keeps its single events 180 days, by journald's retention on the host, and nothing beyond: the totals the owner's decision keeps after them, visits per page and day, per country and per kind of crawler, with no reader's code, are built nowhere. Once they run, the privacy notice (`content/notices/privacy.en.md`, Statistics) says they are kept.
- The record of readers, next (the infra repository's `docs/design/apps-and-security.md`, approved): a table of hosting providers' networks, as data, which makes a visit from one a bot.
- The record of readers writes on each event whether it is a step of its visit and the kind of its page (the résumé, the contact page, a post), so the dashboards (`monitoring/dashboards/readers.json`) stop copying what a step is from `actOf` (`internal/events/visits.go`), and the paths of the routes: the funnel's tabs and `/contact`, Top posts' `/blog/` without `/series`.
- Nothing moves the pins forward: the actions' commits in `.github/workflows/gates.yml`, the hooks' revs and Python packages in `.pre-commit-config.yaml`, the hashes of `.github/pre-commit-requirements.txt`. Dependabot for actions, pip, npm and gomod comes with the repository's remote, at hosting, since SEC-12 of `docs/REQUIREMENTS.md` asks for dependency updates in CI.
- Phase 3 (§8, step 11).

## Content

- The tests' Russian fixture writes the profile's English period and about choices inside Russian words of the form (the salary's hint, the questions): the period's and the about choices' words per language come with the owner's Russian content.

## The owner's

- The privacy notice's "Security logs" (`content/notices/privacy.en.md` and its Russian) says the server logs SSH connections with the IP address and user name, where the log holds no address and a probe's address goes to a file in the host's memory for its blocker; his text to write.
- The privacy notice's text on visits (`content/notices/privacy.en.md` and its Russian): what the site keeps of a visit, and that an SSH session not counted is still one; his text to write.
- On a phone the Switch's links stand 16px tall, under the 24px WCAG 2.5.8 asks for a target: the Switch's own shape, the list's groupings' too.
- For his real `ru.yaml`: CLDR's `one` takes 21, 31 and on as well as 1, so a count's `one` form reads for both, `все {} часть` as `все 21 часть`; and a day writes its month short, `15 нояб. 2026`, which his `months` may write whole, `ноября`.

- A published post whose `updated:` names a day still to come gives its feed an `<updated>` in the future, since the load reads no clock and nothing holds the day back: his eye, whether the check refuses such a day for a post out, or the feed waits for it.
- On the experience filtered by a technology a role it leaves out is told by its colour alone, `edge` (`DESIGN.md`, Position), so a screen reader hears every role alike, and the TUI tells it by colour alone too, against `.claude/rules/tui.md`, grey with sixteen colours, faint with none: a mark of form or words for it, drawn on a canvas for the owner to pick.
- In Latte the TUI's menu writes its kinds in `muted` on `quiet` at 4.05:1, under the 4.7 `muted` is held to over its grounds, among which `quiet` is not: another ground for the menu, or another ink for its kinds. His eye.

## Upstream

- `sessionContext` (`internal/hosting/ssh`) works round two faults: charm.land/ssh's `Session.Context()` is the connection's, not the session's, and wish's window loop (`bubbletea/tea.go:66-87`) reads its window changes without checking the channel is open, so it spins once a session closes. The type goes when either is mended.

- charm.land/ssh writes a session's window on each window-change (`session.go:412`) with no lock, while `Pty()` reads it: our `open` and wish's `MakeOptions` both read it as the session opens, and `go test -race` reports it. Reading the size from our own bounded pty-req would take away our read but not wish's, so the fix is upstream. Nothing here runs `-race` but the tests of compose and of the web host, in CI.

- ultraviolet's terminal reader gathers a bracketed paste with no bound until it closes (`terminal_reader.go`), so a paste never closed grows for as long as input comes: here our channel handler paces a session's input (`pacedChannel`, `internal/hosting/ssh`).
- charm.land/ssh keeps every variable of the environment a session is sent (`session.go:341`), however many and however long: here our channel handler takes only the colour profile's, each once and short (`checkedChannel`).


- Bubble Tea writes a panic it catches and its stack straight to standard error, and wish's middleware logs the error `Run` ended with through charm's own logger: neither takes ours. Our log holds a panic of the TUI's model (`internal/hosting/ssh`), but a panic in a command Bubble Tea runs reaches theirs alone. A way to hand Bubble Tea a logger, or a hook for the panic it catches, would make slog the one log ADR-0001 asks for.
- claude-review's `scripts/check_instruction_files.py` takes a word for a path by `/` or by a suffix it knows, and `.go` is not among them: a bare `main.go` in a rule is never checked. Proposed there; copied back here whole.
- The same script finds a file by the file system, ignored folders included: on the owner's machine `**/*_test.go` was matched by the old tree's tests before this repository held one. Asking git for its files would match only what a clone has.
