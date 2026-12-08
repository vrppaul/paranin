// Package monitoring_test holds the dashboards and the daily totals to the record they read: each message, key and
// value they quote is one the code writes.
package monitoring_test

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/events"
)

// The files that quote the record, and the code that writes it
const (
	dashboardsGlob = "dashboards/*.json"
	totalsFile     = "totals.yaml"
	codeRoot       = "../internal"
	goSuffix       = ".go"
	testSuffix     = "_test.go"
)

// quotedMessage is a log message a query selects by, `_msg:="..."`, escaped as a dashboard's JSON escapes it or not.
var quotedMessage = regexp.MustCompile(`_msg:=\\?"([^"\\]+)\\?"`)

// quotedFiles are the dashboards and the totals, joined.
func quotedFiles(test *testing.T) string {
	test.Helper()
	paths, err := filepath.Glob(dashboardsGlob)
	if err != nil || len(paths) == 0 {
		test.Fatalf("list %s: %v (%d found)", dashboardsGlob, err, len(paths))
	}
	var joined strings.Builder
	for _, path := range append(paths, totalsFile) {
		written, err := os.ReadFile(path)
		if err != nil {
			test.Fatalf("read %s: %v", path, err)
		}
		joined.Write(written)
	}
	return joined.String()
}

// codeWritten is the source of every file of the code that is no test, joined.
func codeWritten(test *testing.T) string {
	test.Helper()
	var joined strings.Builder
	err := filepath.WalkDir(codeRoot, func(path string, entry fs.DirEntry, walkErr error) error {
		return appendCode(&joined, path, entry, walkErr)
	})
	if err != nil {
		test.Fatalf("read the code under %s: %v", codeRoot, err)
	}
	return joined.String()
}

// appendCode adds the file at a path to the source, where it is Go and no test.
func appendCode(source *strings.Builder, path string, entry fs.DirEntry, walkErr error) error {
	if walkErr != nil || entry.IsDir() || !strings.HasSuffix(path, goSuffix) || strings.HasSuffix(path, testSuffix) {
		return walkErr
	}
	written, err := os.ReadFile(path)
	source.Write(written)
	return err
}

// valuesQueried are the values a query gives a key, written `key:value` or `key:in(first, second)`; a key of another
// (`detail.step` for `step`) is no match.
func valuesQueried(quoted, key string) []string {
	pattern := regexp.MustCompile(`(?:^|[^.\w])` + regexp.QuoteMeta(key) + `:(?:in\(([^)]*)\)|([\w.]+))`)
	var values []string
	for _, match := range pattern.FindAllStringSubmatch(quoted, -1) {
		values = append(values, strings.FieldsFunc(match[1]+match[2], func(char rune) bool { return char == ',' || char == ' ' })...)
	}
	return values
}

func TestEveryLogMessageTheDashboardsSelectByIsWrittenByTheCode(test *testing.T) {
	matches := quotedMessage.FindAllStringSubmatch(quotedFiles(test), -1)
	if len(matches) == 0 {
		test.Fatal("the dashboards select by no log message; the pattern that finds them is stale")
	}
	code := codeWritten(test)
	for _, match := range matches {
		if !strings.Contains(code, `"`+match[1]+`"`) {
			test.Errorf("a query selects by the message %q, which no code writes", match[1])
		}
	}
}

// The prefix a query names a key of an event's detail by
const detailPrefix = "detail."

func TestEveryKeyTheQueriesNameIsOneALineWrites(test *testing.T) {
	var written bytes.Buffer
	event := events.Event{
		Face: events.FaceWeb, Format: events.FormatNone, Page: "/", PageKind: "post", OwnAddress: true, Language: "",
		Visitor:  events.Visitor{ID: "a1b2", Agent: events.Agent{Kind: events.AgentBrowser}},
		Referrer: events.Referrer{}, Campaign: events.Campaign{}, Session: "",
		Detail: events.Request{Status: http.StatusMovedPermanently, Answer: events.AnswerMoved, Move: events.MoveHTTPS, Prefetch: false, Took: 0},
	}
	if err := events.NewLines(&written).Write([]events.Event{event}); err != nil {
		test.Fatalf("write an event: %v", err)
	}
	var line, detail map[string]json.RawMessage
	if err := json.Unmarshal(written.Bytes(), &line); err != nil {
		test.Fatalf("read the line %q: %v", written.String(), err)
	}
	if err := json.Unmarshal(line["detail"], &detail); err != nil {
		test.Fatalf("read the detail of the line %q: %v", written.String(), err)
	}
	for key, value := range detail {
		line[detailPrefix+key] = value
	}
	quoted := quotedFiles(test)
	for _, key := range []string{"page_kind", "own_address", "step", "agent_kind", "detail.answer", "detail.move"} {
		if _, present := line[key]; !present {
			test.Errorf("the queries name the key %q, which a line does not write", key)
		}
		if len(valuesQueried(quoted, key)) == 0 && !strings.Contains(quoted, key+":*") {
			test.Errorf("no query names the key %q; the list of keys here is stale", key)
		}
	}
}

func TestEveryValueTheQueriesGiveAKeyIsOneTheCodeWrites(test *testing.T) {
	cases := []struct {
		key   string
		known []string
	}{
		{key: "page_kind", known: []string{
			string(document.PageResume), string(document.PageProject), string(document.PageIndex), string(document.PagePost),
			string(document.PageBlog), string(document.PageBlogSeries), string(document.PageContact), string(document.PageCV),
			string(document.PageNotice),
		}},
		{key: "agent_kind", known: agentKinds()},
		{key: "detail.step", known: []string{
			string(events.StepOpened), string(events.StepAsked), string(events.StepSending), string(events.StepClosed),
		}},
		{key: "detail.answer", known: []string{
			string(events.AnswerHead), string(events.AnswerFile), string(events.AnswerMoved), string(events.AnswerMissing),
		}},
	}
	quoted := quotedFiles(test)
	for _, testCase := range cases {
		test.Run(testCase.key, func(test *testing.T) {
			values := valuesQueried(quoted, testCase.key)
			if len(values) == 0 {
				test.Fatalf("no query gives the key %q a value; the list of keys here is stale", testCase.key)
			}
			for _, value := range values {
				if !slices.Contains(testCase.known, value) {
					test.Errorf("a query gives %q the value %q, which the code does not write; it writes %q", testCase.key, value, testCase.known)
				}
			}
		})
	}
}

// agentKinds are the kinds of agent as a line writes them.
func agentKinds() []string {
	var kinds []string
	for _, kind := range events.AgentKinds() {
		kinds = append(kinds, string(kind))
	}
	return kinds
}
