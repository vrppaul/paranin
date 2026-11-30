// The CV as cv.pdf prints it (DESIGN.md, cv.pdf). internal/face/pdf hands it the CV's facts as JSON in
// sys.inputs.facts, so no author's word is written into Typst's markup; the template holds the look: A4 in Latte, each
// row its main part at the left and what adds to it in a column at the right, the foot line across the sheet's bottom
// and the corner crosses on every page. A screening tool reads the text in order: each row's main part, then its side,
// the foot last; the cursor and the crosses are drawn, never typed. Where the facts run to a second page, a section's
// name, a role and a project each stand whole beside what follows them.

// The design's tokens, and how a line sets parts, which internal/typst lays out beside every template it compiles
#import "tokens.typ": face, light as written-colours
#import "parts.typ": parts-line

#let facts = json(bytes(sys.inputs.facts))

// The design's colours in the light theme, as the tokens write each, #rrggbb, read as colours
#let colours = written-colours.pairs().map(((name, written)) => (name, rgb(written))).to-dict()

// The sizes DESIGN.md names: the text, small text, a heading and the name
#let body-size = 9pt
#let small-size = 8pt
#let heading-size = 10.5pt
#let name-size = 22pt

// The sheet: its margins, the side's column and the gutter before it, the foot line's height
#let margin = 17mm
#let side-width = 58mm
#let gutter = 7mm
#let foot-height = 6.5mm

// The corner crosses: how far in from the sheet's edges, how long each arm, and the hairline they are drawn in
#let cross-inset = 7mm
#let cross-arm = 3.2mm
#let cross-stroke = 0.4pt

// How far an address may run, whole on one line: across the side's column and into the margin up to the crosses
#let way-room = side-width + margin - cross-inset - cross-arm

// The hairlines: a section's, from its name to the margin; the one between two roles; the foot line's top
#let section-rule = 0.5pt
#let role-rule = 0.4pt
#let foot-rule = 0.5pt

// The spaces: over a section's name and under it, beside it; round the hairline between two roles; under the name and
// under the title; over a role's points; under a project; over the side's second list; over the ways, so they stand
// level with the name's letters
#let section-gap = 1.9em
#let section-after = 0.7em
#let section-name-gap = 0.8em
#let role-gap = 0.95em
#let under-name = 0.55em
#let under-title = 0.15em
#let points-gap = 0.45em
#let project-gap = 0.8em
#let side-list-gap = 0.5em
#let ways-top = 0.35em

// The columns' gaps: between a role's company and its dates; between a skill's longest name and its length, in cells
// of the face, as the frame pads each name
#let dates-gap = 1.2em
#let length-gap-cells = 2

// The lines: the space between two lines of a paragraph and between two paragraphs; a point's marker and its gaps
#let leading = 0.65em
#let list-spacing = 0.5em
#let marker-gap = 0.6em
#let point-marker = "-"

// The name: its letters set a little apart; the cursor after it, an underscore a letter wide on the letters' foot,
// drawn so no reader of the text takes it into the name, a hair of space before it
#let name-tracking = 0.02em
#let cursor-gap = 0.08em
#let cursor-width = 0.6em
#let cursor-height = 0.09em

// The foot line: the gap between its parts, and between a session's name and its command
#let foot-gap = 3em
#let session-gap = 0.5em

// The prompt before a command, and what encloses a session's name, as the site's foot line writes them
#let prompt = "❯"
#let session-opening = "["
#let session-closing = "]"

// ---------------------------------------------------------------------------------------------------------------------
// Words

// Runs of words, a gap the author has still to fill faint among the written ones
#let runs(written) = written.map(run => if run.gap { text(fill: colours.faint, run.text) } else { run.text }).join()

// Parts in a style, as a line as wide as a room breaks them only between, the mark ending a line. Measures, so it
// needs a context
#let parts-in(parts, style, room) = text(..style, parts-line(parts, part => measure(text(..style, part)).width <= room))

// Words on one line however long, past their room if they must, as a reader types or copies them: a box as wide as
// they stand unbroken
#let unbroken(words) = context box(width: measure(words).width, words)

// The room of a row's main part: the page between its margins, but the side and its gutter. Reads the page, so it
// needs a context
#let main-room() = page.width - 2 * margin - side-width - gutter

// A cell of the face, the width of its zero. Measures, so it needs a context
#let cell() = measure("0").width

// A row: the main part at the left, what adds to it in the side's column at the right
#let row(main, side) = grid(columns: (1fr, side-width), column-gutter: gutter, main, side)

// What adds to a row, muted
#let side(body) = text(fill: colours.muted, body)

// A list's name inside the side, as faint as a section's
#let label(name) = text(fill: colours.edge, lower(name))

// A section's name, lower case, with a hairline running from it to the sheet's margin, held to what follows it so it
// never ends a page
#let section-name(name) = {
  v(section-gap)
  block(sticky: true, grid(columns: (auto, 1fr), column-gutter: section-name-gap, align: horizon,
    text(size: heading-size, fill: colours.edge, lower(name)),
    line(length: 100%, stroke: section-rule + colours.quiet),
  ))
  v(section-after)
}

// ---------------------------------------------------------------------------------------------------------------------
// The sheet's frame

// A corner cross, the TUI's +, drawn as two hairlines so no reader of the text takes it for a letter
#let cross() = box(width: cross-arm, height: cross-arm, {
  place(dx: cross-arm / 2, line(length: cross-arm, angle: 90deg, stroke: cross-stroke + colours.edge))
  place(dy: cross-arm / 2, line(length: cross-arm, stroke: cross-stroke + colours.edge))
})

