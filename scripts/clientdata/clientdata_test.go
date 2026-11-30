package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// The package of the host's client data, which the test has tygo write the types of into a folder of its own, and how
// its set-up names it and the file
const (
	clientDataPackage = "github.com/vrppaul/paranin/internal/hosting/web/clientdata"
	configTemplate    = "packages:\n  - path: " + clientDataPackage + "\n    output_path: %s\n"
	typesFile         = "clientdata.ts"
	staleTypes        = "export interface LetterAnswer {}\n"
)

// Types just as tygo wrote them pass the check.
func TestTheCheckPassesTheTypesAsTygoWroteThem(test *testing.T) {
	config, _ := writtenTypes(test)
	if got := run(nil, config); got != succeeded {
		test.Errorf("run() over the types as written = %d, want %d", got, succeeded)
	}
}

// Types changed after tygo wrote them fail the check.
func TestTheCheckFailsTheTypesChangedAfter(test *testing.T) {
	config, types := writtenTypes(test)
	writeFile(test, types, []byte(staleTypes))
	if got := run(nil, config); got != failed {
		test.Errorf("run() over the types changed after = %d, want %d", got, failed)
	}
}

// writtenTypes has tygo write the client data's types into a folder of the test's own, by a set-up written there;
// the paths of the set-up and of the types.
func writtenTypes(test *testing.T) (config, types string) {
	test.Helper()
	folder := test.TempDir()
	types = filepath.Join(folder, typesFile)
	config = filepath.Join(folder, configFile)
	writeFile(test, config, []byte(fmt.Sprintf(configTemplate, types)))
	if code := run([]string{writeFlag}, config); code != succeeded {
		test.Fatalf("run(%q) = %d, want %d", writeFlag, code, succeeded)
	}
	return config, types
}

// writeFile writes bytes to a path, the test's end where it cannot.
func writeFile(test *testing.T, path string, written []byte) {
	test.Helper()
	if err := os.WriteFile(path, written, 0o600); err != nil {
		test.Fatalf("write %s: %v", path, err)
	}
}
