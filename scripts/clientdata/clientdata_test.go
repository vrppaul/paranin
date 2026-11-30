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

// Types just written pass the check; changed after, they fail it.
func TestTheCheckHoldsTheTypesToWhatTygoWrites(test *testing.T) {
	cases := []struct {
		name    string
		changed bool
		want    int
	}{
		{name: "as written", changed: false, want: succeeded},
		{name: "changed after", changed: true, want: failed},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			folder := test.TempDir()
			types := filepath.Join(folder, typesFile)
			config := filepath.Join(folder, configFile)
			writeFile(test, config, []byte(fmt.Sprintf(configTemplate, types)))
			if code := run([]string{writeFlag}, config); code != succeeded {
				test.Fatalf("run(%q) = %d, want %d", writeFlag, code, succeeded)
			}
			if testCase.changed {
				writeFile(test, types, []byte(staleTypes))
			}
			if got := run(nil, config); got != testCase.want {
				test.Errorf("run() over the types %s = %d, want %d", testCase.name, got, testCase.want)
			}
		})
	}
}

// writeFile writes bytes to a path, the test's end where it cannot.
func writeFile(test *testing.T, path string, written []byte) {
	test.Helper()
	if err := os.WriteFile(path, written, 0o600); err != nil {
		test.Fatalf("write %s: %v", path, err)
	}
}
