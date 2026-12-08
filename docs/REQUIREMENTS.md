# Requirements

Scope of this document: **Phase 1 — the SSH TUI.** Later phases are sketched in
[ROADMAP](ROADMAP.md) and will get their own requirements when started.

Each requirement has an ID and a priority:
- **[MVP]** — in the first working version.
- **[v1]** — required before going public on `paran.in`.
- **[later]** — desirable, not blocking v1.

---

## 1. Purpose & success criteria

`paranin` presents the author's professional profile as an interactive terminal
UI reachable over SSH. Success for Phase 1:

- A stranger can run `ssh paran.in`, with no setup, and explore a polished,
  responsive TUI of the author's background.
- It is memorable enough to be a differentiator for recruiters/engineers.
- It is safe to expose publicly (see §5).

## 2. Personas

- **P1 — Technical evaluator.** Engineer / eng-manager / technical recruiter who
  tries `ssh paran.in` out of curiosity. Wants fast, clear, navigable info.
- **P2 — The author (dogfooding).** Runs locally, edits content, iterates.
- **P3 — The adversary.** Bots and randoms scanning the open port. *Not a user* —
  but the driver of §5. Assume hostile, automated, and high-volume.

## 3. Functional requirements

### 3.1 Access & connection
- **FR-1 [MVP]** Anyone can connect anonymously over SSH; no account, password,
  or pre-shared key required. Any/empty credentials are accepted for the purpose
  of establishing the session.
- **FR-2 [MVP]** The server only ever presents the TUI. Shell, command exec,
  SFTP/SCP, and port/agent/X11 forwarding are **not** offered (see §5).
- **FR-3 [MVP]** A connection without a usable interactive terminal (PTY) is
  rejected gracefully.
- **FR-4 [v1]** Bind host/port/host-key path are configurable via environment.

### 3.2 Navigation & content
- **FR-5 [MVP]** On connect, the user sees a home view with a navigable menu of
  sections: **About, Experience, Projects, Skills, Contact.**
- **FR-6 [MVP]** Keyboard navigation: `↑/↓` and `j/k` to move; `enter` to open a
  section; `esc` to return home; `q` / `ctrl+c` to quit; `?` toggles help.
- **FR-7 [MVP]** Section content is rendered from a single `content` source of
  truth, not hardcoded into views.
- **FR-8 [MVP]** Long content scrolls within the view.
- **FR-9 [v1]** Contact section exposes real, public contact channels (site,
  GitHub, email) and is easy to copy/read.
- **FR-10 [later]** A `cv` / download affordance (ties into Phase 5).
- **FR-11 [later]** A `chat`/`ask` command (ties into Phase 3/4).

### 3.3 Presentation
- **FR-12 [MVP]** The UI is styled (color theme, layout) and uses the alternate
  screen so it restores the user's terminal on exit.
- **FR-13 [MVP]** The UI adapts to the terminal size and to live window resizes.
- **FR-14 [v1]** Graceful degradation on limited terminals (low/no color);
  remains readable without truecolor.
- **FR-15 [v1]** A visible footer/help line shows the key bindings.

### 3.4 Operability
- **FR-16 [v1]** Structured logs for connect/disconnect and errors.
- **FR-17 [v1]** Clean startup and graceful shutdown (drains/【closes sessions).

## 4. Non-functional requirements

### 4.1 Performance
- **NFR-1 [MVP]** Time-to-first-render after connect is effectively instant
  (< ~200 ms on a normal connection); rendering uses the v2 renderer.
- **NFR-2 [v1]** Input-to-redraw latency is imperceptible for navigation.

### 4.2 Scalability & resources
- **NFR-3 [v1]** Handle a realistic burst of concurrent sessions (target: ≥ 100)
  on a small VPS without degradation.
- **NFR-4 [v1]** Bounded memory/goroutines per session; no leaks across the
  lifetime of the process (sessions fully cleaned up on disconnect).

### 4.3 Availability
- **NFR-5 [v1]** Single-host best-effort availability; a crash in one session
  never takes down the server (panic isolation). Each container is
  restarted after every stop, however many (`deploy/compose.yaml`).

