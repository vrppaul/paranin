---
paths:
  - "**/*"
---

# Prose

Every word that is not code: a comment, a document, a commit message, a report, a note handed over. The owner's own rules on writing, the "Writing" section of his global instructions, hold first.

- What is not obvious gets a comment: one line that says why. What the code says, it does not say again.
- A thing whose name says what it is gets no comment; no comment lists a type's fields or a function's steps.
- A comment is written for a stranger: its verb early, one thought, the common technical word where there is one (a blank row, a 404, a file extension).
- A sentence a reader reads twice to follow is a fault, however short.
- A package's comment says why the package exists, in a few lines; any other, what the thing is for, in one. How it works is read in the code.
- A comment that breaks these is rewritten by the change that finds it.
- A comment or a document says what stands, never what was: no "no longer", "used to", "where it was". What changed is said in a commit and in `CHANGELOG.md`.
- A change to a decision rewrites its paragraph: no "Amended" line, no log of changes in a document.
- No date, probe, review, session or commit hash in a comment.
- No measurement there but the number a constant or a choice rests on, said once where it is used.
- A way not taken is one line, where the choice is made.
- A commit follows Conventional Commits and does the one thing its subject says; the subject says nothing of what it replaces.
- A commit's body is for a why the subject cannot hold, in a few lines: no list of files, no tally of tests or lines.
- A decision only the owner makes, where a document, a report or a brief records it, says whether he gave it his
  explicit yes: `(owner, 2026-11-24)` where he did, `(not approved)` where he did not. His are the site's words and
  his text, a look he has not seen, a step outward; a syntax, a fault, a name or a construction is the author's,
  written as decided and never marked; a rule, a hook or a gate carries no such mark.
- Every sentence of a commit message or a report is a claim: look before you write it, and read a count off a command's output.
- A sentence a reader loses nothing without is cut.