// The four crosses at the sheet's corners above the foot line
#let corners() = context {
  let far-x = page.width - cross-inset - cross-arm
  let far-y = page.height - foot-height - cross-inset - cross-arm
  place(dx: cross-inset, dy: cross-inset, cross())
  place(dx: far-x, dy: cross-inset, cross())
  place(dx: cross-inset, dy: far-y, cross())
  place(dx: far-x, dy: far-y, cross())
}

// A command as the site's foot line writes it: the prompt, then the command, on one line
#let command(words) = unbroken[#text(fill: colours.prompt, prompt) #words]

// A session of the foot line: its name enclosed, a link to where it starts, the CV's own in host, then the command that
// opens it, all on one line
#let session(held) = {
  let ink = if held.own { colours.host } else { colours.muted }
  let name = text(fill: ink, session-opening + held.name + session-closing)
  unbroken[#link(held.address, name) #h(session-gap) #command(held.command)]
}

// The foot line across the whole sheet at its very bottom: each session, then the command that reads the site, which
// a reader types and which leads nowhere on the sheet
#let foot-line(foot) = context block(width: page.width, height: foot-height, fill: colours.sunk,
  stroke: (top: foot-rule + colours.quiet), inset: (x: margin), {
  set text(size: small-size)
  set align(horizon)
  let sessions = foot.sessions.map(session)
  grid(columns: (auto,) * sessions.len() + (1fr, auto), column-gutter: foot-gap, ..sessions, [], command(foot.read))
})

// ---------------------------------------------------------------------------------------------------------------------
// The rows

// A way to reach the author: its address, a link, whole on one line; refused where it would run past the crosses, as
// no address on the sheet wraps
#let way-line(way) = context {
  let address = link(way.address, way.text)
  assert(measure(address).width <= way-room,
    message: "the address " + way.text + " runs past the corner crosses, and the CV wraps no address")
  unbroken(address)
}

// The head: the name in bold capitals with the cursor after it, the title under it, bold, and the place, muted | the
// ways to reach the author
#let head-row(facts) = row(
  {
    text(size: name-size, weight: "bold", tracking: name-tracking, upper(facts.name))
    h(cursor-gap)
    text(size: name-size, box(width: cursor-width, height: cursor-height, fill: colours.accent))
    v(under-name)
    context parts-in(facts.title, (size: heading-size, weight: "bold"), main-room())
    v(under-title)
    context parts-in(facts.place, (fill: colours.muted), main-room())
  },
  side({
    v(ways-top)
    facts.ways.map(way-line).join(linebreak())
  }),
)

// A list of the side under its name: facts, each its label and its value, the values in a column past the widest
// label; or parts
#let side-list(listed) = {
  label(listed.title)
  linebreak()
  if listed.facts.len() > 0 {
    context grid(columns: (auto, auto), column-gutter: cell() * length-gap-cells, row-gutter: leading,
      ..listed.facts.map(fact => (text(fill: colours.text, fact.label), fact.value)).flatten())
  }
  if listed.parts.len() > 0 { context parts-in(listed.parts, (:), side-width) }
}

// A section's paragraphs | its side's lists: the summary, with the skills put forward and the languages
#let words-row(held) = row(
  held.paragraphs.map(runs).join(parbreak()),
  side(held.side.map(side-list).join(v(side-list-gap))),
)

// A role: its company, bold, and its dates over its title and its points | its technologies, one a line; never split
// across two pages
#let role-row(role) = block(breakable: false, row(
  {
    grid(columns: (1fr, auto), column-gutter: dates-gap,
      text(weight: "bold", size: heading-size, runs(role.company)),
      text(fill: colours.muted, role.dates),
    )
    v(under-title)
    text(fill: colours.muted, runs(role.title))
    if role.points.len() > 0 {
      v(points-gap)
      list(..role.points.map(runs))
    }
  },
  side({ v(under-title); role.technologies.map(runs).join(linebreak()) }),
))

// The hairline between two roles, held to the role after it so it never ends a page
#let role-rule-line = {
  v(role-gap)
  block(sticky: true, line(length: 100%, stroke: role-rule + colours.role_rule))
  v(role-gap)
}

// The roles, newest first, a hairline between two
#let roles(listed) = listed.map(role-row).join(role-rule-line)

// A project: its name, a link to its repository where it has one, over its line | what it is made of, one a line;
// never split across two pages
#let project-row(project) = {
  let name = text(weight: "bold", project.name)
  let named = if project.address == "" { name } else { link(project.address, name) }
  block(breakable: false, row([#named \ #text(fill: colours.muted, runs(project.line))], side(project.stack.join(linebreak()))))
  v(project-gap)
}

// A section: its name, then its paragraphs, its roles and its projects, whichever it holds
#let section(held) = {
  section-name(held.title)
  if held.paragraphs.len() > 0 or held.side.len() > 0 { words-row(held) }
  roles(held.roles)
  held.projects.map(project-row).join()
}

// ---------------------------------------------------------------------------------------------------------------------
// The sheet

// No date: the same facts print the same bytes, and no build's moment reaches the PDF
#set document(title: facts.name, author: facts.name, date: none)
#set page(
  paper: "a4",
  margin: (x: margin, top: margin, bottom: margin + foot-height),
  background: corners(),
  // laid over the page after its text, so a reader of the text meets the foot last
  foreground: place(bottom + left, foot-line(facts.foot)),
)
// The face's contextual alternates off, so -> and != read as typed, and no word hyphenated, so a reader copies it whole
#set text(font: face, size: body-size, fill: colours.text, features: (calt: 0), hyphenate: false)
#set par(leading: leading, spacing: leading, justify: false)
#set list(marker: text(fill: colours.faint, point-marker), indent: 0pt, body-indent: marker-gap, spacing: list-spacing)
#show link: set text(fill: colours.text)

#head-row(facts)
#for held in facts.sections { section(held) }
