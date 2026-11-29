// Command coderules checks the rules of AGENTS.md and .claude/rules/code.md that no linter here can be told to keep:
// whole names, no nested helpers, no markup or colours or bare numbers in code, no pass-through functions, no history
// in comments. Each rule is an analyzer in its own file there.
//
// Run it in the repository's root, as the pre-commit hook does:
//
//	go run ./scripts/coderules ./...
//
// It prints each finding as file:line:column: message. Built and run itself, it exits 0 when every rule holds, 3 when
// it reported a finding, and 1 when the code could not be loaded or checked; under go run, as the hook runs it, any
// failure exits 1.
package main

import "golang.org/x/tools/go/analysis/multichecker"

func main() {
	multichecker.Main(
		wholeNamesAnalyzer(),
		noNestedHelpersAnalyzer(),
		noRecordArraysAnalyzer(),
		noMarkupAnalyzer(),
		noColoursAnalyzer(),
		noNumbersAnalyzer(),
		noProxiesAnalyzer(),
		noHistoryAnalyzer(),
		commentWidthAnalyzer(),
	)
}
