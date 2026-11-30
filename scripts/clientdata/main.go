// Command clientdata writes the page's script's types of what the web host sends it from the Go structs, by tygo as
// tygo.yaml sets it up, or checks that they are what tygo writes (docs/FOUNDATION.md, the client data's types). A
// gate never changes the working tree, so the check has tygo write each into a folder of its own and compares.
//
//	go run ./scripts/clientdata           checks every file of types: the pre-commit hook
//	go run ./scripts/clientdata -write    writes each, as `go generate ./internal/hosting/web/clientdata` does
//
// Run it in the repository's root. It prints each file of types that is not as tygo writes it, and exits 0 when all
// are or have just been written, 1 when one is not or tygo fails, and 2 when the command is written wrong.
package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"

	"github.com/gzuidhof/tygo/tygo"
	"go.yaml.in/yaml/v3"
)

// The exit codes.
const (
	succeeded     = 0
	failed        = 1
	usageMistaken = 2
)

// The flag and usage text, and tygo's set-up, from the repository's root.
const (
	writeFlag  = "-write"
	usage      = "usage: go run ./scripts/clientdata [-write]"
	configFile = "tygo.yaml"
)

// The folder the check has tygo write into, and the file each package's types are written to there
const (
	checkFolderPattern = "clientdata-"
	checkedFile        = "%d.ts"
)

// stale is the message for a file of types that is not as tygo writes it.
const stale = "%s is not as tygo writes it: run go generate ./internal/hosting/web/clientdata\n"

func main() {
	os.Exit(run(os.Args[1:], configFile))
}

// run checks or writes every file of types tygo's set-up at a path names, as the arguments say.
func run(arguments []string, configPath string) int {
	writing, understood := modeOf(arguments)
	if !understood {
		fmt.Fprintln(os.Stderr, usage)
		return usageMistaken
	}
	config, err := configOf(configPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return failed
	}
	if writing {
		return write(config)
	}
	return check(config)
}

// modeOf reports whether the arguments ask to write the files, and whether they are understood.
func modeOf(arguments []string) (writing, understood bool) {
	switch len(arguments) {
	case 0:
		return false, true
	case 1:
		return arguments[0] == writeFlag, arguments[0] == writeFlag
	default:
		return false, false
	}
}

// configOf is tygo's set-up as the file at a path writes it.
func configOf(path string) (*tygo.Config, error) {
	written, err := readFile(path)
	if err != nil {
		return nil, err
	}
	var config tygo.Config
	if err := yaml.Unmarshal(written, &config); err != nil {
		return nil, fmt.Errorf(readFault, path, err)
	}
	return &config, nil
}

// How a fault names the file it could not read
const readFault = "read %s: %w"

// readFile reads a file of the repository or of the check's own folder.
func readFile(path string) ([]byte, error) {
	read, err := os.ReadFile(path) //nolint:gosec // tygo's set-up and the files of types it names, or the check's own
	if err != nil {
		return nil, fmt.Errorf(readFault, path, err)
	}
	return read, nil
}

// write has tygo write every file of types where the set-up says.
func write(config *tygo.Config) int {
	if err := tygo.New(config).Generate(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return failed
	}
	return succeeded
}

// check has tygo write every file of types into a folder of its own, and prints each that differs from the one where
// the set-up says, failing where one does.
func check(config *tygo.Config) int {
	folder, err := os.MkdirTemp("", checkFolderPattern)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return failed
	}
	// a temporary folder left behind holds no more than the types it compared
	defer func() { _ = os.RemoveAll(folder) }()
	written := make([]string, 0, len(config.Packages))
	for index, types := range config.Packages {
		written = append(written, types.OutputPath)
		types.OutputPath = filepath.Join(folder, fmt.Sprintf(checkedFile, index))
	}
	if err := tygo.New(config).Generate(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return failed
	}
	result := succeeded
	for index, types := range config.Packages {
		if !sameFiles(types.OutputPath, written[index]) {
			fmt.Fprintf(os.Stderr, stale, written[index])
			result = failed
		}
	}
	return result
}

// sameFiles is whether two files hold the same bytes, none where either does not read.
func sameFiles(first, second string) bool {
	firstBytes, firstErr := readFile(first)
	secondBytes, secondErr := readFile(second)
	return firstErr == nil && secondErr == nil && bytes.Equal(firstBytes, secondBytes)
}
