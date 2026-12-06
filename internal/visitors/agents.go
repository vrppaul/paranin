package visitors

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"go.yaml.in/yaml/v3"

	"github.com/vrppaul/paranin/internal/clients"
	"github.com/vrppaul/paranin/internal/events"
)

//go:embed agents.yaml
var tableFiles embed.FS

// The table's file among the embedded ones, and the extension of a file of published addresses
const (
	tableFile          = "agents.yaml"
	publishedExtension = ".json"
)

// What a browser's User-Agent opens with, for historical reasons, in small letters as a match reads it
const browserOpening = "mozilla/"

// crawlerWords are the words a crawler the table does not list names itself by, which keep it from counting as a
// browser.
func crawlerWords() []string {
	return []string{"bot", "crawl", "spider"}
}

// agentTable is the embedded table of agents, as written.
func agentTable() []byte {
	// a file embedded is there, so its read never fails
	written, _ := tableFiles.ReadFile(tableFile)
	return written
}

// listedAgents is the table of agents as its file writes it.
type listedAgents struct {
	Agents []listedAgent `yaml:"agents"`
}

// listedAgent is an agent as the table writes it: its product token, its name, its kind, and the file of the addresses
// its owner publishes, none where it publishes none.
type listedAgent struct {
	Token     string           `yaml:"token"`
	Name      string           `yaml:"name"`
	Kind      events.AgentKind `yaml:"kind"`
	Addresses string           `yaml:"addresses"`
}

// agent is an agent of the table as a match reads it, its token in small letters.
type agent struct {
	listed listedAgent
	token  string
}

// agentsOf are the agents a table writes, each checked: a token, a kind of events.AgentKinds, and a plain name of a
// file of published addresses, where it names one; a fault naming the first that is not.
func agentsOf(written []byte) ([]agent, error) {
	var table listedAgents
	decoder := yaml.NewDecoder(bytes.NewReader(written))
	decoder.KnownFields(true)
	if err := decoder.Decode(&table); err != nil {
		return nil, fmt.Errorf("read the table of agents: %w", err)
	}
	agents := make([]agent, 0, len(table.Agents))
	for _, listed := range table.Agents {
		if err := checkAgent(listed); err != nil {
			return nil, fmt.Errorf("the table's agent %q: %w", listed.Token, err)
		}
		agents = append(agents, agent{listed: listed, token: strings.ToLower(listed.Token)})
	}
	return agents, nil
}

// listsOf are the files of published addresses agents name, each once, in the order the table first names them.
func listsOf(agents []agent) []string {
	lists := []string{}
	for _, known := range agents {
		if list := known.listed.Addresses; list != "" && !slices.Contains(lists, list) {
			lists = append(lists, list)
		}
	}
	return lists
}

// checkAgent is a fault where an agent of the table names no token, a kind there is none of, or a file of published
// addresses that is no plain name of a JSON file.
func checkAgent(listed listedAgent) error {
	switch {
	case listed.Token == "":
		return errNoToken
	case !slices.Contains(events.AgentKinds(), listed.Kind):
		return fmt.Errorf(faultOfValue, errNoSuchKind, listed.Kind)
	case listed.Addresses != "" && (filepath.Base(listed.Addresses) != listed.Addresses || filepath.Ext(listed.Addresses) != publishedExtension):
		return fmt.Errorf(faultOfValue, errNoListFile, listed.Addresses)
	}
	return nil
}

// How a fault of an agent of the table names the value it refuses
const faultOfValue = "%w: %q"

// The faults of an agent of the table
var (
	errNoToken    = errors.New("names no token")
	errNoSuchKind = errors.New("names a kind there is none of")
	errNoListFile = errors.New("names its published addresses by no plain name of a JSON file")
)

// agentOf is the agent an arrival names: a terminal's HTTP client, by the one list of them; the table's first whose
// token its agent names as a whole word, verified against its owner's list; else an agent the table does not list,
// by its kind alone, since its name is its own text.
func (visitors *Visitors) agentOf(arrival Arrival) events.Agent {
	if terminal, isTerminal := clients.TerminalOf(arrival.Agent); isTerminal {
		return events.Agent{Kind: events.AgentTerminal, Name: terminal, Verification: events.Unchecked}
	}
	said := strings.ToLower(arrival.Agent)
	for _, known := range visitors.agents {
		if namesWord(said, known.token) {
			verification := visitors.held.verified(known.listed.Addresses, arrival.Address)
			return events.Agent{Kind: known.listed.Kind, Name: known.listed.Name, Verification: verification}
		}
	}
	return events.Agent{Kind: unlistedKind(said), Name: "", Verification: events.Unchecked}
}

// unlistedKind is the kind of an agent the table does not list, by its text in small letters: a browser where it opens
// as one and names itself no crawler, and unknown otherwise.
func unlistedKind(said string) events.AgentKind {
	crawls := slices.ContainsFunc(crawlerWords(), func(word string) bool { return strings.Contains(said, word) })
	if strings.HasPrefix(said, browserOpening) && !crawls {
		return events.AgentBrowser
	}
	return events.AgentUnknown
}

// namesWord is whether a text names a word whole: where it stands with no letter or digit just before or after it.
func namesWord(text, word string) bool {
	for offset := 0; ; {
		found := strings.Index(text[offset:], word)
		if found < 0 {
			return false
		}
		start := offset + found
		if !isWordByte(text, start-1) && !isWordByte(text, start+len(word)) {
			return true
		}
		offset = start + 1
	}
}

// isWordByte is whether the byte at a place of a text is an ASCII letter or digit; none past either end is.
func isWordByte(text string, place int) bool {
	return place >= 0 && place < len(text) && isASCIIWordCharacter(rune(text[place]))
}

// isASCIIWordCharacter is whether a character is a letter or a digit of ASCII.
func isASCIIWordCharacter(character rune) bool {
	return character <= unicode.MaxASCII && (unicode.IsLetter(character) || unicode.IsDigit(character))
}
