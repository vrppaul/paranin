// Command paranin is the composition root of the site: it reads a command, builds every part and hands each what it
// needs, answers the signals, prints, and exits with a code, 0 for done, 1 for faults or a failure, 2 for a command
// written wrong. Its usage string lists the commands; the environment variables it reads are named below.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/vrppaul/paranin/internal/alert"
	"github.com/vrppaul/paranin/internal/compose"
	"github.com/vrppaul/paranin/internal/content"
	"github.com/vrppaul/paranin/internal/document"
	"github.com/vrppaul/paranin/internal/events"
	"github.com/vrppaul/paranin/internal/hosting/reindex"
	"github.com/vrppaul/paranin/internal/hosting/ssh"
	"github.com/vrppaul/paranin/internal/hosting/web"
	"github.com/vrppaul/paranin/internal/inbox"
	"github.com/vrppaul/paranin/internal/indexnow"
	"github.com/vrppaul/paranin/internal/keepapi"
	"github.com/vrppaul/paranin/internal/release"
	"github.com/vrppaul/paranin/internal/routes"
	"github.com/vrppaul/paranin/internal/visitors"
)

// What the program exits with
const (
	succeeded     = 0
	failed        = 1
	usageMistaken = 2
)

// How the command is written: the program, the command, then the words the command reads, by their places among the
// arguments; and how check is written after it, the content folder, and the build folder and the drawn folder a site
// is served with, by the count of its words
const (
	checkCommand  = "check"
	serveCommand  = "serve"
	drawCommand   = "draw"
	reviseCommand = "revise"
	usage         = "usage: paranin check <content folder> [<build folder> <drawn folder>] | " +
		"paranin serve [--drafts] [--watch] <content folder> <build folder> <drawn folder> | paranin draw [--watch] <content folder> <drawn folder> | " +
		"paranin revise [--language ru] <content folder> <slug> | paranin keep | paranin health site|ssh|keep | " +
		"paranin publish <content folder> <published folder>"
	commandArgument   = 1
	wordsStart        = 2
	checkContentWords = 1
	checkReleaseWords = 3
)

// How revise names a post's translation, by the flag of its language; the original, in English, where none is asked
const (
	languageFlag  = "language"
	languageUsage = "the language of the post's translation, by its tag, as ru; none for the original"
	// how a fault names a translation: its slug, then its language
	translationName = "%q in %q"
)

// How revise is written after its command: the content folder and the post's slug, by their places among the words
// past the flags
const (
	slugPlace     = 1
	postArguments = 2
)

// The flag serve and draw share to follow a change in their folders, until stopped; each command words its own usage
const watchFlag = "watch"

// How serve is written after its command: the flag that serves the drafts too, then the content folder, the build
// folder and the drawn folder, by their places among the words past the flags
const (
	draftsFlag       = "drafts"
	draftsUsage      = "serve the drafts too, marked as drafts, for their author to read"
	serveWatchUsage  = "load the release again each time a folder changes, as in development; SIGHUP reloads it always"
	contentPlace     = 0
	buildPlace       = 1
	servedDrawnPlace = 2
	servedArguments  = 3
)

// Where the site is served, and the SSH server's host key, unless the environment says otherwise; and over what.
// The default host key's file has sshd's name for one, in a folder only this program uses: wherever the server starts,
// no personal key is found there, and no folder of anyone else's is closed to 0700 when the key is made.
const (
	webAddressVariable = "PARANIN_HTTP_ADDR"
	defaultWebAddress  = "localhost:8080"
	sshAddressVariable = "PARANIN_SSH_ADDR"
	defaultSSHAddress  = "localhost:23234"
	hostKeyVariable    = "PARANIN_SSH_HOST_KEY"
	defaultHostKey     = ".paranin/ssh_host_ed25519_key"
	network            = "tcp"
)

