# Changelog

Nothing has been released. The site is being rebuilt on the foundation of `docs/FOUNDATION.md`; the first entry comes with the first change a visitor can see.

## Unreleased

- A letter sent less than three seconds after its reader's visit began, on the web or over SSH, is judged a bot's, as one that fills the trap field is: it never reaches Pavel, its sender sees what a delivered letter's sees, and the record of readers writes it as `letter.withheld`, by why, its visit then a bot's. A reader with no visit open, back after a gap or not counted, is never judged so.

- In the TUI a post's picture is an image block: a frame like code's, `image` in its top edge, the alt text and the picture's whole address inside. j and k choose every link of a post as lynx does, its head's and its panes' too, j scrolling a line where no link is in sight below; Enter or a click opens a link to a page of the site and copies the address of any other to the reader's clipboard, the command line saying what was copied. A block of code is a stop too, and copies its code as written. A link in a post's text is underlined.

- A project's page ends with the blog's series about it: the series' title and a link to its group on the list by series, then its parts out as the blog's tiles, newest first, each with the releases of the project it covers, first to last; in the TUI, the markdown and the man page as well. A series names its project, `project:` in its file, and a post the releases it covers, `releases:` in its front matter; the content's check refuses a project the profile lacks or one with no page, and releases where no series about a project holds the post.

- On a phone the experience tab draws no career line: the current role's dates are in the accent's text colour. A role's company, title and dates are one block, then its points, the description's line and the technologies it worked with, in small muted text, each half a row apart, the role with half a row of air above and below; the technologies put forward at the top run on joined by dots, wrapping between two names.

- On a phone a post's text starts at the head's edge and shows no paragraph's number; an address still reaches its paragraph. A row of code breaks after a path's slashes and never after a comment's bare mark; on a phone the spaces that set a line's trailing comment in a column close up to one, so the comment's words follow the code on its row.

- A post's diagram and chart on the page: a name or a label stands in the middle of its row in every browser, Safari's among them, set on the face's own baseline; a message's label stands right over its arrow with a row of air under the arrow, and a message to itself loops a row under its label. Each shrinks to its room down to three quarters of its size, its text then 10.5 pixels at the browser's default, past which it scrolls; where its room is narrower than the column's room at three quarters, as on a phone, it stands laid out again for a phone's column. A comparison's diagrams shrink the same way.

- On a phone a post's table that names its columns stays a table, in the small text, where its text fits the phone's room, and folds where it does not; a folded row's first cell, which names the row, is bold with no column name over it. A table of two columns of phrases or of a few short values stays, one of three columns of phrases folds.

- The keep reaches Telegram's API and IndexNow and nothing else: it has a network of its own, whose one way out is the host's egress proxy, which lets out those two names alone, and it looks no name up itself. Neither does the site: Docker's resolver answers neither of them a name outside, under any runtime.

- The daily total of readers counts people: crawlers, assistants, previews, monitors, libraries and automation are left out of it, and the total of readers per kind of agent still lists every kind.

- The record of readers knows the platform's outside probe, `platform-outside-probe`, as a monitor named Platform probe, so its 4320 views a day are not one unknown reader.

- The record of readers says why the web moved a request, to https or from a known address, and the page of the site's own the move concerns, never a path the site does not serve; the Site's health dashboard counts the moves by both in a Moves panel, and its Answers by status links to the Security dashboard's Paths, where the 404s' paths are.
- The Site's health dashboard has a Containers row: each service's memory against its bound and the bound itself, its processor time, and its restarts over the range, from the platform's container metrics.
- The files the host fetches for the record of readers are named in the repository, `deploy/fetches.yaml`: DB-IP Lite's databases, the crawlers' published addresses and, new, the exits of Apple's iCloud Private Relay, each with its URL, its format and its largest size, for the platform to fetch daily.
- The site defines its daily totals, `monitoring/totals.yaml`: pages read per page, country and kind of agent, what crawlers were answered, readers and visits per day and verdict, none holding a reader's code, for the platform's nightly job to keep 13 months.
- The privacy page says what the site keeps now: visits and the answer time, the day's code made of the address and kept in place of it, what Do Not Track and Global Privacy Control leave out, the SSH face's log without addresses, the probes' and the web's errors' addresses in the server's memory alone and coded before they leave it, and the owner's home server, which collects the statistics and the logs.
- Each event of the record of readers says whether it is a step of its visit, the kind of its page, the résumé, a post, the contact page, and whether the page has an address of its own, as a post's older version has not; the Readers dashboard reads them in place of its own copies of the site's rules.
- The record of readers judges a visit a bot's where it enters by `robots.txt`, or where its browser comes from a hosting provider's network, by a table of such networks in the site, unless a person's sign comes, another site or a page of this one that sent it, a campaign's link or a letter, when the site cannot tell; an address iCloud Private Relay publishes, and a company's web gateway, count as no hosting. Each event says its network's kind.
- Two Grafana dashboards, in `monitoring/dashboards/`: Readers, people apart from bots, where they come from, what they read, their paths and the way to a letter; and Site's health, errors and warnings, letters taken, kept and delivered, events dropped, and the answer time.
- The SSH face logs no address: a session that showed the TUI is logged by its name as it closes, and a probe's address goes to a file in the host's memory for its blocker, the log summing the probes up once a minute.
- The day's salt of the record of readers is kept in a file in the host's memory, so a deploy keeps a reader's code for the rest of the day; the day before's is removed as a new day begins.
- The record of readers says how long the web took to answer each page and file it records, in microseconds.
- The record of readers knows visits: every event of a reader's visit carries its id, an event over SSH its session's too, and a `visit.end` event says where the visit entered and left, its steps, its length and whether a person or a bot read it, or that the site cannot tell.
- The first post, «Agents that pay», published in English and Russian, with its series; the site speaks Russian too: its words, `content/i18n/ru.yaml`, and the privacy page in Russian.
- The site has a network of its own, which the host lets start no connection; the keep leaves it and finds names by two public resolvers, as under gVisor Docker's own resolver answers nothing, so its letters reach Telegram.
- The site sends `Strict-Transport-Security` for a year on its answers that came in by https, so for that year a browser tries it by https alone.
- A privacy page, `/privacy`, in every face and in each language the site has words for, says what the site keeps of its readers and its letters; the contact form on the web page, `:e privacy` in the terminal and on the page's command line, and `llms.txt` lead to it, and no search engine indexes it.
