package visitors

import (
	"os"
	"testing"

	"go.yaml.in/yaml/v3"
)

// The list of the files the host fetches into the IP data's folder, which the platform reads from the repository
const fetchesPath = "../../deploy/fetches.yaml"

// The formats the host checks a fetched file in before it lays it: a MaxMind database, a list of published addresses
// in the form Google's lists write, and a relay's list of a block a line
const (
	databaseFormat      = "mmdb"
	publishedListFormat = "prefixes-json"
	relayListFormat     = "prefixes-csv"
)

// fetches is what the host's list says of each file it fetches.
type fetches struct {
	Files []fetchedFile `yaml:"files"`
}

// fetchedFile is a file the host fetches: its name in the folder and the format it is checked in.
type fetchedFile struct {
	File   string `yaml:"file"`
	Format string `yaml:"format"`
}

// readFile is a file the visitors read from the IP data's folder, in the format they read it in.
type readFile struct {
	name   string
	format string
}

func TestEveryFileTheVisitorsReadIsFetchedInTheFormatTheyRead(test *testing.T) {
	written, err := os.ReadFile(fetchesPath)
	if err != nil {
		test.Fatalf("read %s: %v", fetchesPath, err)
	}
	var listed fetches
	if err := yaml.Unmarshal(written, &listed); err != nil {
		test.Fatalf("read %s: %v", fetchesPath, err)
	}
	fetchedFormats := map[string]string{}
	for _, fetched := range listed.Files {
		fetchedFormats[fetched.File] = fetched.Format
	}
	agents, err := agentsOf(embeddedTable(agentTableFile))
	if err != nil {
		test.Fatalf("read the table of agents: %v", err)
	}
	networks, err := networksOf(embeddedTable(networkTableFile))
	if err != nil {
		test.Fatalf("read the table of networks: %v", err)
	}
	read := []readFile{{name: citiesFile, format: databaseFormat}, {name: networksFile, format: databaseFormat}}
	for _, list := range listsOf(agents) {
		read = append(read, readFile{name: list, format: publishedListFormat})
	}
	for _, list := range networks.relayLists {
		read = append(read, readFile{name: list.File, format: relayListFormat})
	}
	for _, file := range read {
		if fetchedFormats[file.name] != file.format {
			test.Errorf("%q is fetched as %q, want %q", file.name, fetchedFormats[file.name], file.format)
		}
	}
}
