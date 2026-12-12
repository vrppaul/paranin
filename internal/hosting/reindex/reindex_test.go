package reindex

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"path"
	"reflect"
	"slices"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/fixtures"
	"github.com/vrppaul/paranin/internal/fixturesite"
	"github.com/vrppaul/paranin/internal/release"
)

// The addresses of the fixture site's blog's lists by year and by series
const (
	yearListAddress   = "https://example.test/blog"
	seriesListAddress = "https://example.test/blog/series"
)

// The addresses of the fixture site's résumé and its tabs, whose first screen and ends show the newest posts
const (
	resumeAddress     = "https://example.test/"
	experienceAddress = "https://example.test/experience"
	projectsAddress   = "https://example.test/projects"
)

// postsTouched returns, sorted, the addresses whose text a post coming out, going or unlisted changes: the posts', the
// lists', which name them, and the résumé's and its tabs', which show the newest posts.
func postsTouched(posts ...string) []string {
	touched := []string{resumeAddress, yearListAddress, seriesListAddress, experienceAddress, projectsAddress}
	return slices.Sorted(slices.Values(append(touched, posts...)))
}

// The fixture's profile file, which holds the address the site is served at.
const profileFile = "profile.yaml"

// The profile line of the fixture's address and of the host the site moves to.
const (
	fixtureBaseAddress = "base_url: https://example.test"
	movedBaseAddress   = "base_url: https://moved.test"
)

// The profile line of the title of the role going on, as written and as changed.
const (
	currentRoleTitle = "title: Senior Engineer"
	retitledRole     = "title: Staff Engineer"
)

// The status line of the added post as written and as changed to unlist it.
const (
	publishedStatus = "status: published"
	unlistedStatus  = "status: unlisted"
)

// Posts a test adds to the fixture content, each a file and its text: two out when the bubble's clock starts, at
// midnight on 1 January 2000, and one dated an hour later.
const (
	addedPostFile    = "posts/added/post.en.md"
	addedPostText    = "---\nid: 3\ntitle: Added\ndescription: About what was added.\nstatus: published\npublished: 2000-01-01T00:00+00:00\n---\nIts text.\n"
	addedPostAddress = "https://example.test/blog/added"
	otherPostFile    = "posts/other/post.en.md"
	otherPostText    = "---\nid: 4\ntitle: Other\ndescription: About another thing.\nstatus: published\npublished: 2000-01-01T00:00+00:00\n---\nIts text.\n"
	otherPostAddress = "https://example.test/blog/other"
	comingPostFile   = "posts/coming/post.en.md"
	comingPostText   = "---\nid: 3\ntitle: Coming\ndescription: About what comes.\nstatus: published\npublished: 2000-01-01T01:00+00:00\n---\nIts text.\n"
	comingAddress    = "https://example.test/blog/coming"
	comingIn         = time.Hour
)

// addedPostPaths returns the paths the added posts are served at; a release holds each to its card.
func addedPostPaths() []string {
	return []string{"/blog/added", "/blog/other", "/blog/coming"}
}

// keptPerTest is how many sets of addresses a test keeps, more than any test hands.
const keptPerTest = 16

// errNotTaken is the fault of a submitter that takes nothing.
var errNotTaken = errors.New("the submitter takes nothing")

// recorder stands for the submitter: it hands the test each set of addresses it is handed, and takes them or not as
// the test says.
type recorder struct {
	handed  chan []string
	refuses *atomic.Bool
}

// recorderOf returns a recorder that takes what it is handed until the test says otherwise.
func recorderOf() recorder {
	return recorder{handed: make(chan []string, keptPerTest), refuses: &atomic.Bool{}}
}

func (taking recorder) Submit(_ context.Context, addresses []string) error {
	taking.handed <- addresses
	if taking.refuses.Load() {
		return errNotTaken
	}
	return nil
}

// handedSets returns the sets of addresses handed and not yet handed to the test, in order.
func (taking recorder) handedSets() [][]string {
	var sets [][]string
	for range len(taking.handed) {
		sets = append(sets, <-taking.handed)
	}
	return sets
}

// notifiedSite is a site under test: its content folder and its store.
type notifiedSite struct {
	folder string
	store  *release.Store
}

// addPost writes a post into the content and reloads.
func (site notifiedSite) addPost(test *testing.T, file, text string) {
	fixtures.WriteIn(test, site.folder, file, text)
	site.reload(test)
}

