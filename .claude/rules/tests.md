---
paths:
  - "**/*_test.go"
  - "**/testdata/**"
  - "web/tests/**"
---

# Tests

## When a test is written

- A test holds a behaviour someone can name: it does one thing — a call, a request, a key, a command — and checks what came of it.
- Its name states that behaviour: `TestAPostComesOutAtItsMoment`, never `TestStore2`.
- First find the test that already holds the behaviour and extend it. A new test only where none does.
- It is written before its code and seen failing. A refactor gets no new test: the old ones pass unchanged.
- A test rewritten is seen failing too: with the line of code it holds broken, then restored.
- No test written to a change: that a line was edited, or that what the code did before it no longer does. A test holds what the code does.
- A test checks what the code does, never what its output looks like or says: one that fails where the look or the words change and the function does not is deleted.
- No snapshot of a whole output, a page, a text, a screen, a feed or a generated file: a test reads the one thing its behaviour names.
- Never how it looks: no markup, class, glyph, layout, colour, size or position read back.
- The one position a test reads back is the terminal's cursor: it stands where the next letter typed goes. Its shape and colour are looks.
- Never its words: no error's, log's, label's or library's wording read back. A test reads which fault came and where, an address, a status, what a key did.
- A value a test hands in may be read where it must arrive, since that it arrives is the function; a word the site writes of its own may not.
- No test for a declaration, a library's own behaviour, internals or a test helper.
- A rule about how code is written is a gate in pre-commit, never a test.
- A test deleted leaves no debt: nothing is written in its place, neither a test nor a gate.
- A change that breaks tests adds no rule to the product to keep their setup out of its reach: the rule stands on the reader's case it serves, probed at its threshold, and the tests are fixed to it.

## At which level

- The cheapest level that sees the behaviour: a package's own test, with no network.
- A behaviour that hangs on time — a date passed, a timeout, a debounce — runs inside `synctest.Test`, never against the real clock and never with a sleep.
- The TUI is tested through its model: keys in, and out what a key did, read off the screen where it tells it, the tab marked current, the page's name, the line gone to, a refusal's code; never its layout or the content's words.
- A server is tested through its handler with `httptest`; a real socket only where the behaviour is the socket's.

## How a test is written

- Tests run on fixture content in a testdata directory, never on the real profile or posts: editing the résumé breaks no test. One test checks the real content loads.
- Cases of one rule are one table test, a struct per case with named fields, each run by the table's `Run`.
- A test holds no branch but its assertion: no `if` that chooses what to check, no filter, no switch. A helper that depends on a kind is a lookup table.
- Of `.claude/rules/code.md` a test keeps the names, the records and no helper inside a function.
- A failure says what was asked, what came and what was wanted, with `%q` for text.

## Runs

- No commit runs a test; CI runs every test, Go's and the page's, on what a commit carries.
- A test that compiles a template runs Typst, at the version `internal/typst` pins, which `go run ./scripts/typst`
  puts in the folder it is given, ~/.local/bin.
- A test that reads a PDF reads it with poppler's `pdftotext` and `pdfinfo`, from the system's `poppler-utils`.
- At a chunk's end the author runs the tests of every package it touched once; the reviewer reads that run and never
  redoes it.
- CI runs every gate again on what the commit carries.
- A review's findings about tests are two: a test to delete (a look, words, a twin, internals, one that cannot fail) and a behaviour no test holds.