// Where the letters written to the owner are kept, unless the environment says otherwise; the file that holds the
// bot's token and the chat Telegram delivers them by, both or neither, the token in a file so no listing of the
// environment shows it (systemd's LoadCredential, a container's secret); and whether the web trusts a proxy in front
// of it to name each client, as the one word that says so
const (
	messagesPathVariable      = "PARANIN_MESSAGES_PATH"
	defaultMessagesPath       = "data/messages.jsonl"
	telegramTokenFileVariable = "PARANIN_TELEGRAM_TOKEN_FILE"
	telegramChatVariable      = "PARANIN_TELEGRAM_CHAT"
	trustProxyVariable        = "PARANIN_TRUST_PROXY"
	proxyTrusted              = "1"
	// how the refusal names the one of Telegram's two variables set without the other
	halfSetFormat = "%s is set without %s"
	// how a refusal names the variable whose value it refuses, then why
	variableFaultFormat = "%s: %w"
	// how Telegram writes a bot's token: the bot's number, a colon, and its secret of letters, digits, _ and -
	tokenForm = `^[0-9]+:[A-Za-z0-9_-]+$` //nolint:gosec // a pattern a token is held to, no token
)

// The folder of the IP data the record of readers names a visitor's place, network and agent by, DB-IP's databases and
// the crawlers' published addresses, which the host fetches; a file missing leaves what it tells unsaid
const (
	ipDataVariable = "PARANIN_IP_DATA"
	defaultIPData  = ".paranin/ipdata"
)

// The folder of the host's memory the day's salt of the record of readers is kept in, so a restart keeps a reader's
// name for the day; unset, the salt lives in the process's memory alone
const saltFolderVariable = "PARANIN_SALT_DIR"

// The file of the host's memory the SSH face writes each probe's address to, for the host's blocker; unset, none is
// written
const probesPathVariable = "PARANIN_PROBES_PATH"

// The IndexNow key the site is known by, none where the environment sets none, and where IndexNow is told what
// changed: the endpoint every search engine that reads it shares (indexnow.org)
const (
	indexNowKeyVariable = "PARANIN_INDEXNOW_KEY"
	indexNowEndpoint    = "https://api.indexnow.org/indexnow"
)

// How faults are printed: the folder, or the folders of a release, each quoted, then each fault on a line of its own;
// and how warnings are, after the content folder, quoted
const (
	faultsFormat    = "%s:\n%v\n"
	warningsFormat  = "%s warns, refusing nothing:\n%v\n"
	folderSeparator = " and "
)

// The keys of what the log says
const (
	webKey      = "http"
	sshKey      = "ssh"
	contentKey  = "content"
	buildKey    = "build"
	drawnKey    = "drawn"
	draftsKey   = "drafts"
	errorKey    = "error"
	faultsKey   = "faults"
	warningsKey = "warnings"
	// whether IndexNow is told what changed, and what delivers the letters
	indexNowToldKey = "indexnow"
	adaptersKey     = "adapters"
)

// What the log says of a part the site and the keep both make from the environment and cannot
const (
	inboxUnmade        = "the inbox cannot be made"
	indexNowKeyRefused = "the IndexNow key is refused"
)

// How long the server waits on a slow reader, and on the requests in hand when it stops
const (
	readHeaderTimeout = 5 * time.Second
	readTimeout       = 15 * time.Second
	writeTimeout      = 30 * time.Second
	idleTimeout       = 2 * time.Minute
	shutdownTimeout   = 30 * time.Second
)

// How much of a request's head, its line and headers, the server reads; net/http answers 431 past it and its own
// 4 KB of slack. The bound is twice nginx's 8 KB for one header line, where Go's 1 MB lets one Accept cost about
// 100 ms to rank.
const maxHeaderBytes = 16 << 10

