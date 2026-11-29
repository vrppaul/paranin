// Command pages draws the pages of the fixture site, the content, the build and the cards the Go tests run on, as the
// real server answers a browser, for the page's own tests (web/tests): its controllers run over markup the HTML face
// draws, never over a copy kept in git. Vitest's global setup runs it once for each run.
//
// It draws at the real clock, as the server reads it: only the career line moves with the calendar, which no test
// reads.
//
// Its usage, from the repository's root:
//
//	go run ./scripts/pages <folder> <path>...
//
// For each path, a path alone with no query, it writes the body of the answer to a request for it, a browser's Accept
// in its head, to a file of the folder, whatever the status, so a path of no page is drawn as the page of no page; and
// it writes manifest.json beside them, the file of each path by the path. The folder is there already; it makes the
// folders the files stand in and prints nothing. It exits with 0 when every page is written, 1 when the release does
// not open or a file is not written, and 2 when it is run with no folder or no path.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"strings"

	"github.com/vrppaul/paranin/internal/assets"
	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/content"
	"github.com/vrppaul/paranin/internal/fixturesite"
	"github.com/vrppaul/paranin/internal/hosting/web"
	"github.com/vrppaul/paranin/internal/release"
)

// What the program exits with
const (
	succeeded     = 0
	failed        = 1
	usageMistaken = 2
)

// The arguments before the paths: the folder the pages are written to
const folderCount = 1

// How the command is written, and what a request for a page carries, as a browser's does: the types it takes, HTML
// first
const (
	usage         = "usage: go run ./scripts/pages <folder> <path>..."
	browserAccept = "text/html,application/xhtml+xml;q=0.9,*/*;q=0.8"
)

// How a page is named in the folder: the file of the site's root, the ending of every file, the manifest of the files,
// who may read what is written, and who may enter a folder
const (
	rootFile     = "index"
	fileEnding   = ".html"
	manifestFile = "manifest.json"
	fileMode     = 0o644
	folderMode   = 0o755
)

func main() {
	os.Exit(run(os.Args[1:]))
}

// run draws the pages the arguments name, the folder first, into it.
func run(arguments []string) int {
	if len(arguments) <= folderCount {
		fmt.Fprintln(os.Stderr, usage)
		return usageMistaken
	}
	if err := drawPages(arguments[0], arguments[folderCount:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return failed
	}
	return succeeded
}

// drawPages writes the page of each path into a folder that is there already, and the manifest of their files.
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
	if err := root.WriteFile(manifestFile, manifest, fileMode); err != nil {
		return fmt.Errorf("write the manifest %q: %w", manifestFile, err)
	}
	return nil
}

// fixtureServer is the site's server over a release of the fixture folders, its content held to the fixture's day and
// its cards to nothing.
func fixtureServer() (*web.Server, error) {
	folders := release.Folders{Content: fixturesite.ContentFolder, Build: fixturesite.BuildFolder, Cards: fixturesite.CardsFolder}
	checks := release.Checks{
		Content: func(loaded *content.Snapshot) error { return compose.Check(loaded, fixturesite.Day()) },
		Cards:   func(*content.Snapshot, *assets.Cards) error { return nil },
	}
	store, err := release.Open(folders, checks)
	if err != nil {
		return nil, fmt.Errorf("open the release: %w", err)
	}
	return web.New(store, release.DeriveFromContent(store, compose.Prepare), false, ""), nil
}

// writePage writes the body of the answer to a request for a path into a folder opened as a root, at a file.
func writePage(server http.Handler, root *os.Root, requested, file string) error {
	request := httptest.NewRequest(http.MethodGet, requested, nil)
	request.Header.Set("Accept", browserAccept)
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	if err := root.MkdirAll(path.Dir(file), folderMode); err != nil {
		return fmt.Errorf("make the folder of %q: %w", file, err)
	}
	if err := root.WriteFile(file, response.Body.Bytes(), fileMode); err != nil {
		return fmt.Errorf("write %q: %w", file, err)
	}
	return nil
}

// fileOf is the file a page is written to, from the folder: its path, with no slash at its start, and the ending.
func fileOf(requested string) string {
	name := strings.Trim(path.Clean(requested), "/")
	if name == "" {
		name = rootFile
	}
	return name + fileEnding
}
