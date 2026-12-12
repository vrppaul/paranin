package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"os/user"
	"strconv"
	"syscall"

	"github.com/vrppaul/paranin/internal/alert"
	keephost "github.com/vrppaul/paranin/internal/hosting/keep"
	"github.com/vrppaul/paranin/internal/hosting/reindex"
	"github.com/vrppaul/paranin/internal/indexnow"
	"github.com/vrppaul/paranin/internal/keepapi"
	"github.com/vrppaul/paranin/internal/outbox"
	"github.com/vrppaul/paranin/internal/release"
	"github.com/vrppaul/paranin/internal/routes"
)

// How the keep is written: its command alone, no word after it, as everything it is handed comes from the environment
const (
	keepCommand = "keep"
	keepWords   = 0
)

// The socket the keep serves the site at, which the site reaches it by where set and keeps its letters in process
// where not, as in development; and the group the keep gives the socket to, the site's user's, by its name or number as
// chown takes it, the keep's own where unset (docs/ARCHITECTURE.md, ADR-0006)
const (
	keepSocketVariable      = "PARANIN_KEEP_SOCKET"
	keepSocketGroupVariable = "PARANIN_KEEP_SOCKET_GROUP"
)

// The address the site is served at, as its profile's base_url writes it, which the keep tells IndexNow the site's host
// and key file by, as the site names neither to it (ADR-0006)
const siteAddressVariable = "PARANIN_SITE_ADDRESS"

// The keys of what the log says of the keep: the socket it serves at, or the site reaches it at, and its group
const (
	keepSocketKey = "keep"
	groupKey      = "group"
)

// errNoKeepSocket is the fault of a keep started with no socket named.
var errNoKeepSocket = errors.New(keepSocketVariable + " names no socket for the keep to serve the site at")

// errKeepsOwn is the fault of a site that names the keep's socket and a variable of the keep's own as well: a deploy
// that would leave the bot's token or the letters' file where the site reads them.
var errKeepsOwn = errors.New("the site reaches the keep at its socket, and is handed what is the keep's alone")

// errNoSiteAddress is the fault of a keep with an IndexNow key and no site address, or one of no form a site is served
// at: an origin of http or https, with no path.
var errNoSiteAddress = errors.New(siteAddressVariable + " names no address a site is served at")

// The schemes a site is served in
const (
	httpsScheme = "https"
	httpScheme  = "http"
)

// keepsOwnVariables are what the keep alone reads, which a site that reaches it at its socket refuses to be handed.
func keepsOwnVariables() []string {
	return []string{messagesPathVariable, telegramTokenFileVariable, telegramChatVariable}
}

// siteAddress is the address a site is served at as the keep's environment names it: as written, and its host.
type siteAddress struct {
	written string
	host    string
}

// Written is the address as written, with no slash at its end.
func (address siteAddress) Written() string {
	return address.written
}

// Host is the address's host.
func (address siteAddress) Host() string {
	return address.host
}

// keeping is where the site hands its readers' letters and the addresses a search engine should read again, the work
// that runs beside the site to do it, and what the log says of it: a keep in process, or the keep at its socket, and
// another kind, as a keep on another server, is one more constructor.
type keeping struct {
	letters keepapi.LetterTaker
	changes reindex.Submitter
	workers []func(ctx context.Context)
	logged  slog.Attr
}

// start runs each of the keeping's workers beside the site until the context ends.
func (keep keeping) start(ctx context.Context) {
	for _, work := range keep.workers {
		go work(ctx)
	}
}

// keepingOf is where the site the store serves hands its letters and changed addresses: the keep at the socket the
// environment names, or a keep in process where it names none, which tells the owner through the teller; a fault where
// it names the socket and a variable of the keep's own, or where the keep in process cannot be made.
func keepingOf(logger *slog.Logger, teller outbox.Teller, indexNowKey string, store *release.Store) (keeping, error) {
	socket := os.Getenv(keepSocketVariable)
	if socket == "" {
		return keepingInProcess(logger, teller, indexNowKey, store)
	}
	for _, variable := range keepsOwnVariables() {
		if os.Getenv(variable) != "" {
			// a site refused does not start, so it never reads this one
			var none keeping
			return none, fmt.Errorf("%w: %s is set; unset it where the site runs", errKeepsOwn, variable)
		}
	}
	return keepingAt(socket, logger), nil
}

// keepingAt hands the letters and changed addresses to the keep at a socket, reading no token and keeping no letter
// itself; beside the site it asks once whether the keep answers, and logs it, as the site serves whether it does.
func keepingAt(socket string, logger *slog.Logger) keeping {
	client := keepapi.NewClient(keepapi.UnixTransport(socket), keepapi.UnixBase, logger)
	return keeping{
		letters: client,
		changes: client,
		workers: []func(ctx context.Context){func(ctx context.Context) { logKeepHealth(ctx, client, logger) }},
		logged:  slog.String(keepSocketKey, socket),
	}
}

// keepingInProcess keeps the letters and tells IndexNow in the site's own process: the inbox the environment names and
// an IndexNow pinger of the key for the site as the store serves it now, each run beside the site.
func keepingInProcess(logger *slog.Logger, teller outbox.Teller, indexNowKey string, store *release.Store) (keeping, error) {
	letters, err := inboxOf(logger, teller)
	if err != nil {
		// a site with no keep does not start, so it never reads this one
		var none keeping
		return none, err
	}
	pinger := pingerOf(logger, teller, indexNowKey, func() routes.Site { return store.Current().Site.Addresses })
	return keeping{
		letters: letters,
		changes: pinger,
		workers: []func(ctx context.Context){func(ctx context.Context) { deliverLetters(ctx, letters, logger) }, pinger.Run},
		logged:  slog.Any(adaptersKey, letters.Adapters()),
	}, nil
}

