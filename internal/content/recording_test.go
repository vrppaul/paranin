package content

import (
	"encoding/binary"
	"math"
	"slices"
	"testing"
	"time"
)

// Where the fixture's clip stands in its profile, its recording's file, and the file's place in the content folder
const (
	tidyProjectIndex = 1
	tidySectionIndex = 1
	tidyClipFile     = "projects.list[1].sections[1].clip.file"
	tidyRecording    = "projects/tidy-tool/tidying.mp4"
)

// A recording's length is read from its file, its movie header's duration in the units of its timescale.
func TestARecordingsLengthIsReadFromItsFile(test *testing.T) {
	snapshot, err := Load(fixtureFolder(test))
	if err != nil {
		test.Fatalf("Load of the fixture = %v, want no error", err)
	}
	clip := snapshot.Profile.Projects.List[tidyProjectIndex].Sections[tidySectionIndex].Clip
	if want := 2 * time.Second; clip.Recording.Length != want {
		test.Errorf("the fixture recording's length = %v, want %v", clip.Recording.Length, want)
	}
}

// What a test's recordings are built of, as ISO/IEC 14496-12 spells an MP4: a box's header of eight bytes, the mark of
// a 64-bit size and of a box that runs to the file's end, the movie and its header boxes, the first version of the
// header with times and a duration of four bytes and the second with eight, and the 64-bit size's own eight bytes
const (
	standardHeaderBytes    = 8
	standardLargeSizeBytes = 8
	standardLargeSizeMark  = 1
	standardToTheEndMark   = 0
	standardMovieBox       = "moov"
	standardMovieHeaderBox = "mvhd"
	standardShortVersion   = 0
	standardLongVersion    = 1
	standardShortTimeBytes = 4
	standardLongTimeBytes  = 8
	standardHeaderTimes    = 2
)

// What a test's recordings hold: a timescale of a thousand units a second, a duration of two seconds in them, the size
// a box claims past what the file holds, a large box's body, a version no header has, and the duration of 2^63 units,
// past what a length holds
const (
	testTimescale      = 1000
	testDuration       = 2000
	testLength         = 2 * time.Second
	sizePastFile       = 1000
	largeBodyBytes     = 100_000
	unknownVersion     = 2
	pastLengthDuration = uint64(1) << 63
)

// A recording's length is read through the boxes as MP4 sizes them, a box of a 64-bit size, one that runs to the file's
// end and a movie after a large box of media among them.
func TestARecordingsBoxesAreReadAsTheirSizesSay(test *testing.T) {
	cases := []struct {
		name string
		body []byte
	}{
		{name: "a movie header of the first version", body: box(standardMovieBox, shortHeader(testTimescale, testDuration))},
		{name: "a movie header of the second version", body: box(standardMovieBox, longHeader(testTimescale, testDuration))},
		{name: "a box of a 64-bit size", body: largeBox(standardMovieBox, shortHeader(testTimescale, testDuration))},
		{name: "a box that runs to the file's end", body: sized(standardToTheEndMark, standardMovieBox, shortHeader(testTimescale, testDuration))},
		{name: "a movie after a large box of media", body: slices.Concat(box("mdat", make([]byte, largeBodyBytes)), box(standardMovieBox, shortHeader(testTimescale, testDuration)))},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			snapshot, err := Load(writtenFile(fixtureFolder(test), tidyRecording, string(testCase.body)))
			if err != nil {
				test.Fatalf("Load with the recording = %v, want no error", err)
			}
			clip := snapshot.Profile.Projects.List[tidyProjectIndex].Sections[tidySectionIndex].Clip
			if clip.Recording.Length != testLength {
				test.Errorf("the recording's length = %v, want %v", clip.Recording.Length, testLength)
			}
		})
	}
}