// How long an SSH connection may take to start its session from when it connects, and a session may stay idle and
// stay open (SEC-5): the one bound covers the handshake, about three and a half round trips, and starting the
// session, about one and a half more, so twenty-five seconds give up on a link whose round trip passes about five,
// and are all a connection that sends nothing, or starts nothing, holds a file for; a reader who is only reading
// sends nothing, so the wait for a key is long
const (
	openingTimeout     = 25 * time.Second
	sessionIdleTimeout = 15 * time.Minute
	sessionMaxTimeout  = time.Hour
)

// The most SSH sessions open at once, all clients together (SEC-6). A session costs the process about 21 MB at the
// largest terminal the server draws and about 5 MB at 80 by 24; a small host leaves about 1 GB to sessions, so 48 fit
// even at the largest, and no flood of sessions takes the memory the web runs in.
const sessionCap = 48

// How often the watch looks at the release's folders: it takes a change once the change has held still for a look,
// so a page rebuilt reaches the browser at most a second after the build's last write
const lookInterval = 500 * time.Millisecond

func main() {
	os.Exit(run(os.Args))
}

// run runs the command the arguments name with the words written after it, and is what the program exits with.
func run(arguments []string) int {
	runCommand, isCommand := commands()[commandOf(arguments)]
	if !isCommand {
		return usageWrong()
	}
	return runCommand(arguments[wordsStart:])
}

// commands are the program's commands by their names, each run with the words written after its name.
func commands() map[string]func(words []string) int {
	return map[string]func(words []string) int{
		checkCommand: checkWritten, serveCommand: serveWritten, drawCommand: drawWritten, reviseCommand: reviseWritten,
		keepCommand: keepWritten, healthCommand: healthWritten, publishCommand: publishWritten,
	}
}

// checkWritten checks the content folder, or the release's folders, its words name.
func checkWritten(words []string) int {
	switch len(words) {
	case checkContentWords:
		return check(words[contentPlace], os.Stderr)
	case checkReleaseWords:
		return checkRelease(release.Folders{Content: words[contentPlace], Build: words[buildPlace], Drawn: words[servedDrawnPlace]}, os.Stderr)
	default:
		return usageWrong()
	}
}

// serveWritten serves what its words ask.
func serveWritten(words []string) int {
	asked, isWritten := servingOf(words)
	if !isWritten {
		return usageWrong()
	}
	return serve(asked)
}

// drawWritten draws what its words ask.
func drawWritten(words []string) int {
	asked, isWritten := drawingAskedOf(words)
	if !isWritten {
		return usageWrong()
	}
	return draw(asked)
}

// reviseWritten takes a revision of the post its words name.
func reviseWritten(words []string) int {
	asked, isWritten := postAskedOf(words)
	if !isWritten {
		return usageWrong()
	}
	return revise(asked)
}

// keepWritten runs the keep, which takes no words.
func keepWritten(words []string) int {
	if len(words) != keepWords {
		return usageWrong()
	}
	return keep()
}

// healthWritten checks the part its word names.
func healthWritten(words []string) int {
	if len(words) != healthWords {
		return usageWrong()
	}
	return health(words[partPlace])
}

// publishWritten publishes the content folder its words name into the folder they name.
func publishWritten(words []string) int {
	if len(words) != publishWords {
		return usageWrong()
	}
	return publish(words[contentPlace], words[publishedPlace])
}

// usageWrong prints how the command is written, and is what the program exits with when it is written wrong.
func usageWrong() int {
	fmt.Fprintln(os.Stderr, usage)
	return usageMistaken
}

// servingAsked is what serve is asked to serve: the release's folders, whether the drafts too, and whether to load the
// release again as its folders change.
type servingAsked struct {
	folders release.Folders
	drafts  bool
	watch   bool
}

