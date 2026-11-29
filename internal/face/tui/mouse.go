package tui

import (
	"slices"

	tea "charm.land/bubbletea/v2"
)

// The lines a step of the wheel scrolls, as Neovim's mousescroll ver:3
const wheelLines = 3

// clicked is the model after a press of a button of the mouse, as Neovim with mouse=nvi and tmux with mouse on take
// it, in normal mode alone and from the left button alone: on the footer what the key its part names does, on a link
// a key goes to what Enter on it does. With the window of keys open any click closes it, as any key does, and does
// nothing more, since the window hides what lies under it.
func (model Model) clicked(click tea.Mouse) (Model, tea.Cmd) {
	switch model.mode.(type) {
	case searchMode, commandMode:
		return model, nil
	case keysMode:
		model.mode = normalMode{topPending: false}
		return model, nil
	case normalMode:
	}
	if click.Button != tea.MouseLeft {
		return model, nil
	}
	model = model.pendingAndSaidCleared()
	frame := model.screen.frame
	if click.Y == frame.footerAt() {
		return model.footerClicked(click.X)
	}
	clicked, action := model.screen.clickedOn(click.Y-frame.pageTop(), click.X-frame.left)
	return model.withScreen(clicked).followed(action), nil
}

// footerClicked is the model after a click on a column of the footer: a window chosen, as its digit chooses it; a
// session not shown shown as its reader left it; the window of keys opened, as ? opens it; or nothing.
func (model Model) footerClicked(column int) (Model, tea.Cmd) {
	spot, found := model.screen.footerSpotAt(column)
	if !found {
		return model, nil
	}
	switch target := spot.leads.(type) {
	case windowTarget:
		return model.withScreen(model.screen.choose(target.place)), nil
	case sessionTarget:
		return model.switchedTo(target.session), nil
	case keysTarget:
		return model.openKeys()
	case noTarget:
	}
	return model, nil
}

// footerSpotAt is the item of the footer a column of the screen holds, on the chosen tab, and whether one does.
func (screen screen) footerSpotAt(column int) (footerSpot, bool) {
	spots := screen.drawn.tabs[screen.chosen].footerSpots
	found := slices.IndexFunc(spots, func(placed footerSpot) bool { return placed.columns.holds(column) })
	if found < 0 {
		return footerSpot{columns: columnSpan{start: 0, end: 0}, leads: noTarget{}}, false
	}
	return spots[found], true
}

// wheeled is the model after a step of the wheel, in normal mode alone: the page scrolled three lines down or up, as
// the keys scroll it, which on a tab with links keeps the link the keys stand on in sight. Its left and right, and any
// button reported as a wheel's, do nothing.
func (model Model) wheeled(wheel tea.Mouse) (Model, tea.Cmd) {
	switch model.mode.(type) {
	case searchMode, commandMode, keysMode:
		return model, nil
	case normalMode:
	}
	lines := wheelLines
	switch wheel.Button {
	case tea.MouseWheelDown:
	case tea.MouseWheelUp:
		lines = -wheelLines
	case tea.MouseNone, tea.MouseLeft, tea.MouseMiddle, tea.MouseRight, tea.MouseWheelLeft, tea.MouseWheelRight,
		tea.MouseBackward, tea.MouseForward, tea.MouseButton10, tea.MouseButton11:
		return model, nil
	}
	model = model.pendingAndSaidCleared()
	shown := model.screen
	return model.withScreen(shown.scrolledTo(shown.positions[shown.chosen].scroll + lines)), nil
}
