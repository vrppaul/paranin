package look

// The words Neovim answers a :e of a file it cannot find with, E447, which the TUI's command line and the page of an
// address of no page both write round the name asked for, quoted
const (
	FileNotFoundOpening = `E447: Can't find file "`
	FileNotFoundClosing = `" in path`
)