// servingOf reads what serve is asked from the words after its command, and whether they are written right.
func servingOf(words []string) (servingAsked, bool) {
	flags := flag.NewFlagSet(serveCommand, flag.ContinueOnError)
	// a mistake is told by the usage alone, as for any other command
	flags.SetOutput(io.Discard)
	drafts := flags.Bool(draftsFlag, false, draftsUsage)
	watch := flags.Bool(watchFlag, false, serveWatchUsage)
	if err := flags.Parse(words); err != nil || flags.NArg() != servedArguments {
		return servingAsked{folders: release.Folders{Content: "", Build: "", Drawn: ""}, drafts: false, watch: false}, false
	}
	folders := release.Folders{Content: flags.Arg(contentPlace), Build: flags.Arg(buildPlace), Drawn: flags.Arg(servedDrawnPlace)}
	return servingAsked{folders: folders, drafts: *drafts, watch: *watch}, true
}

// commandOf is the command the arguments name, or nothing where they name none.
func commandOf(arguments []string) string {
	if len(arguments) <= commandArgument {
		return ""
	}
	return arguments[commandArgument]
}

// check loads a content folder as the site would, and holds what it loads to the site's own check, as a release's
// load does, printing to warned what it warns of where it loads.
func check(contentFolder string, warned io.Writer) int {
	loaded, err := release.LoadContent(contentFolder, time.Now())
	if err == nil {
		warn(warned, loaded.Content.Warnings, contentFolder)
	}
	return checked(err, contentFolder)
}

// checkRelease loads a release's folders as the site would, printing to warned what its content warns of where it
// loads.
func checkRelease(folders release.Folders, warned io.Writer) int {
	loaded, _, err := release.Load(folders, time.Now())
	if err == nil {
		warn(warned, loaded.Content.Warnings, folders.Content)
	}
	return checked(err, folders.Paths()...)
}

// warn prints what a content folder holds wrong that refuses nothing, after the folder, quoted, one a line; nothing
// where it holds none. The check succeeds all the same, so a commit and CI pass, and print it.
func warn(warned io.Writer, warnings content.Faults, contentFolder string) {
	if len(warnings) > 0 {
		// a warning that cannot be printed changes nothing the check decides
		_, _ = fmt.Fprintf(warned, warningsFormat, strconv.Quote(contentFolder), warnings)
	}
}

// postAsked is the post revise is asked of: the content folder, and the post's page, in the language asked.
type postAsked struct {
	folder string
	page   document.Page
}

