package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/vrppaul/paranin/internal/assets"
	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/face/card"
	"github.com/vrppaul/paranin/internal/face/pdf"
	"github.com/vrppaul/paranin/internal/release"
	"github.com/vrppaul/paranin/internal/typst"
)

// How draw is written after its command: the flag that draws again as the content changes (watchFlag), then the
// content folder and the drawn folder, by their places among the words past the flags
const (
	watchUsage     = "draw again each time the content changes, until stopped"
	drawnPlace     = 1
	drawnArguments = 2
)

// The key of how many cards a drawing drew, which it logs; and how a fault of printing the CV is told
const (
	cardsDrawnKey = "cards"
	printFault    = "print the CV: %w"
)

// drawingAsked is what draw is asked to draw: the content folder the cards and the CV show, the folder they are
// written to, and whether to draw them again as the content changes.
type drawingAsked struct {
	content string
	drawn   string
	watch   bool
}

// drawingAskedOf reads what draw is asked from the words after its command, and whether they are written right. A
// mistake is told of by the usage alone, as for any other command.
func drawingAskedOf(words []string) (drawingAsked, bool) {
	flags := flag.NewFlagSet(drawCommand, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	watch := flags.Bool(watchFlag, false, watchUsage)
	if err := flags.Parse(words); err != nil || flags.NArg() != drawnArguments {
		return drawingAsked{content: "", drawn: "", watch: false}, false
	}
	return drawingAsked{content: flags.Arg(contentPlace), drawn: flags.Arg(drawnPlace), watch: *watch}, true
}

// typstDrawing draws what Typst draws of a content folder, its pages' cards and the CV, into the drawn folder.
type typstDrawing struct {
	program typst.Program
	content string
	drawn   string
}

// draw draws what is asked once, or, watching, again each time the content changes, until stopped, with the Typst
// found on the path.
func draw(asked drawingAsked) int {
	stopping, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	program, err := typst.NewProgram(stopping, typst.ProgramName, typst.FacesFolder)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return failed
	}
	drawing := typstDrawing{program: program, content: asked.content, drawn: asked.drawn}
	if !asked.watch {
		_, err := drawing.draw(stopping, time.Now())
		return checked(err, asked.content, asked.drawn)
	}
	// the watch looks before the first drawing, so a change made while it draws is a change it sees
	changes := release.Watch(stopping, []string{asked.content}, lookInterval)
	drawing.watch(stopping, changes, slog.New(slog.NewTextHandler(os.Stderr, nil)))
	return succeeded
}

// watch draws now, then again at each change of the content until the context ends, logging each drawing; a drawing
// with faults leaves the drawn folder as it was.
func (drawing typstDrawing) watch(stopping context.Context, changes <-chan struct{}, logger *slog.Logger) {
	for {
		drawn, err := drawing.draw(stopping, time.Now())
		if err != nil {
			logger.Error("nothing is drawn", faultsKey, err.Error())
		} else {
			logger.Info("the cards and the CV are drawn", drawnKey, drawing.drawn, cardsDrawnKey, drawn)
		}
		select {
		case <-stopping.Done():
			return
		case <-changes:
		}
	}
}

// draw draws the cards of every page that shows a preview from a moment on, a post dated later among them, and the
// CV, as the content stands, and writes them to the drawn folder whole, and is how many cards it drew; nothing is
// written where the content has faults or anything cannot be drawn. A draft has no card (ADR-0005).
func (drawing typstDrawing) draw(ctx context.Context, moment time.Time) (int, error) {
	loaded, err := release.LoadContent(drawing.content, moment)
	if err != nil {
		return 0, err //nolint:wrapcheck // the content's faults, printed one a line as they come
	}
	cards := []assets.DrawnCard{}
	for _, owned := range card.CardsOf(loaded.Sites.Settled) {
		picture, err := card.Draw(ctx, drawing.program, owned.Facts)
		if err != nil {
			return 0, fmt.Errorf("draw the card of %q: %w", owned.Path, err)
		}
		cards = append(cards, assets.DrawnCard{Path: owned.Path, Picture: picture})
	}
	settled := loaded.Sites.Settled
	facts, err := pdf.FactsOf(compose.PrintedCV(loaded.Content), settled.Own.Frame, settled.Addresses)
	if err != nil {
		return 0, fmt.Errorf(printFault, err)
	}
	printedCV, err := pdf.Draw(ctx, drawing.program, facts)
	if err != nil {
		return 0, fmt.Errorf(printFault, err)
	}
	return len(cards), assets.WriteDrawn(drawing.drawn, assets.Drawing{Cards: cards, PrintedCV: printedCV})
}
