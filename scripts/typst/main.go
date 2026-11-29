// Command typst installs Typst at the version the cards are drawn with (internal/face/card's TypstVersion, ADR-0005),
// in development and in CI alike. It downloads that version's release for this machine, refuses it unless its sha256
// matches the one pinned here, and unpacks the program into the folder named, which must be on the path, as the tests
// and the build look for typst there. It unpacks with tar, as the release is packed with xz, which Go's library lacks.
//
// Run it in the repository's root, as CI does:
//
//	go run ./scripts/typst ~/.local/bin
//
// It prints the path of the installed program. It exits 0 when installed, 1 when the download, the check or the
// unpacking failed or the whole took over five minutes, and 2 when the command is written wrong or no release is
// pinned for this machine.
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"github.com/vrppaul/paranin/internal/face/card"
)

// The exit codes.
const (
	succeeded     = 0
	failed        = 1
	usageMistaken = 2
)

// The usage text, the message for a machine with no pinned release, how a machine is named (Go's system and processor
// with a slash between), where a release is downloaded from by version and name, and how long the install may take,
// download included.
const (
	usage          = "usage: go run ./scripts/typst <folder>"
	noRelease      = "no release of Typst is pinned for %s\n"
	platformJoint  = "/"
	releaseURL     = "https://github.com/typst/typst/releases/download/v%s/%s.tar.xz"
	installTimeout = 5 * time.Minute
)

// The tar arguments that unpack the program from the release on standard input to standard output (the release's folder
// holds it under the program's name), and the file mode the program is installed with, for anyone to run.
const (
	unpacker      = "tar"
	extractOption = "--extract"
	unpackOption  = "--xz"
	toOutput      = "--to-stdout"
	fileOption    = "--file"
	standardInput = "-"
	memberJoint   = "/"
	programName   = "typst"
	programMode   = 0o755
)

// errSum is the fault of a download whose sum is not the pinned one.
var errSum = errors.New("the download's sha256 is not the one pinned")

// release is Typst's release for one machine: its name and the sha256 of its archive at TypstVersion.
type release struct {
	name   string
	sha256 string
}

// releases returns the pinned releases, by the machine as Go names it: the owner's and CI's.
func releases() map[string]release {
	return map[string]release{
		"linux/amd64": {name: "typst-x86_64-unknown-linux-musl", sha256: "a6d077d0a95eed5a2eba715b2dae06be954f624ccbf85758a03f389ded33118c"},
	}
}

func main() {
	ctx, stop := context.WithTimeout(context.Background(), installTimeout)
	code := run(ctx, os.Args[1:], runtime.GOOS+platformJoint+runtime.GOARCH, download)
	stop()
	os.Exit(code)
}

// run installs the machine's release into the folder the arguments name, using fetch to download it.
func run(ctx context.Context, arguments []string, platform string, fetch func(context.Context, string) ([]byte, error)) int {
	if len(arguments) != 1 {
		fmt.Fprintln(os.Stderr, usage)
		return usageMistaken
	}
	pinned, known := releases()[platform]
	if !known {
		fmt.Fprintf(os.Stderr, noRelease, platform)
		return usageMistaken
	}
	installed, err := install(ctx, pinned, arguments[0], fetch)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return failed
	}
	fmt.Println(installed)
	return succeeded
}

// install downloads a release, checks its sha256, unpacks its program into the folder and returns the program's path.
func install(ctx context.Context, pinned release, folder string, fetch func(context.Context, string) ([]byte, error)) (string, error) {
	address := fmt.Sprintf(releaseURL, card.TypstVersion, pinned.name)
	archive, err := fetch(ctx, address)
	if err != nil {
		return "", err
	}
	if sum := sha256.Sum256(archive); hex.EncodeToString(sum[:]) != pinned.sha256 {
		return "", fmt.Errorf("%w: %s is %x, want %s", errSum, address, sum, pinned.sha256)
	}
	var program, said bytes.Buffer
	member := pinned.name + memberJoint + programName
	unpack := exec.CommandContext(ctx, unpacker, extractOption, unpackOption, toOutput, fileOption, standardInput, member) //nolint:gosec // a release's name of the table above
	unpack.Stdin, unpack.Stdout, unpack.Stderr = bytes.NewReader(archive), &program, &said
	if err := unpack.Run(); err != nil {
		return "", fmt.Errorf("unpack %s: %w: %s", address, err, said.String())
	}
	installed := filepath.Join(folder, programName)
	if err := os.WriteFile(installed, program.Bytes(), programMode); err != nil { //nolint:gosec // a program, which must run
		return "", fmt.Errorf("install %s: %w", installed, err)
	}
	return installed, nil
}

// download returns the body the address answers with.
func download(ctx context.Context, address string) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, fmt.Errorf("ask for %s: %w", address, err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("download %s: %w", address, err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download %s: %s", address, response.Status)
	}
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", address, err)
	}
	return body, nil
}