// postAskedOf reads the post revise is asked of from the words after its command, and whether they are written right:
// the flag of its language, where one is asked, then the content folder and the post's slug. A mistake is told of by
// the usage alone, as for any other command.
func postAskedOf(words []string) (postAsked, bool) {
	flags := flag.NewFlagSet(reviseCommand, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	language := flags.String(languageFlag, "", languageUsage)
	if err := flags.Parse(words); err != nil || flags.NArg() != postArguments {
		return postAsked{folder: "", page: document.PageOf(document.PageNone)}, false
	}
	return postAsked{folder: flags.Arg(contentPlace), page: document.PostPage(flags.Arg(slugPlace)).InLanguage(*language)}, true
}

// postName is how a fault names a post: its slug, quoted, and the language of a translation after it.
func postName(post document.Page) string {
	if post.Translation == "" {
		return strconv.Quote(post.Slug)
	}
	return fmt.Sprintf(translationName, post.Slug, post.Translation)
}

// revise takes a revision of a post of a content folder out now, and prints the path it wrote it at.
func revise(asked postAsked) int {
	written, err := reviseAt(asked.folder, asked.page, time.Now())
	if err != nil {
		return refused(err, asked.folder)
	}
	fmt.Println(written)
	return succeeded
}

// reviseAt takes a revision of the current version of a post of a content folder out at a moment, beside the post,
// and dates the post as updated on the moment's day (docs/FOUNDATION.md §5.4, Revisions): the path it wrote, in the
// folder; a fault where the folder does not load, where the post is then no post out, a draft, one dated later or none
// at all, whose version no reader read, its version came out that day or later, a revision taken that day among them,
// or its text is its newest revision's already.
func reviseAt(contentFolder string, page document.Page, moment time.Time) (string, error) {
	loaded, err := release.ReadFolder(contentFolder, content.Load)
	if err != nil {
		return "", err //nolint:wrapcheck // the content's faults, printed one a line as they come
	}
	post, found := loaded.Post(page.Translation, page.Slug)
	if !found || !(compose.Audience{At: moment, Drafts: false}).ReadsVersions(post) {
		return "", fmt.Errorf("%s is no post out now of the folder %q: a revision is taken of a version a reader read", postName(page), contentFolder)
	}
	written, err := content.TakeRevision(contentFolder, post, moment)
	if err != nil {
		return "", fmt.Errorf("revise %s: %w", postName(page), err)
	}
	return written, nil
}

// checked is what a check of folders exits with: success, or a failure once their faults are printed.
func checked(err error, folders ...string) int {
	if err != nil {
		return refused(err, folders...)
	}
	return succeeded
}

// refused prints the faults of folders that did not load, after the folders, quoted, and is what the program then
// exits with.
func refused(err error, folders ...string) int {
	quoted := make([]string, 0, len(folders))
	for _, folder := range folders {
		quoted = append(quoted, strconv.Quote(folder))
	}
	fmt.Fprintf(os.Stderr, faultsFormat, strings.Join(quoted, folderSeparator), err)
	return failed
}

func serve(asked servingAsked) int {
	stopping, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	folders := asked.folders
	// a nil channel never fires in a select, so a site that is not watched reloads on SIGHUP alone
	var changes <-chan struct{}
	if asked.watch {
		// The watch looks before the first load, so a change made while the site starts is a change it sees
		changes = release.Watch(stopping, folders.Paths(), lookInterval)
	}
	logger := loggerOn(os.Stderr)
	indexNowKey, err := indexNowKeyOf(asked.drafts)
	if err != nil {
		logger.Error(indexNowKeyRefused, errorKey, err)
		return failed
	}
	// every host registers its drawing before the store opens, so each release is composed once and drawn whole
	store := release.NewStore(folders, asked.drafts)
	teller := alert.NewLines(logger)
	keep, err := keepingOf(logger, teller, indexNowKey, store)
	if err != nil {
		logger.Error("where the letters go is refused", errorKey, err)
		return failed
	}
	trustsProxy, err := proxyTrustedOf()
	if err != nil {
		logger.Error("the proxy's trust is refused", errorKey, err)
		return failed
	}
	readers, err := visitors.New(visitors.Folders{IPData: fromEnvironment(ipDataVariable, defaultIPData), Salt: os.Getenv(saltFolderVariable)}, logger)
	if err != nil {
		logger.Error("the visitors cannot be made", errorKey, err)
		return failed
	}
	recorder := events.NewRecorder(events.NewLines(os.Stdout), logger, routes.CrawlerPath(routes.CrawlerRules))
	record := readersRecord{recorder: recorder, visitors: readers}
	probes := ssh.NewProbes(os.Getenv(probesPathVariable), readers, logger)
	sshServer, err := sshServerOf(store, logger, keep.letters, record, probes)
	if err != nil {
		logger.Error("the SSH server cannot be made", errorKey, err)
		return failed
	}
	webSettings := web.Settings{
		IndexNowKey: indexNowKey, Letters: keep.letters, TrustProxy: trustsProxy, Logger: logger, Recorder: record.recorder,
		Visitors: record.visitors,
	}
	webServer := newServer(web.New(store, webSettings), logger)
	var notifier *reindex.Notifier
	if indexNowKey != "" {
		notifier = reindex.New(store, logger, keep.changes)
	}
	if err := store.Open(); err != nil {
		return refused(err, folders.Paths()...)
	}
	webAddress, sshAddress := fromEnvironment(webAddressVariable, defaultWebAddress), fromEnvironment(sshAddressVariable, defaultSSHAddress)
	webListener, sshListener, err := listenAt(webAddress, sshAddress)
	if err != nil {
		logger.Error("the addresses cannot be listened at", errorKey, err)
		return failed
	}
	servers := []server{webServer, sshServer}
	running := serving{
		logger:      logger,
		teller:      teller,
		store:       store,
		servers:     servers,
		reloads:     make(chan os.Signal, 1),
		changes:     changes,
		failures:    make(chan error, len(servers)),
		stopSignals: stop,
	}
	signal.Notify(running.reloads, syscall.SIGHUP)
	go teller.Run(stopping)
	go store.Run(stopping, logger, teller)
	go readers.Run(stopping)
	// the record and the probes stop after the servers, so what a session, a request or a probe did as they stop is
	// written too
	recording, stopRecording := context.WithCancel(context.WithoutCancel(stopping))
	recorded := make(chan struct{})
	go runUntilStopped(recording, record.recorder, recorded)
	probed := make(chan struct{})
	go runUntilStopped(recording, probes, probed)
	keep.start(stopping)
	go func() { running.failures <- webServer.Serve(webListener) }()
	go func() { running.failures <- sshServer.Serve(sshListener) }()
	if notifier != nil {
		go notifier.Run(stopping)
	}
	logger.Info("serving", webKey, webAddress, sshKey, sshAddress, contentKey, folders.Content, buildKey, folders.Build, drawnKey, folders.Drawn,
		draftsKey, asked.drafts, indexNowToldKey, indexNowKey != "", keep.logged)
	code := running.answer(stopping)
	stopRecording()
	<-recorded
	<-probed
	return code
}

// readersRecord is the record of what readers do, which both servers write to: the recorder, and who each reader is.
type readersRecord struct {
	recorder *events.Recorder
	visitors *visitors.Visitors
}

// sshServerOf is the SSH server of the site a store serves, by the host key the environment names, its sessions'
// letters handed to the keep, what their readers do to the record and its probes' addresses to a file for the host's
// blocker.
func sshServerOf(
	store *release.Store, logger *slog.Logger, letters keepapi.LetterTaker, record readersRecord, probes *ssh.Probes,
) (*ssh.Server, error) {
	hostKey, err := hostKeyOf()
	if err != nil {
		return nil, fmt.Errorf("the host key is refused: %w", err)
	}
	settings := ssh.Settings{
		HostKeyPath: hostKey, OpeningTimeout: openingTimeout, IdleTimeout: sessionIdleTimeout, MaxTimeout: sessionMaxTimeout,
		SessionCap: sessionCap, Letters: letters, Recorder: record.recorder, Visitors: record.visitors, Probes: probes,
	}
	server, err := ssh.New(store, logger, settings)
	if err != nil {
		return nil, fmt.Errorf("serve SSH from the environment's settings: %w", err)
	}
	return server, nil
}

// runner runs until its context ends and it has handed on what waits: the record of readers, for events.StopGrace at
// most whatever its sink does, and the SSH face's probes.
type runner interface {
	Run(ctx context.Context)
}

// runUntilStopped runs a runner until its context ends and it returns, then says so.
func runUntilStopped(ctx context.Context, running runner, returned chan<- struct{}) {
	defer close(returned)
	running.Run(ctx)
}

// inboxOf is the inbox the environment names: the file it keeps the letters in, and Telegram, which delivers them,
// where the environment names both a file of a bot's token and a chat; a fault where it names one alone, or a file
// that holds no token. A letter is kept all the same where it names neither, and the log warns that nothing delivers
// it. It tells the owner through the teller of a letter lost or late.
func inboxOf(logger *slog.Logger, teller alert.Teller) (*inbox.Inbox, error) {
	tokenFile, chat := os.Getenv(telegramTokenFileVariable), os.Getenv(telegramChatVariable)
	path := fromEnvironment(messagesPathVariable, defaultMessagesPath)
	switch {
	case tokenFile == "" && chat == "":
		logger.Warn("no Telegram is set: the letters are kept and delivered nowhere")
		return inbox.New(path, logger, teller), nil
	case tokenFile == "":
		return nil, fmt.Errorf(halfSetFormat, telegramChatVariable, telegramTokenFileVariable)
	case chat == "":
		return nil, fmt.Errorf(halfSetFormat, telegramTokenFileVariable, telegramChatVariable)
	}
	token, err := tokenFrom(tokenFile)
	if err != nil {
		return nil, err
	}
	telegram := inbox.Telegram{Client: &http.Client{}, Address: inbox.BotAPI, Token: token, Chat: chat}
	return inbox.New(path, logger, teller, telegram), nil
}

// tokenFrom is the bot's token a file holds, read once at the start, the spaces and line ends round it cut; a fault
// where the file cannot be read or holds no token of Telegram's form, which would fail every delivery. A fault names
// the file and never what it holds.
func tokenFrom(path string) (inbox.Token, error) {
	held, err := os.ReadFile(path) //nolint:gosec // the token's file its operator names, read once at the start
	if err != nil {
		return "", fmt.Errorf("read the bot's token from the file %s names: %w", telegramTokenFileVariable, err)
	}
	token := strings.TrimSpace(string(held))
	if !regexp.MustCompile(tokenForm).MatchString(token) {
		return "", fmt.Errorf("the file %q that %s names holds no token of Telegram's form", path, telegramTokenFileVariable)
	}
	return inbox.Token(token), nil
}

// proxyTrustedOf is whether the web trusts the proxy in front of it to name each client: where the environment says so
// by its one word, not where it says nothing, and a fault where it says anything else.
func proxyTrustedOf() (bool, error) {
	switch value := os.Getenv(trustProxyVariable); value {
	case "":
		return false, nil
	case proxyTrusted:
		return true, nil
	default:
		return false, fmt.Errorf("%s is %q: set it to %q to trust the proxy, or leave it unset", trustProxyVariable, value, proxyTrusted)
	}
}

// hostKeyOf is the path of the SSH server's host key: the one the environment names, which must be there, since a key
// made in its place would meet every reader's client as a stranger's (SEC-10); else the default, made where missing, as
// in development.
func hostKeyOf() (string, error) {
	path := os.Getenv(hostKeyVariable)
	if path == "" {
		return defaultHostKey, nil
	}
	if _, err := os.Stat(path); err != nil { //nolint:gosec // the host key's path its operator sets, as wish reads it next
		return "", fmt.Errorf("%s names a host key that must be there: %w", hostKeyVariable, err)
	}
	return path, nil
}

// deliverLetters has an inbox deliver its letters until the context ends, logging a file it cannot read.
func deliverLetters(ctx context.Context, letters *inbox.Inbox, logger *slog.Logger) {
	if err := letters.Run(ctx); err != nil {
		logger.Error("the letters are not delivered", errorKey, err)
	}
}

// indexNowKeyOf is the IndexNow key the site is known by: the environment's, held to IndexNow's form; none where it
// sets none, or where the site serves its drafts to their author, which no search engine is told of.
func indexNowKeyOf(drafts bool) (string, error) {
	key := os.Getenv(indexNowKeyVariable)
	if drafts || key == "" {
		return "", nil
	}
	if err := indexnow.CheckKey(key); err != nil {
		return "", fmt.Errorf(variableFaultFormat, indexNowKeyVariable, err)
	}
	return key, nil
}

// logWarnings logs what the content served holds wrong that refuses nothing, where it holds any.
func (running serving) logWarnings() {
	if warnings := running.store.Current().Snapshot.Content.Warnings; len(warnings) > 0 {
		running.logger.Warn("the content warns, refusing nothing", warningsKey, warnings.Error())
	}
}

// loggerOn is the program's log, written to a file: as text where the file is a terminal, which a person reads in
// development, and as JSON lines anywhere else, which a collector reads by their keys (ADR-0001). Either handler
// quotes a client's text, so none of it forges a line (SEC-15).
func loggerOn(file *os.File) *slog.Logger {
	if isTerminal(file) {
		return slog.New(slog.NewTextHandler(file, nil))
	}
	return slog.New(slog.NewJSONHandler(file, nil))
}

// isTerminal is whether a file is a terminal, a device of characters, as a pipe, a file or the journal is not.
func isTerminal(file *os.File) bool {
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

// fromEnvironment is the value of an environment variable, or a fallback where it is unset or empty.
func fromEnvironment(variable, fallback string) string {
	if value := os.Getenv(variable); value != "" {
		return value
	}
	return fallback
}

// listenAt listens at the web's address and the SSH server's, both or neither, before either server says it is
// serving.
func listenAt(webAddress, sshAddress string) (webListener, sshListener net.Listener, err error) {
	webListener, err = net.Listen(network, webAddress)
	if err != nil {
		return nil, nil, fmt.Errorf("listen for HTTP at %q: %w", webAddress, err)
	}
	sshListener, err = net.Listen(network, sshAddress)
	if err != nil {
		// The first listener is given up with the second; its close can fail only on a socket already gone
		_ = webListener.Close()
		return nil, nil, fmt.Errorf("listen for SSH at %q: %w", sshAddress, err)
	}
	return webListener, sshListener, nil
}

// newServer is a server of the handler that waits on no slow reader for long, reads no head past its bound, and
// logs its own errors too.
func newServer(handler http.Handler, logger *slog.Logger) *http.Server {
	return &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
		MaxHeaderBytes:    maxHeaderBytes,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelError),
	}
}