### 4.4 Usability & accessibility
- **NFR-6 [v1]** Works across common SSH clients and terminals (incl. mobile
  clients like Termius), and across window sizes down to ~80×24.
- **NFR-7 [later]** Keyboard-only operation throughout; consider a plain/low-fi
  mode for screen readers and constrained terminals.

### 4.5 Maintainability & learnability
- **NFR-8 [MVP]** Idiomatic, well-organized Go (`gofmt`, `go vet` clean);
  separation between `server`, `tui`, and `content`.
- **NFR-9 [MVP]** Because a goal is *learning Go*, code favors clarity over
  cleverness and is commented where it teaches a Go/TUI concept.
- **NFR-10 [v1]** Unit tests for TUI logic and content; CI runs build/vet/test.

### 4.6 Portability & cost
- **NFR-11 [v1]** Ships as a single static binary; containerizable; runs on a
  small (cheap) Hetzner VPS.
- **NFR-12** No paid third-party dependencies required for Phase 1.

### 4.7 Privacy
- **NFR-13 [v1]** Anonymous by design; collect the minimum. If connection
  metadata (IP, key fingerprint, timestamp) is logged, it is for operational/
  security purposes only, documented, and retention-limited. The record of
  what readers do keeps no address, no text a reader types and no SSH
  user's name: a reader is named for a day alone, and not at all where
  they ask by `Sec-GPC`, `DNT` or `DO_NOT_TRACK` (owner, 2026-12-06)
  (docs/ARCHITECTURE.md, The record of readers; `internal/visitors`).

## 5. Security requirements & threat model

### 5.1 Trust model
The server is **public, anonymous, and faces wholly untrusted clients** (P3).
Every connection is potentially hostile and automated. The guiding principle is
**"kiosk, not a shell": deny everything except rendering the TUI.**

### 5.2 Assets to protect
- The host machine and its OS (no code/command execution by visitors).
- The server process availability (resist DoS).
- The SSH **host private key** (integrity/confidentiality).
- The **letters** hirers write to the owner, and the **Telegram bot's token**
  that delivers them (confidentiality): the keep's alone (SEC-17).
- Author/visitor data minimization (privacy).

### 5.3 Threats → controls

*Holds* says whether the code meets a requirement and where to read how. A
bound's value and its reason are its constant's, named there.

