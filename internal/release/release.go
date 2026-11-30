// Package release holds what the site serves: a release's content, its front-end build, and what Typst drew of it, its
// pages' cards and the CV, loaded
// together and held as one snapshot that nothing changes after (docs/ARCHITECTURE.md, ADR-0003, ADR-0004, ADR-0005).
// A page names the files of the build it was drawn with, so the parts are never swapped apart: a load that fails in any
// keeps all as they were. Beside each part's own load, a release holds its content to the site's own check and its
// cards to every page a preview shows, which only a composed site knows. A store composes each snapshot once and runs
// every drawing a host registered over that composition before it swaps the whole in, so no request or session
// composes or draws (store.go). Watch looks at folders in a goroutine of its own, until its context ends, and says when
// they changed and held still, for whoever reloads or draws again (watch.go). A folder on disk is read so no read
// leaves it (ReadFolder).
package release

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"time"

	"github.com/vrppaul/paranin/internal/assets"
	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/content"
)

// Folders are where a release is read from on disk, by their paths: its content, its front-end build, and what the
// build drew with Typst, the pages' cards and the CV.
type Folders struct {
	Content string
	Build   string
	Drawn   string
}

// Paths are the paths of every folder of a release, which a watch looks at.
func (folders Folders) Paths() []string {
	return []string{folders.Content, folders.Build, folders.Drawn}
}

// ReadFolder reads a folder on disk through one root (os.Root), opened for the read and closed after it: no read
// leaves the folder, by a link inside it among others, and every file of the read comes from the folder its path
// named as the read began, so a release switched in by a link while one is read is read whole at the next.
func ReadFolder[Value any](folderPath string, read func(fs.FS) (Value, error)) (Value, error) {
	root, err := os.OpenRoot(folderPath)
	if err != nil {
		var none Value
		return none, fmt.Errorf("open the folder %q: %w", folderPath, err)
	}
	value, err := read(root.FS())
	return value, errors.Join(err, root.Close())
}

// Snapshot is a release as one load read it, its content prepared once for every composition of it.
type Snapshot struct {
	Content  *content.Snapshot
	Build    *assets.Build
	Drawn    *assets.Drawn
	Prepared *compose.Prepared
}

// Load reads the three parts of a release and checks each whole, the content by the site's own check too
// (compose.Check), and what was drawn holding the CV as a PDF (assets.LoadDrawn), from a moment on: a snapshot, or
// every fault of any part. Once all load, it holds them together: a snapshot, or the faults of every page a preview
// shows from the moment on whose card the drawn folder lacks, and of every
// widget a post shows whose code the build lacks or whose props its schema refuses. Beside the snapshot it hands back
// the site the public reads at the moment, which the check composed, so a store serving the public composes it no more.
func Load(folders Folders, moment time.Time) (*Snapshot, compose.Site, error) {
	loaded, contentErr := LoadContent(folders.Content, moment)
	build, buildErr := ReadFolder(folders.Build, assets.Load)
	drawn, drawnErr := ReadFolder(folders.Drawn, assets.LoadDrawn)
	var none compose.Site
	if err := errors.Join(contentErr, buildErr, drawnErr); err != nil {
		return nil, none, err
	}
	if err := errors.Join(missingCardsOf(loaded.Sites.Settled, drawn), widgetFaults(loaded.Content, build)); err != nil {
		return nil, none, err
	}
	return &Snapshot{Content: loaded.Content, Build: build, Drawn: drawn, Prepared: loaded.Prepared}, loaded.Sites.At, nil
}

// LoadedContent is a content folder loaded as the site loads it: its snapshot, the snapshot prepared for composing, and
// the public's site at the moment of the load and once every post dated later is out, which the check composed.
type LoadedContent struct {
	Content  *content.Snapshot
	Prepared *compose.Prepared
	Sites    compose.Sites
}

// LoadContent loads a content folder and holds it to the site's own check as of a moment, as a release's load does:
// the faults of the folder, one a line, or its snapshot and the sites the check composed.
func LoadContent(folderPath string, moment time.Time) (LoadedContent, error) {
	snapshot, err := ReadFolder(folderPath, content.Load)
	if err != nil {
		var none LoadedContent
		return none, err
	}
	prepared := compose.Prepare(snapshot)
	sites, err := compose.Check(prepared, moment)
	return LoadedContent{Content: snapshot, Prepared: prepared, Sites: sites}, err //nolint:wrapcheck // the content's faults, printed one a line as they come
}

// What a post is refused with that shows a widget the build holds no code for, by the widget's name and its
// component's path from web/; and one that shows a widget with a prop its schema refuses, by the widget's name, the
// prop's place in its props, a JSON Pointer, and what the schema says of it
const (
	noCodeProblem       = "shows the widget %q, whose component, web/%s, the page's build holds no code of"
	refusedPropsProblem = "shows the widget %q with props%s its schema refuses: %s"
)

// widgetFaults are the faults of every widget a post shows, in any language and version, whose code the build lacks or
// whose props its schema refuses, each where the post's file shows it; none where the build holds every one and its
// schema takes its props.
func widgetFaults(loaded *content.Snapshot, build *assets.Build) error {
	faults := content.Faults{}
	for _, shown := range shownWidgets(loaded) {
		name := shown.Widget.Name
		if !build.HoldsWidget(name) {
			faults = append(faults, content.Fault{File: shown.File, Field: "", Line: shown.Line, Kind: content.FaultNamesNothing, Problem: fmt.Sprintf(noCodeProblem, name, assets.WidgetSource(name))})
		}
		for _, refused := range build.RefusedProps(name, shown.Widget.Props) {
			faults = append(faults, content.Fault{File: shown.File, Field: "", Line: shown.Line, Kind: content.FaultRefusedProps, Problem: fmt.Sprintf(refusedPropsProblem, name, refused.Prop, refused.Rule)})
		}
	}
	if len(faults) > 0 {
		return faults
	}
	return nil
}

// shownWidgets are the widgets the posts of a snapshot show, in every language.
func shownWidgets(loaded *content.Snapshot) []content.ShownWidget {
	shown := []content.ShownWidget{}
	for _, edition := range loaded.Editions() {
		for _, post := range edition.Posts {
			shown = append(shown, post.Widgets...)
		}
	}
	return shown
}
