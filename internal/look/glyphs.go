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
// lists its lines; and a card's marks (DESIGN.md, The TUI): the failure beside a signature that does not match or a
// payment declined, the brackets of a checkbox and the mark in them once it is ticked; and the marks of the line that
// folds a quote, while the rest of the quote stands shut and while it stands open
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
	FailedMark       = "✗"
	TickBoxOpens     = "["
	TickBoxCloses    = "]"
	TickedMark       = "x"
	QuoteShutMark    = "▸"
	QuoteOpenMark    = "▾"
)

// The box marks a diagram is drawn in on a terminal and in the manual (DESIGN.md, The TUI): a participant's box, its
// corners, its edges across and down and the tee its lifeline leaves its bottom by; a lifeline; a frame's bottom edge,
// which a lifeline crosses by ┼; and a message's arrow, its line, the tees it leaves its sender's lifeline by going
// right and going left, and its heads, a loop to itself turning back by the box's right corners. A chart's arrow leaves
// its part's box by a tee of its edge, by a side or the bottom, turns by a box's corners, and arrives going down and up
// as well
const (
	BoxTopLeft         = "┌"
	BoxTopRight        = "┐"
	BoxBottomLeft      = "└"
	BoxBottomRight     = "┘"
	BoxAcross          = "─"
	BoxDown            = "│"
	BoxLifelineTee     = "┬"
	BoxLifelineCrosses = "┼"
	ArrowLeavesRight   = "├"
	ArrowLeavesLeft    = "┤"
	ArrowLeavesDown    = "┬"
	ArrowHeadRight     = "▶"
	ArrowHeadLeft      = "◀"
	ArrowHeadDown      = "▼"
	ArrowHeadUp        = "▲"
)