| ID | Threat (STRIDE) | Requirement | Holds | Priority |
| --- | --- | --- | --- | --- |
| **SEC-1** | *Elevation* — escape TUI to a shell / run commands | Serve the TUI alone: no shell, exec, SFTP or subsystem; a command a client sends is never run | Yes: `internal/hosting/ssh` | [MVP] |
| **SEC-2** | *Elevation* — tunnel via the SSH connection | No TCP/IP forwarding, local or remote, no X11, no agent forwarding | Yes: the server opens `session` channels alone and none to the client, and refuses a request for remote forwarding. The session refuses `x11-req`; `charm.land/ssh` accepts the agent's request, which opens nothing | [v1] |
| **SEC-3** | *DoS* — automated probes without a terminal | Require an active PTY; reject otherwise | Yes: `activeterm` (`internal/hosting/ssh/ssh.go`) | [MVP] |
| **SEC-4** | *DoS* — crash via malformed input/edge case | A panic ends its own session, never the server | Yes: `recovering` and `watchedModel` (`internal/hosting/ssh/ssh.go`); ARCHITECTURE, Phase 1 | [MVP] |
| **SEC-5** | *DoS* — idle/slowloris connections hold resources | Close a connection that starts no session in time, its handshake counted, and a session idle too long or open too long | Yes: `openingTimeout`, `sessionIdleTimeout`, `sessionMaxTimeout` (`cmd/paranin/main.go`); ARCHITECTURE, Phase 1 | [MVP] |
| **SEC-6** | *DoS* — connection floods | Per-IP concurrent-connection cap + global max sessions; connection rate limiting | Yes: the host's firewall bounds the new connections one address opens a minute (ARCHITECTURE, Deployment); before its handshake a connection is refused past its client's open connections (`clientConnectionCap`) or those not yet in session (`clientOpeningCap`), past its allocation's open connections (`allocationConnectionCap`), and past those of every client not yet in session (`openingConnectionCap`, sized by the descriptors); as it starts its session, past the sessions open at once (`sessionCap`, `cmd/paranin/main.go`, sized by memory). A client and its allocation are as `internal/clients` names them. `internal/hosting/ssh/admission.go` | [v1] |
| **SEC-7** | *DoS* — resource exhaustion (memory/goroutines) | Bound what each session takes: its terminal's size, one session a connection, its input's pace, the line typed, its environment; leave no goroutine once it closes | Yes: `widestTerminal`, `tallestTerminal`, `inputRate`, `inputBurst`, `colourVariables`, `longestColourValue` (`internal/hosting/ssh/channels.go`), `typedLimit` (`internal/face/tui/keys.go`), the goroutines in `internal/hosting/ssh/ssh_test.go`; ARCHITECTURE, Phase 1 | [v1] |
| **SEC-8** | *Tampering/EoP* — host compromise blast radius | Run as **non-root**, least privilege; dedicated user; container/systemd sandboxing (`NoNewPrivileges`, read-only FS, etc.); host firewall | Yes: the host's firewall lets the site start no connection (ARCHITECTURE, Deployment); the public site runs apart from the keep, which holds what is worth taking (SEC-17), each a container of its own non-root user with a read-only root, every capability dropped, `no-new-privileges`, bounds on memory, processes and files, under gVisor's `runsc`, on an image with no shell (`Dockerfile`, `deploy/compose.yaml`) | [v1] |
| **SEC-9** | *Info disclosure* — leak host FS / env / secrets via UI | UI renders only `content`; never reflects server FS/env; no secrets in process env beyond what's needed | Yes: the server reads from its environment its addresses, the host key's path, the IndexNow key, the letters' file, whether to trust a proxy, Telegram's chat, the keep's socket, and the path of the file that holds its bot's token, the one secret, which the environment never holds and no log or error writes; where the keep's socket is named, the site reads neither the letters' file nor Telegram's (ARCHITECTURE, Configuration) | [v1] |
| **SEC-10** | *Spoofing* — host-key churn erodes client trust (TOFU) | Persist a stable ed25519 host key on a fixed path; back it up; never commit it | Yes but the copy off the owner's machine (`TODO.md`): `PARANIN_SSH_HOST_KEY` (ARCHITECTURE, Configuration), made once on its volume, a copy on the owner's machine | [v1] |
| **SEC-11** | *DoS at network edge* — volumetric attacks on SSH port | Hetzner Cloud Firewall; `fail2ban`/throttling; no proxy stands in front of plain SSH (ARCHITECTURE, Deployment) | Yes: Hetzner's firewall opens the site's ports and the admin's alone, and the host's bounds each address's new connections (SEC-6; ARCHITECTURE, Deployment) | [v1] |
| **SEC-12** | *Tampering* — supply-chain / vulnerable deps | Pin versions; run `govulncheck` and dependency updates in CI | Yes but the updates, which come with the repository's remote (`TODO.md`): `go.mod`, `web/pnpm-lock.yaml`, `.github/workflows/gates.yml`, `.pre-commit-config.yaml`; the image's bases pinned by digest, the image built by Coolify on the server from main at the owner's Deploy button, with no registry and no credential of the server in CI, and branch protection on main, changes by pull request alone, which comes with the push, as the guard against a stolen token pushing to main. No signature of the image is verified any more (owner, 2026-12-06): a build from main by the server proves as much as a signature of the workflow that built main did (`docs/ARCHITECTURE.md`, Deployment) | [v1] |
| **SEC-13** | *Repudiation* — no audit trail for abuse | Structured logs of connects/disconnects/errors with timestamps (privacy-limited per NFR-13) | Yes: each session that showed the TUI as it closes, by its name, with how long it lasted, and its refused requests once; each probe, a connection refused with its kind (a second session, a subsystem, no session started in time, a handshake that failed, a cap passed, an address and port open already) or a session that showed no page, written with its time, address, kind and user name to a file the host's blocker reads (`PARANIN_PROBES_PATH`), and summed up in the log once a minute and at a stop by kind, user name and network, with no address (owner, 2026-12-07) (`internal/hosting/ssh/ssh.go`, `channels.go`, `admission.go`, `probes.go`) | [v1] |
| **SEC-14** | *Tampering* — secrets leak via repo | No secrets in git; `.gitignore` covers keys/.env; config via env | Yes: `.gitignore`, and the `detect-private-key` hook (`.pre-commit-config.yaml`) | [MVP] |
| **SEC-15** | *Tampering* — a client's text forges lines of the log | A client's text reaches the log quoted and cut short | Yes: a user name a probe tried, cut to `longestLoggedText` (`internal/hosting/ssh/ssh.go`), quoted by JSON in the probes' file and, as a key of the minute's sum, by slog's handlers, text on a terminal and JSON off one (`cmd/paranin/main.go`); the record of readers cuts each value short (`longestValue`, `internal/events/lines.go`) | [v1] |
| **SEC-16** | *Tampering* — a value of the content acts on a reader's terminal or browser | No value of the content holds a character a terminal or a browser acts on rather than shows | Yes: every load of the content, `paranin check` among them (`internal/content/characters.go`) | [v1] |
| **SEC-17** | *Info disclosure/Tampering* — a break-in to the public site takes the letters and the bot's token | The public site holds no letter and no token and reaches nothing outside; the keep holds them, takes no connection from outside, does all outbound work, and alone reads a letter | Yes: two containers, the site's network one the host lets start no connection, the keep's one whose one way out is the host's egress proxy, which lets out Telegram's API and IndexNow's alone (ARCHITECTURE, Deployment); `paranin keep` and the site's client of its socket, mode 0660 in the site's group; a site handed the keep's variables refuses to start; the keep tells IndexNow of no host but the one it is configured with, and holds a bounded set of addresses; the letters a site broken into may still send, naming any client, are held by the cap on one wording and a ceiling on everyone's, 300 an hour, which alerts the first time in its hour it refuses (owner, 2026-12-06) (ADR-0006; `internal/keepapi`, `internal/hosting/keep`, `internal/indexnow`, `internal/inbox/recent.go`) | [v1] |

