package main

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// The faults of a room.
var (
	errUnknownSide = errors.New("a room less a side the file names no length")
	errSideUnit    = errors.New("a room less a side in neither rem nor cells")
)

// The key of the screen a room lies across
const screenKey = "screen"

// A room has its sides either side of it, left and right
const roomSides = 2

// roomToken is a room as the file writes it: across a screen so many rem wide, less the lengths that stand either side
// of it, each named, counted in whole cells of the first face at a text style.
type roomToken struct {
	Name    string   `yaml:"name"`
	About   string   `yaml:"about"`
	Screen  *remSize `yaml:"screen"`
	Sides   []string `yaml:"sides"`
	CellsIn string   `yaml:"cells_in"`
}

// readRoom is a room read: its screen, the rem and the cells either side of it, and the style it is counted at.
type readRoom struct {
	name        string
	about       string
	screen      remSize
	remSides    remSize
	cellSides   wholeNumber
	cellsIn     string
	cellsInSize remSize
}

// readRoomToken reads a room, its sides each a length of the file in rem or in cells, its style one of the file's.
func readRoomToken(token roomToken, lengths []readLength, types []readType, named map[string]bool) (readRoom, error) {
	if err := checkToken(token.Name, token.About, named); err != nil {
		return readRoom{}, err
	}
	screen, err := counted(token.Screen, token.Name, screenKey)
	if err != nil {
		return readRoom{}, err
	}
	cellsInSize, err := styleSizeOf(token.Name, token.CellsIn, types)
	if err != nil {
		return readRoom{}, err
	}
	room := readRoom{
		name: token.Name, about: token.About, screen: screen, remSides: 0, cellSides: 0, cellsIn: token.CellsIn, cellsInSize: cellsInSize,
	}
	for _, side := range token.Sides {
		if err := room.takeSide(side, lengths); err != nil {
			return readRoom{}, err
		}
	}
	return room, nil
}

// takeSide adds a length the room has on either side of it, by its name, to its rem or to its cells.
func (room *readRoom) takeSide(side string, lengths []readLength) error {
	for _, length := range lengths {
		if length.name != side {
			continue
		}
		switch value := length.value.(type) {
		case remSize:
			room.remSides += value
		case cellCount:
			room.cellSides += wholeNumber(value)
		case textShare, gridShare:
			return fmt.Errorf("%w: %w: %q is less %q, which is in neither %s nor %s", errTokens, errSideUnit, room.name, side, remKey, cellsKey)
		}
		return nil
	}
	return fmt.Errorf("%w: %w: %q is less %q, which is no length of the file", errTokens, errUnknownSide, room.name, side)
}

// roomConstant is the Go of a room: the whole cells of the first face, of the advance given, that fit across its screen
// less the rem either side of it, rounded down, less the cells either side of it.
func roomConstant(room readRoom, advance remSize) goConstant {
	across := (room.screen - roomSides*room.remSides) / room.cellsInSize / advance
	cells := int(math.Floor(float64(across))) - roomSides*int(room.cellSides)
	spoken := strings.ReplaceAll(room.name, wordSeparator, nameWordSpace)
	return goConstant{
		name: room.name + drawnInJoint + room.cellsIn + cellsSuffix, about: fmt.Sprintf(cellsAbout, spoken, room.cellsIn), expression: strconv.Itoa(cells),
	}
}
