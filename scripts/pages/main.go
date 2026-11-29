// Command pages draws the pages of the fixture site, the content, the build and the cards the Go tests run on, as the
// real server answers a browser, for the page's own tests (web/tests): its controllers run over markup the HTML face
// draws, never over a copy kept in git. Vitest's global setup runs it once for each run.
//
// Its usage, from the repository's root:
//
//	go run ./scripts/pages <folder> <path>...
//
// For each path, a path alone with no query, it writes the body of the answer to a request for it, a browser's Accept
// in its head, to <folder>/<path> with ".html" after it, the path of "/" being index.html; whatever the status, so a
// path of no page is drawn as the page of no page. The folder is there already; it makes the folders the files stand in
// and prints nothing. It exits with 0 when every page is written, 1 when the release does not open or a file is not
// written, and 2 when it is run with no folder or no path.
package main

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"strings"
	"time"

	"github.com/vrppaul/paranin/internal/assets"
	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/content"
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

// How the command is written, and the fixture folders it opens a release of, from the repository's root
const (
	usage         = "usage: go run ./scripts/pages <folder> <path>..."
	contentFolder = "internal/content/testdata/content"
	buildFolder   = "internal/assets/testdata/build"
	cardsFolder   = "internal/assets/testdata/cards"
)

// What a request for a page carries, as a browser's does: the types it takes, HTML first
const browserAccept = "text/html,application/xhtml+xml;q=0.9,*/*;q=0.8"

// How a page is named in the folder: the file of the site's root, the ending of every file, who may read what is
// written, and who may enter a folder
const (
	rootFile   = "index"
	fileEnding = ".html"
	fileMode   = 0o644
	folderMode = 0o755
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

// drawPages writes the page of each path into a folder that is there already.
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
	for _, requested := range paths {
		if err := writePage(server, root, requested); err != nil {
			return fmt.Errorf("draw %q: %w", requested, err)
		}
	}
	return nil
}

// fixtureServer is the site's server over a release of the fixture folders, its content held to the day it is drawn on
// and its cards to nothing.
func fixtureServer() (*web.Server, error) {
	folders := release.Folders{Content: contentFolder, Build: buildFolder, Cards: cardsFolder}
	checks := release.Checks{
		Content: func(loaded *content.Snapshot) error { return compose.Check(loaded, time.Now()) },
		Cards:   func(*content.Snapshot, *assets.Cards) error { return nil },
	}
	store, err := release.Open(folders, checks)
	if err != nil {
		return nil, fmt.Errorf("open the release: %w", err)
	}
	return web.New(store, release.DeriveFromContent(store, compose.Prepare), false, ""), nil
}

// writePage writes the body of the answer to a request for a path into a folder opened as a root, at the file the path
// names.
func writePage(server http.Handler, root *os.Root, requested string) error {
	request := httptest.NewRequest(http.MethodGet, requested, nil)
	request.Header.Set("Accept", browserAccept)
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	file := fileOf(requested)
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