### 5.4 Explicitly out of scope (Phase 1)
- User authentication / authorization (the service is intentionally anonymous).
- Encryption of stored data (no user data is stored).
- The LLM-specific threats (prompt injection, cost-abuse) — addressed in Phase 3.

### 5.5 What the parts still to come must meet
Each part meets these when it is built ([FOUNDATION](FOUNDATION.md) §8).

**Posts and their parser.**
- No raw HTML in a post: its markup reaches a face only through the
  document model.
- A link's scheme is one of a list: `https`, `mailto` and the site's own
  paths, checked once, as the content loads.
- A post holds no character a terminal acts on (SEC-16).
- A post's size and depth are bounded; its front matter is a typed struct,
  read with `KnownFields`.

**Statuses.**
- The repository is public: a post's text is public before it is out, so
  the site keeps no preview behind a secret link (owner, 2026-11-24). An
  embargo needs a store outside the repository.
- A post before its date answers 404, not 403, and a status worked out for
  one request never reaches a cached feed.

**Widgets' props.**
- Props are checked against their JSON Schema on every load of a snapshot,
  not in CI alone; a fault refuses the whole snapshot.
- Props reach the page as data, in an `application/json` block read with
  `JSON.parse`; never through `{@html}`.
- An island is a file the page's policy allows as it stands: no
  `unsafe-inline`, no `eval`; a widget costs a reader at most 20 kB
  gzipped beyond the runtime every widget shares: its code and stylesheets,
  with every chunk it loads (owner, 2026-12-01). A build over fails
  (`web/plugins/buildsize.ts`).

**`inbox` and the form.**
- POST alone, its `Origin` checked; the body read through
  `io.LimitReader` to its bound, so the answers before the bound are kept
  where a body runs past it, each field bounded, parsed into a typed struct.
