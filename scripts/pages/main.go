// Command pages draws the pages of the fixture site as the real server answers a browser, for the page's own tests
// (web/tests), so their controllers run over the markup the HTML face draws and not over a copy kept in git. Vitest's
// global setup runs it once per run.
//
//	go run ./scripts/pages <folder> <path>...
//
// It writes the answer to each path (no query) into the existing folder, whatever the status, so a missing page is
// drawn as the 404 page, and writes manifest.json mapping each path to its file. It prints nothing and exits 0 when
// every page is written, 1 when the release does not open or a file is not written, and 2 when run with no folder, no
// path, or a path no request can name (one that does not start with a slash, or holds a query, a fragment, a space or
// a control character); it checks every path before it draws.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"os"
	"path"
	"strings"
	"unicode"

	"github.com/vrppaul/paranin/internal/alert"
	"github.com/vrppaul/paranin/internal/atomicfile"
	"github.com/vrppaul/paranin/internal/events"
	"github.com/vrppaul/paranin/internal/fixturesite"
	"github.com/vrppaul/paranin/internal/hosting/web"
	"github.com/vrppaul/paranin/internal/letter"
	"github.com/vrppaul/paranin/internal/release"
	"github.com/vrppaul/paranin/internal/visitors"
)

// The exit codes.
const (
	succeeded     = 0
	failed        = 1
	usageMistaken = 2
)

// folderCount is the number of arguments before the paths: the folder the pages are written to.
const folderCount = 1

// The usage text and the Accept header of a request, as a browser sends it: HTML first.
const (
	usage         = "usage: go run ./scripts/pages <folder> <path>..."
	browserAccept = "text/html,application/xhtml+xml;q=0.9,*/*;q=0.8"
)

// How a path argument is judged and refused.
const (
	// pathStart is what every request path begins with.
	pathStart = "/"
	// pathEndMarks are the marks that begin a query and a fragment, which a path argument does not hold.
	pathEndMarks = "?#"
	// badPathFormat is the line on standard error for a path no request can name, which it takes quoted.
	badPathFormat = "not a path a request can name: %q\n"
)

// The file names in the folder: the file of the site's root, the ending of every file, and the manifest.
const (
	rootFile     = "index"
	fileEnding   = ".html"
	manifestFile = "manifest.json"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

// run draws the pages the arguments name into the folder, the first argument.
func run(arguments []string) int {
	if len(arguments) <= folderCount {
		fmt.Fprintln(os.Stderr, usage)
		return usageMistaken
	}
	paths := arguments[folderCount:]
	for _, requested := range paths {
		if !isRequestPath(requested) {
			fmt.Fprintf(os.Stderr, badPathFormat, requested)
			return usageMistaken
		}
	}
	if err := drawPages(arguments[0], paths); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return failed
	}
	return succeeded
}

// isRequestPath reports whether a request can name the path: it starts with a slash and is a URL path alone, with no
// query, fragment, space or control character, which httptest.NewRequest would panic on.
func isRequestPath(requested string) bool {
	if !strings.HasPrefix(requested, pathStart) || strings.ContainsAny(requested, pathEndMarks) {
		return false
	}
	if strings.IndexFunc(requested, isSpaceOrControl) >= 0 {
		return false
	}
	_, err := url.ParseRequestURI(requested)
	return err == nil
}

// isSpaceOrControl reports whether the letter is white space or a control character.
func isSpaceOrControl(letter rune) bool {
	return unicode.IsSpace(letter) || unicode.IsControl(letter)
}

// drawPages writes the page of each path into the existing folder, and the manifest of the files.
func drawPages(folder string, paths []string) (err error) {
	server, err := fixtureServer()
	if err != nil {
		return fmt.Errorf("open the fixture release: %w", err)
	}
	root, err := os.OpenRoot(folder)
	if err != nil {
		return fmt.Errorf("open the folder %q: %w", folder, err)
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	files := make(map[string]string, len(paths))
	for _, requested := range paths {
		file := fileOf(requested)
		if err := writePage(server, root, requested, file); err != nil {
			return fmt.Errorf("draw %q: %w", requested, err)
		}
		files[requested] = file
	}
	manifest, err := json.Marshal(files)
	if err != nil {
		return fmt.Errorf("write the manifest: %w", err)
	}
	if err := root.WriteFile(manifestFile, manifest, atomicfile.FileMode); err != nil {
		return fmt.Errorf("write the manifest %q: %w", manifestFile, err)
	}
	return nil
}

// fixtureServer returns the site's server over a release of the fixture folders, as the public sees it; it draws
// pages alone, no letter is posted to it, and it reloads nothing, so it tells no one of a release refused.
func fixtureServer() (*web.Server, error) {
	folders := release.Folders{Content: fixturesite.ContentFolder, Build: fixturesite.BuildFolder, Drawn: fixturesite.DrawnFolder}
	quiet := slog.New(slog.DiscardHandler)
	store := release.NewStore(folders, false, alert.NewLines(quiet))
	server := web.New(store, web.Settings{
		IndexNowKey: "", Letters: noLetters{}, TrustProxy: false, Logger: quiet, Recorder: noReaders{}, Visitors: noReaders{},
	})
	if err := store.Open(); err != nil {
		return nil, fmt.Errorf("open the release: %w", err)
	}
	return server, nil
}

// noLetters answers every letter as sent, as its fields read, and keeps none: the pages drawn are only read.
type noLetters struct{}

func (noLetters) Receive(_ context.Context, fields letter.Fields, offer letter.Offer, _ netip.Addr) letter.Outcome {
	written, _, _ := letter.Read(fields, offer)
	return letter.Sent{Letter: written}
}

// noReaders records nothing, names no one and judges no letter: the pages drawn are no reader's.
type noReaders struct{}

func (noReaders) Record(events.Event) {}

func (noReaders) LetterTooSoon(context.Context, events.Event, events.Writing) bool { return false }

func (noReaders) Of(visitors.Arrival) events.Visitor {
	var nobody events.Visitor
	return nobody
}

// writePage writes the body of the answer for the path to the file, in the folder opened as a root.
func writePage(server http.Handler, root *os.Root, requested, file string) error {
	request := httptest.NewRequest(http.MethodGet, requested, nil)
	request.Header.Set("Accept", browserAccept)
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	if err := root.MkdirAll(path.Dir(file), atomicfile.FolderMode); err != nil {
		return fmt.Errorf("make the folder of %q: %w", file, err)
	}
	if err := root.WriteFile(file, response.Body.Bytes(), atomicfile.FileMode); err != nil {
		return fmt.Errorf("write %q: %w", file, err)
	}
	return nil
}

// fileOf returns the file a page is written to, relative to the folder: its path without the leading slash, plus the
// file ending.
func fileOf(requested string) string {
	name := strings.Trim(path.Clean(requested), "/")
	if name == "" {
		name = rootFile
	}
	return name + fileEnding
}