// A file whose boxes are cut short or claim more than it holds, or whose movie header is empty, of no version known or
// of no timescale, or whose length is none or passes what one holds, is no recording, and its clip is the one fault of
// the load.
func TestAFileThatHoldsNoLengthIsNoRecording(test *testing.T) {
	cases := []struct {
		name string
		body []byte
	}{
		{name: "an empty file", body: []byte{}},
		{name: "a box's header cut short", body: []byte{0, 0, 0}},
		{name: "a box's size past the file", body: sized(sizePastFile, standardMovieBox, shortHeader(testTimescale, testDuration))},
		{name: "a 64-bit size past the file", body: largeSized(sizePastFile, standardMovieBox, shortHeader(testTimescale, testDuration))},
		{name: "a 64-bit size under its header", body: largeSized(standardHeaderBytes, standardMovieBox, shortHeader(testTimescale, testDuration))},
		{name: "an empty movie header", body: box(standardMovieBox, box(standardMovieHeaderBox))},
		{name: "a movie header of no version known", body: box(standardMovieBox, box(standardMovieHeaderBox, []byte{unknownVersion, 0, 0, 0}))},
		{name: "a movie header of no timescale", body: box(standardMovieBox, shortHeader(0, testDuration))},
		{name: "a length past what one holds", body: box(standardMovieBox, longHeader(testTimescale, pastLengthDuration))},
		{name: "a length of nought, as a fragmented recording's", body: box(standardMovieBox, shortHeader(testTimescale, 0))},
		{name: "the first version's unknown length", body: box(standardMovieBox, shortHeader(testTimescale, math.MaxUint32))},
		{name: "the second version's unknown length", body: box(standardMovieBox, longHeader(testTimescale, math.MaxUint64))},
	}
	want := placedFault{file: profileFile, field: tidyClipFile, line: 0, kind: FaultNotARecording}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			faults := placedFaultsOf(faultsOf(test, writtenFile(fixtureFolder(test), tidyRecording, string(testCase.body))))
			if !slices.Equal(faults, []placedFault{want}) {
				test.Errorf("faults with the recording = %+v, want %+v alone", faults, want)
			}
		})
	}
}

// box is an MP4 box as a test builds it: its size, counting it whole, its type, and what it holds.
func box(kind string, inside ...[]byte) []byte {
	body := slices.Concat(inside...)
	return sized(uint32(standardHeaderBytes+len(body)), kind, body)
}

// sized is a box that claims a size of its own, whatever it holds.
func sized(size uint32, kind string, body []byte) []byte {
	return slices.Concat(binary.BigEndian.AppendUint32(nil, size), []byte(kind), body)
}

// largeBox is a box whose size follows its type in eight bytes.
func largeBox(kind string, body []byte) []byte {
	return largeSized(uint64(standardHeaderBytes+standardLargeSizeBytes+len(body)), kind, body)
}

// largeSized is a box of a 64-bit size that claims a size of its own, whatever it holds.
func largeSized(size uint64, kind string, body []byte) []byte {
	return slices.Concat(binary.BigEndian.AppendUint32(nil, standardLargeSizeMark), []byte(kind), binary.BigEndian.AppendUint64(nil, size), body)
}

// shortHeader is a movie header of the first version: its version and flags, its two times, its timescale and its
// duration, four bytes each but the first.
func shortHeader(timescale, duration uint32) []byte {
	times := make([]byte, standardHeaderTimes*standardShortTimeBytes)
	fields := slices.Concat([]byte{standardShortVersion, 0, 0, 0}, times, binary.BigEndian.AppendUint32(nil, timescale), binary.BigEndian.AppendUint32(nil, duration))
	return box(standardMovieHeaderBox, fields)
}

// longHeader is a movie header of the second version, its times and its duration eight bytes each.
func longHeader(timescale uint32, duration uint64) []byte {
	times := make([]byte, standardHeaderTimes*standardLongTimeBytes)
	fields := slices.Concat([]byte{standardLongVersion, 0, 0, 0}, times, binary.BigEndian.AppendUint32(nil, timescale), binary.BigEndian.AppendUint64(nil, duration))
	return box(standardMovieHeaderBox, fields)
}