- A rate for each client and one for each allocation of clients (an IPv4
  /24, an IPv6 /48), so a flood shuts out only its senders; a cap on
  letters of one wording from anyone, three an hour (owner, 2026-12-05), a
  wording its letters and digits alone, which stops a pasted flood and not
  one of look-alike letters; and a ceiling on letters from everyone
  together, 300 an hour, far above real mail, a fuse against a site broken
  into that names any client, which alerts at Error the first time in its
  hour it refuses (owner, 2026-12-06). The inbox owns every rate, in
  either mode the site runs in. Behind Traefik the
  client is the address it names last in `X-Forwarded-For`, which anyone
  else can write earlier in the header but not there, trusted as the web's
  port is reached through Traefik alone (`PARANIN_TRUST_PROXY`).
- The Telegram token comes from a file the environment names, never from
  the environment itself, and never reaches a log or an error; a message
  goes to Telegram with no `parse_mode` and no link's preview, its
  letter's words set apart from the header the code writes.
- The messages' file is 0600, outside the content folder and bounded in
  size, the marks of deliveries counted, and in letters, so its index in
  memory stays small; full, it drops its oldest letters
  an adapter delivered and none waits for, never one still to deliver
  (owner, 2026-12-05), nor one no adapter ever delivered. It is a journal a
  delivery is appended to, never rewritten but by a compaction, the daily
  prune's or a full journal's, so no mark waits on its size. The log says a
  message came, never what it says.

**Hosting**, beside SEC-8, SEC-10, SEC-11 and SEC-6, which holds before
port 22 is opened.
- Two containers of one image, the site and the keep (ADR-0006), each its
  own non-root user, with a read-only root, every capability dropped,
  `no-new-privileges` and a small noexec `/tmp`; memory, processes and open
  files bounded for each, `GOMEMLIMIT` under the memory's bound, a health
  check of each (`paranin health`), and each restarted after every stop
  (`deploy/compose.yaml`). The compose file writes out the image's build,
  the runtime, the published port and the host's paths; no variable picks
  the image, which Coolify builds from main and never pulls.
- The keep's memory holds the journal's index alone, never a letter's
  words, so a full journal costs it no more than an empty one's bound.
- The TUI listens on 2222 inside, published as 22, so no capability binds a
  low port; the host's own `sshd` on another port behind the firewall.
- The image holds the binary, the published content, the page's build, what
  Typst drew and CA certificates on distroless's static image, no shell; the
  `.dockerignore` lets in only what the build reads, never `.paranin/`,
  `.ssh/`, `_old/`, `data/` or a post not committed, and the build leaves
  every draft out of the content it holds (`paranin publish`).
- The host key on a lasting volume, mounted read-only, never in the image;
  the letters on a host folder of a noexec filesystem; the bot's token a
  compose secret.
- No cache stands in front of the site, so `Vary: Accept` holds and no
  browser gets the manual cached for `curl`. The site sends HSTS on the answers that came in by https.
- The log goes to standard output and error, and the host's journald keeps
  and rotates it.

## 6. Constraints & assumptions
- **C-1** Implementation language is Go (also a learning goal).
- **C-2** Stack is Charm v2 (`charm.land/*`); see ADR-0001.
- **C-3** Single developer; favor simplicity and incremental delivery.
- **C-4** Hosting: one Hetzner VPS, Coolify deploying the site and the keep as two containers of one image;
  Traefik, Coolify's proxy, ends TLS with Let's Encrypt; no Cloudflare (owner, 2026-12-05).
- **A-1** Visitor volume is modest (personal site), but bursts/abuse are possible.

## 7. Open questions / decisions log
- **OQ-1** SSH exposure strategy at deploy (DNS-only vs Spectrum vs Tunnel).
  *Leaning: DNS-only + host hardening.* (ARCHITECTURE §Deployment)
- **OQ-2** Public TUI port: standard `22` (max discoverability) vs a custom port
  (less scan noise) with `22` reserved for admin. *Leaning: TUI on 22, admin SSH
  moved + locked down.*
- **OQ-3** Identify repeat visitors by key fingerprint (lightweight analytics)
  vs zero correlation? *Leaning: anonymous, minimal logging for now.*
- **OQ-4** Real profile content — to be supplied by the author (MVP ships with
  clearly-marked placeholder content).