// reload loads the content again.
func (site notifiedSite) reload(test *testing.T) {
	if err := site.store.Reload(context.Background()); err != nil {
		test.Fatalf("Reload = %v, want no error", err)
	}
}

// notify runs a notifier over the fixture content, which start changes first, handing what changed to the recorder;
// the store swaps a later-dated post in at its moment. Both run until the test ends, then it waits for them to stop.
func notify(test *testing.T, handedTo recorder, start func(test *testing.T, folder string)) notifiedSite {
	folder := fixtures.Copy(test, fixtures.ContentFolder(test))
	start(test, folder)
	folders := release.Folders{Content: folder, Build: fixtures.BuildFolder(test), Drawn: fixtures.DrawnWith(test, addedPostPaths()...)}
	store := release.NewStore(folders, false, fixtures.NewRecordedTeller())
	notifier := New(store, slog.New(slog.DiscardHandler), handedTo)
	site := notifiedSite{folder: folder, store: store}
	if err := store.Open(); err != nil {
		test.Fatalf("Open(fixtures) = %v, want no error", err)
	}
	running, stop := context.WithCancel(context.Background())
	stopped := make(chan struct{})
	go store.Run(running, slog.New(slog.DiscardHandler))
	go runNotifier(running, notifier, stopped)
	test.Cleanup(func() { stopNotifier(stop, stopped) })
	return site
}

// runNotifier runs the notifier until its context ends, then closes stopped.
func runNotifier(ctx context.Context, notifier *Notifier, stopped chan<- struct{}) {
	notifier.Run(ctx)
	close(stopped)
}

// lexersClockLasts is how long the clock goroutine of chroma's regexps (regexp2's fastclock), which a snapshot prepared
// in the bubble starts, runs past the last match: the match timeout of 250 ms, the clock period of 100 ms and a
// second of slop. A bubble ends only once every goroutine in it has.
const lexersClockLasts = 2 * time.Second

// stopNotifier ends the run, waits for it to return, and waits out the lexers' clock.
func stopNotifier(stop context.CancelFunc, stopped <-chan struct{}) {
	stop()
	<-stopped
	time.Sleep(lexersClockLasts)
}

// writeTheComingPost writes the later-dated post into the content folder.
//
//wrapper:a case of the table names the post it starts with
func writeTheComingPost(test *testing.T, folder string) {
	fixtures.WriteIn(test, folder, comingPostFile, comingPostText)
}

// The notifier hands the submitter each address a crawler should read again, in one set, as the site changes: a post
// out by a reload, a post dated later at its moment, or a page whose text changed though no day dates it, as the
// résumé's, with no request to the site; never at a start, nor when a reload changed nothing.
func TestTheNotifierHandsOnWhatChanged(test *testing.T) {
	cases := []struct {
		name   string
		start  func(test *testing.T, folder string)
		change func(site notifiedSite, test *testing.T)
		want   [][]string
	}{
		{name: "as it starts", start: fixtures.KeepFolder, change: keepSite, want: nil},
		{name: "a reload that changed nothing", start: fixtures.KeepFolder, change: notifiedSite.reload, want: nil},
		{name: "a reload adding a post", start: fixtures.KeepFolder, change: addThePost, want: [][]string{postsTouched(addedPostAddress)}},
		{
			name: "a reload changing a role", start: fixtures.KeepFolder, change: retitleTheRole,
			want: [][]string{{resumeAddress, experienceAddress}},
		},
		{name: "a post dated later at its moment", start: writeTheComingPost, change: waitForThePost, want: [][]string{postsTouched(comingAddress)}},
		{name: "a reload removing a post", start: writeTheAddedPost, change: removeThePost, want: [][]string{postsTouched(addedPostAddress)}},
		{name: "a reload unlisting a post", start: writeTheAddedPost, change: unlistThePost, want: [][]string{postsTouched(addedPostAddress)}},
		// The addresses on the host the site left are not its to report, and IndexNow would refuse them all.
		{
			name: "a reload moving the site to another host", start: fixtures.KeepFolder, change: moveTheSite,
			want: [][]string{{
				"https://moved.test/", "https://moved.test/blog", "https://moved.test/blog/series", "https://moved.test/contact",
				"https://moved.test/experience",
				"https://moved.test/projects", "https://moved.test/projects/tidy-tool", "https://moved.test/ru/blog",
				"https://moved.test/ru/blog/series",
			}},
		},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			handedTo := recorderOf()
			synctest.Test(test, func(test *testing.T) {
				site := notify(test, handedTo, testCase.start)
				synctest.Wait()
				testCase.change(site, test)
				synctest.Wait()
				if got := handedTo.handedSets(); !reflect.DeepEqual(got, testCase.want) {
					test.Errorf("the submitter was handed %q, want %q", got, testCase.want)
				}
			})
		})
	}
}