// pingerOf is an IndexNow pinger of a key for a site, which sends to the endpoint every search engine that reads
// IndexNow shares.
func pingerOf(logger *slog.Logger, teller outbox.Teller, indexNowKey string, site func() routes.Site) *indexnow.Pinger {
	return indexnow.NewPinger(logger, teller, indexnow.Settings{Key: indexNowKey, Site: site, Endpoint: indexNowEndpoint, Client: &http.Client{}})
}

// keepPingerOf is the keep's IndexNow pinger, of the key and for the site at the address the environment names; none
// where it names no key, and a fault where it names a key and no address a site is served at.
func keepPingerOf(logger *slog.Logger, teller outbox.Teller) (*indexnow.Pinger, error) {
	indexNowKey, err := indexNowKeyOf(false)
	if err != nil || indexNowKey == "" {
		return nil, err
	}
	address, err := siteAddressOf(os.Getenv(siteAddressVariable))
	if err != nil {
		return nil, err
	}
	// the keep names no feed and serves no translation, so the site's tag authority and languages are none of its
	site := routes.New(address, "", nil)
	return pingerOf(logger, teller, indexNowKey, func() routes.Site { return site }), nil
}

// siteAddressOf is the address a site is served at as written: an origin of http or https, with no path but a slash;
// a fault where it is none.
func siteAddressOf(written string) (siteAddress, error) {
	parsed, err := url.Parse(written)
	isOrigin := err == nil && (parsed.Scheme == httpsScheme || parsed.Scheme == httpScheme) && parsed.Host != "" &&
		parsed.User == nil && (parsed.Path == "" || parsed.Path == "/") && parsed.RawQuery == "" && parsed.Fragment == ""
	if !isOrigin {
		return siteAddress{written: "", host: ""}, fmt.Errorf("%w: %q", errNoSiteAddress, written)
	}
	return siteAddress{written: parsed.Scheme + "://" + parsed.Host, host: parsed.Host}, nil
}

// logKeepHealth logs whether the keep answers the site, which then serves either way, answering a letter as not kept
// while the keep does not.
func logKeepHealth(ctx context.Context, client *keepapi.Client, logger *slog.Logger) {
	if err := client.Health(ctx); err != nil {
		logger.WarnContext(ctx, "the keep does not answer: a letter is answered as not kept until it does", errorKey, err)
		return
	}
	logger.InfoContext(ctx, "the keep answers")
}

// keep runs the keep: the inbox the environment names, which keeps and delivers the letters, telling the owner of one
// lost or late, and an IndexNow pinger where it names a key, both served to the site on the socket it names, until a
// stop; a fault where the socket is not named or cannot be made, or a part cannot be.
func keep() int {
	stopping, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	logger := loggerOn(os.Stderr)
	settings, err := keepSettingsOf()
	if err != nil {
		logger.Error("the keep's socket is refused", errorKey, err)
		return failed
	}
	teller := alert.NewLines(logger)
	letters, err := inboxOf(logger, teller)
	if err != nil {
		logger.Error(inboxUnmade, errorKey, err)
		return failed
	}
	pinger, err := keepPingerOf(logger, teller)
	if err != nil {
		logger.Error("IndexNow's pinger cannot be made", errorKey, err)
		return failed
	}
	// a keep with no key takes no changed addresses, and the site logs each set it hands
	var changes keepapi.ChangesSubmitter
	if pinger != nil {
		changes = pinger
		go pinger.Run(stopping)
	}
	listener, err := keephost.Listen(settings)
	if err != nil {
		logger.Error("the keep's socket cannot be made", errorKey, err)
		return failed
	}
	keepServer := keephost.New(keepapi.Handler(letters, changes, logger), logger)
	failures := make(chan error, 1)
	go teller.Run(stopping)
	go deliverLetters(stopping, letters, logger)
	go func() { failures <- keepServer.Serve(listener) }()
	logger.Info("keeping", keepSocketKey, settings.SocketPath, groupKey, settings.GroupID, adaptersKey, letters.Adapters(),
		indexNowToldKey, pinger != nil)
	select {
	case <-stopping.Done():
		stop()
		return shutDown(stopping, logger, []server{keepServer})
	case err := <-failures:
		logger.Error("the keep stopped serving", errorKey, err)
		return failed
	}
}

// keepSettingsOf is where the environment has the keep serve the site: the socket's path, and its group, the keep's own
// where it names none; a fault where it names no socket, or a group there is none of.
func keepSettingsOf() (keephost.Settings, error) {
	socket := os.Getenv(keepSocketVariable)
	if socket == "" {
		return keephost.Settings{SocketPath: "", GroupID: keephost.NoGroup}, errNoKeepSocket
	}
	group, err := groupOf(os.Getenv(keepSocketGroupVariable))
	if err != nil {
		return keephost.Settings{SocketPath: "", GroupID: keephost.NoGroup}, err
	}
	return keephost.Settings{SocketPath: socket, GroupID: group}, nil
}

// groupOf is the number of a group named by its number or its name, as chown takes it; none where it is named by
// neither, and a fault where no group has the name.
func groupOf(named string) (int, error) {
	if named == "" {
		return keephost.NoGroup, nil
	}
	if number, err := strconv.Atoi(named); err == nil {
		return number, nil
	}
	group, err := user.LookupGroup(named)
	if err != nil {
		return keephost.NoGroup, fmt.Errorf(variableFaultFormat, keepSocketGroupVariable, err)
	}
	number, err := strconv.Atoi(group.Gid)
	if err != nil {
		return keephost.NoGroup, fmt.Errorf("%s: the group %q has no number of a unix group: %w", keepSocketGroupVariable, named, err)
	}
	return number, nil
}