// server is one way the site is served, which stops once what it has in hand is done or the wait runs out.
type server interface {
	Shutdown(ctx context.Context) error
}

// serving is the site while it is served: the store it reads, its servers, the signals it answers, and the teller it
// tells the owner of a release refused by.
type serving struct {
	logger  *slog.Logger
	teller  alert.Teller
	store   *release.Store
	servers []server
	reloads chan os.Signal
	// changes says the folders changed and held still, as the release's watch saw them
	changes  <-chan struct{}
	failures chan error
	// stopSignals gives SIGINT and SIGTERM back, so a second one ends the program while the first one waits
	stopSignals context.CancelFunc
}

// answer answers each signal until the site stops: a reload, a change in the folders, a stop, or the server failing;
// first it logs what the release it starts with warns of.
func (running serving) answer(stopping context.Context) int {
	running.logWarnings()
	for {
		select {
		case <-stopping.Done():
			running.stopSignals()
			return shutDown(stopping, running.logger, running.servers)
		case <-running.reloads:
			running.reload(stopping)
		case <-running.changes:
			running.reload(stopping)
		case err := <-running.failures:
			running.logger.Error("a server stopped", errorKey, err)
			return failed
		}
	}
}

// reload loads the release again; a release with faults in either folder is refused, told the owner, and the site
// serves what it served.
func (running serving) reload(ctx context.Context) {
	if err := running.store.Reload(); err != nil {
		running.logger.ErrorContext(ctx, "the new release is refused", faultsKey, err.Error())
		running.teller.Once(ctx, release.RefusedAlert())
		return
	}
	running.logger.Info("the release is loaded again")
	running.logWarnings()
}

// shutDown stops every server at once, so none takes new work while another finishes its own, and waits for
// each to finish what it has in hand, or for the one wait for them all to run out: the site's or the keep's. The stop
// has ended the context it came from, so the wait keeps that context's values alone.
func shutDown(stopping context.Context, logger *slog.Logger, servers []server) int {
	logger.Info("stopping")
	waiting, cancel := context.WithTimeout(context.WithoutCancel(stopping), shutdownTimeout)
	defer cancel()
	faults := make(chan error, len(servers))
	for _, stopped := range servers {
		go func() { faults <- stopped.Shutdown(waiting) }()
	}
	code := succeeded
	for range servers {
		if err := <-faults; err != nil {
			logger.Error("a server did not stop cleanly", errorKey, err)
			code = failed
		}
	}
	return code
}