// keepSite leaves the site as it is.
func keepSite(notifiedSite, *testing.T) {}

// addThePost adds a post that is out at once.
//
//wrapper:a case of the table names the post it adds
func addThePost(site notifiedSite, test *testing.T) {
	site.addPost(test, addedPostFile, addedPostText)
}

// writeTheAddedPost writes the post that is out at once into the content folder.
//
//wrapper:a case of the table names the post it starts with
func writeTheAddedPost(test *testing.T, folder string) {
	fixtures.WriteIn(test, folder, addedPostFile, addedPostText)
}

// removeThePost removes the added post and its folder.
func removeThePost(site notifiedSite, test *testing.T) {
	fixtures.RemoveIn(test, site.folder, addedPostFile)
	fixtures.RemoveIn(test, site.folder, path.Dir(addedPostFile))
	site.reload(test)
}

// unlistThePost unlists the added post.
func unlistThePost(site notifiedSite, test *testing.T) {
	fixtures.ReplaceIn(test, site.folder, addedPostFile, publishedStatus, unlistedStatus)
	site.reload(test)
}

// retitleTheRole gives the role going on another title, which no day of the content dates.
func retitleTheRole(site notifiedSite, test *testing.T) {
	fixtures.ReplaceIn(test, site.folder, profileFile, currentRoleTitle, retitledRole)
	site.reload(test)
}

// moveTheSite moves the site to another host.
func moveTheSite(site notifiedSite, test *testing.T) {
	fixtures.ReplaceIn(test, site.folder, profileFile, fixtureBaseAddress, movedBaseAddress)
	site.reload(test)
}

// waitForThePost waits for the later-dated post to come out.
//
//wrapper:a case of the table names the moment it waits for
func waitForThePost(notifiedSite, *testing.T) {
	time.Sleep(comingIn)
}

// Every document the site serves, in every language, JSON writes, as a fingerprint takes it, and writes alike from two
// compositions of one content, so a page reads as changed only where its text did.
func TestEveryDocumentServedIsWritten(test *testing.T) {
	audience := compose.Audience{At: fixturesite.Day(), Drafts: true}
	first := compose.SiteOf(compose.Prepare(fixtures.LoadedContent(test)), audience).Served()
	second := compose.SiteOf(compose.Prepare(fixtures.LoadedContent(test)), audience).Served()
	for index, served := range first {
		written, err := json.Marshal(served)
		if err != nil {
			test.Fatalf("json.Marshal(the document of %+v) = %v, want no error", served.Head.Page, err)
		}
		if again, _ := json.Marshal(second[index]); string(again) != string(written) {
			test.Errorf("the document of %+v is written otherwise from a second composition", served.Head.Page)
		}
	}
}

// A change the submitter does not take is left, and the next change is handed on its own: the other post, with the
// pages whose text names it, the post before it among them.
func TestAChangeNotTakenIsLeftAndTheNextHanded(test *testing.T) {
	handedTo := recorderOf()
	synctest.Test(test, func(test *testing.T) {
		site := notify(test, handedTo, fixtures.KeepFolder)
		handedTo.refuses.Store(true)
		site.addPost(test, addedPostFile, addedPostText)
		synctest.Wait()
		handedTo.refuses.Store(false)
		site.addPost(test, otherPostFile, otherPostText)
		synctest.Wait()
		// the projects' tab shows fewer of the newest posts, which the other post does not reach
		named := []string{resumeAddress, yearListAddress, addedPostAddress, otherPostAddress, seriesListAddress, experienceAddress}
		want := [][]string{postsTouched(addedPostAddress), named}
		if got := handedTo.handedSets(); !reflect.DeepEqual(got, want) {
			test.Errorf("the submitter was handed %q, want %q", got, want)
		}
	})
}
