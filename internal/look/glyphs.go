package look

// The terminal's glyphs the design draws in more than one face (DESIGN.md, Iconography): the tick before a thing
// done, a check passed or a command copied; the dash before each point of an entry or a list; the mark before a
// command a reader may run, as a shell's prompt ends in; the three stars a post pauses on, as a book sets them; and the
// arrow before what a version of a post says under its day: an older version's way to the newer, a translation older
// than its original's way to the original; the dot before the word in a widget's edge that says it runs; the dot
// before the author's status while he is open to offers, and the ring, a chat's mark of away, while he is not; and the
// marks of the line that folds a role's description, where a point has its dash (DESIGN.md, Position): while the
// description is shut, and while it stands open; and the marks of the form, as a program in a terminal asks (DESIGN.md,
// Form): before a question asked, before the line its answer is typed on, and of a question skipped where a letter
// lists its lines
const (
	DoneMark         = "✓"
	PointMark        = "-"
	PromptMark       = "❯"
	PauseMark        = "*   *   *"
	VersionNoteMark  = "↑"
	LiveMark         = "●"
	StatusOpenMark   = "●"
	StatusClosedMark = "○"
	FoldShutMark     = "+"
	FoldOpenMark     = "−"
	AskedMark        = "?"
	TypedMark        = "›"
	SkippedMark      = "–"
)
