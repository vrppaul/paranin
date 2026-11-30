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
	"github.com/vrppaul/paranin/internal/face/card"
	"github.com/vrppaul/paranin/internal/release"
	"github.com/vrppaul/paranin/internal/typst"
)

// How cards is written after its command: the flag that draws again as the content changes (watchFlag), then the
// content folder and the cards' folder, by their places among the words past the flags
const (
	watchUsage     = "draw the cards again each time the content changes, until stopped"
	cardsPlace     = 1
	cardsArguments = 2
)

// The key of how many cards a drawing drew, which it logs
const drawnKey = "drawn"

// cardsAsked is what cards is asked to draw: the content folder the cards show, the folder they are written to, and
// whether to draw them again as the content changes.
type cardsAsked struct {
	content string
	cards   string
	watch   bool
}

// cardsAskedOf reads what cards is asked from the words after its command, and whether they are written right. A
// mistake is told of by the usage alone, as for any other command.
func cardsAskedOf(words []string) (cardsAsked, bool) {
	flags := flag.NewFlagSet(cardsCommand, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	watch := flags.Bool(watchFlag, false, watchUsage)
	if err := flags.Parse(words); err != nil || flags.NArg() != cardsArguments {
		return cardsAsked{content: "", cards: "", watch: false}, false
	}
	return cardsAsked{content: flags.Arg(contentPlace), cards: flags.Arg(cardsPlace), watch: *watch}, true
}

// cardDrawing draws the cards of a content folder's pages into the cards' folder, with Typst.
type cardDrawing struct {
	program typst.Program
	content string
	cards   string
}

// drawCards draws the cards asked for once, or, watching, again each time the content changes, until stopped, with
// the Typst found on the path.
func drawCards(asked cardsAsked) int {
	stopping, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	program, err := typst.NewProgram(stopping, typst.ProgramName, typst.FacesFolder)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return failed
	}
	drawing := cardDrawing{program: program, content: asked.content, cards: asked.cards}
	if !asked.watch {
		_, err := drawing.draw(stopping, time.Now())
		return checked(err, asked.content, asked.cards)
	}
	// the watch looks before the first drawing, so a change made while it draws is a change it sees
	changes := release.Watch(stopping, []string{asked.content}, lookInterval)
	drawing.watch(stopping, changes, slog.New(slog.NewTextHandler(os.Stderr, nil)))
	return succeeded
}

// watch draws the cards now, then again at each change of the content until the context ends, logging each drawing; a
// drawing with faults leaves the cards' folder as it was.
func (drawing cardDrawing) watch(stopping context.Context, changes <-chan struct{}, logger *slog.Logger) {
	for {
		drawn, err := drawing.draw(stopping, time.Now())
		if err != nil {
			logger.Error("the cards are not drawn", faultsKey, err.Error())
		} else {
			logger.Info("the cards are drawn", cardsKey, drawing.cards, drawnKey, drawn)
		}
		select {
		case <-stopping.Done():
			return
		case <-changes:
		}
	}
}

// draw draws the cards of every page that shows a preview from a moment on, a post dated later among them, as the
// content stands, and writes them to the cards' folder whole, and is how many it drew; nothing is written where the
// content has faults or a card cannot be drawn. A draft has no card (ADR-0005).
func (drawing cardDrawing) draw(ctx context.Context, moment time.Time) (int, error) {
	loaded, err := release.LoadContent(drawing.content, moment)
	if err != nil {
		return 0, err //nolint:wrapcheck // the content's faults, printed one a line as they come
	}
	drawn := []assets.DrawnCard{}
	for _, owned := range card.CardsOf(loaded.Sites.Settled) {
		picture, err := card.Draw(ctx, drawing.program, owned.Facts)
		if err != nil {
			return 0, fmt.Errorf("draw the card of %q: %w", owned.Path, err)
		}
		drawn = append(drawn, assets.DrawnCard{Path: owned.Path, Picture: picture})
	}
	return len(drawn), assets.WriteCards(drawing.cards, drawn)
}
