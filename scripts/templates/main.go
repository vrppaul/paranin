// Command templates formats the templ templates under internal and writes the Go each makes, or checks that both match
// what templ writes (docs/FOUNDATION.md §6.2). templ has no format-only check, and a gate never changes the working
// tree, so the format is checked here on each template formatted in memory.
//
//	go run ./scripts/templates           checks every template and its Go: the pre-commit hook
//	go run ./scripts/templates -write    formats each and writes its Go, as `go generate ./internal/face/html` does
//
// Run it in the repository's root. It prints each template or Go file that is not as templ writes it, and exits 0 when
// all are or have just been written, 1 when one is not or templ fails, and 2 when the command is written wrong.
package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/a-h/templ/cmd/templ/fmtcmd"
	"github.com/a-h/templ/cmd/templ/generatecmd"
)

// The exit codes.
const (
	succeeded     = 0
	failed        = 1
	usageMistaken = 2
)

// The flag and usage text, and the templates' folder, from the repository's root.
const (
	writeFlag       = "-write"
	usage           = "usage: go run ./scripts/templates [-write]"
	templatesFolder = "internal"
	templateEnding  = ".templ"
)

// The arguments that make templ's generator check, where to look, and report only failures.
const (
	checkFlag    = "-check"
	pathFlag     = "-path"
	logLevelFlag = "-log-level"
	failuresOnly = "warn"
)

// unformatted is the message for a template that is not formatted as templ formats it.
const unformatted = "%s is not formatted as templ formats it: run go generate ./internal/face/html\n"

func main() {
	os.Exit(run(os.Args[1:], "."))
}

// run checks or writes the templates under the root and their Go, as the arguments say.
func run(arguments []string, root string) int {
	writing, understood := modeOf(arguments)
	if !understood {
		fmt.Fprintln(os.Stderr, usage)
		return usageMistaken
	}
	folder := filepath.Join(root, templatesFolder)
	if writing {
		return write(folder)
	}
	return check(folder)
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

// templatesIn returns the paths of every template in the folder and below, relative to it, in order.
func templatesIn(folder fs.FS) ([]string, error) {
	templates := []string{}
	err := fs.WalkDir(folder, ".", func(path string, entry fs.DirEntry, err error) error {
		return keepTemplate(&templates, path, entry, err)
	})
	if err != nil {
		return nil, fmt.Errorf("find the templates: %w", err)
	}
	slices.Sort(templates)
	return templates, nil
}

// keepTemplate adds the path to the templates if it is one.
func keepTemplate(templates *[]string, path string, entry fs.DirEntry, err error) error {
	if err != nil {
		return err
	}
	if !entry.IsDir() && strings.HasSuffix(path, templateEnding) {
		*templates = append(*templates, path)
	}
	return nil
}

// write formats every template in the folder and below in place, then writes each one's Go.
func write(folder string) int {
	arguments := fmtcmd.Arguments{Files: []string{folder}}
	if err := fmtcmd.Run(logger(), nil, io.Discard, arguments); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return failed
	}
	writing := []string{pathFlag, folder, logLevelFlag, failuresOnly}
	if err := generatecmd.Run(context.Background(), io.Discard, os.Stderr, writing); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return failed
	}
	return succeeded
}

// check prints each template in the folder that is not formatted, and fails if there is one or if any Go does not
// match its template.
func check(folder string) int {
	templates := os.DirFS(folder)
	paths, err := templatesIn(templates)
	if err != nil {
		fmt.Fprintln(os.Stderr, folder, err)
		return failed
	}
	result := succeeded
	for _, path := range paths {
		whole := filepath.Join(folder, filepath.FromSlash(path))
		formatted, err := isFormatted(templates, path, whole)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return failed
		}
		if !formatted {
			fmt.Fprintf(os.Stderr, unformatted, whole)
			result = failed
		}
	}
	checking := []string{checkFlag, pathFlag, folder, logLevelFlag, failuresOnly}
	if err := generatecmd.Run(context.Background(), io.Discard, os.Stderr, checking); err != nil {
		fmt.Fprintln(os.Stderr, err)
		result = failed
	}
	return result
}

// isFormatted reports whether a template, at its path in the folder and its whole path, equals itself formatted by
// templ in memory.
func isFormatted(folder fs.FS, path, whole string) (bool, error) {
	written, err := fs.ReadFile(folder, path)
	if err != nil {
		return false, fmt.Errorf("read %s: %w", whole, err)
	}
	var formatted bytes.Buffer
	arguments := fmtcmd.Arguments{StdinFilepath: whole}
	if err := fmtcmd.Run(logger(), bytes.NewReader(written), &formatted, arguments); err != nil {
		return false, fmt.Errorf("format %s: %w", whole, err)
	}
	return bytes.Equal(written, formatted.Bytes()), nil
}

// logger returns the logger for templ's formatter, which reports failures only.
func logger() *slog.Logger {
	options := &slog.HandlerOptions{AddSource: false, Level: slog.LevelWarn, ReplaceAttr: nil}
	return slog.New(slog.NewTextHandler(os.Stderr, options))
}
