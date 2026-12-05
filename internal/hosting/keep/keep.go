// Package keep hosts the keep's private API (internal/keepapi) on a unix socket only the keep's user and the site's
// group reach: it makes the socket with that mode and the group configured, refuses to start where it cannot, and
// serves the API with the time of each request, the length of its body and the connections at once bounded.
package keep

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"time"

	"golang.org/x/net/netutil"

	"github.com/vrppaul/paranin/internal/keepapi"
)

// socketMode lets the keep's user and its socket's group read and write the socket, and no one else: connecting to a
// unix socket takes writing to it, so the site's user connects through the group and any other user cannot.
const socketMode fs.FileMode = 0o660

// NoGroup is a socket's group left as the keep's own, as os.Chown reads -1.
const NoGroup = -1

// unixNetwork is the network a unix socket listens and is dialled on.
const unixNetwork = "unix"

// How long the keep waits on the site: for a request's head, its whole body and its answer, and for its next request
// on a connection kept open. A letter is kept and synced, and a full journal compacted first, in a second or two.
const (
	readHeaderTimeout = 5 * time.Second
	readTimeout       = 10 * time.Second
	writeTimeout      = 30 * time.Second
	idleTimeout       = time.Minute
)

// faultAtPathFormat is how a fault names the path it met: the fault, then the path, quoted.
const faultAtPathFormat = "%w: %q"

// errServed is the fault of a socket another keep answers on.
var errServed = errors.New("another keep answers on the socket")

// errNoSocket is the fault of a path that holds something other than a socket.
var errNoSocket = errors.New("something other than a socket stands at the path")

// Settings configure where the keep listens: the path of its socket, and the group the socket belongs to, by its
// number, the site's, or NoGroup.
type Settings struct {
	SocketPath string
	GroupID    int
}

// Server serves the keep's API on its socket.
type Server struct {
	http *http.Server
}

// Listen makes the keep's socket at its path, of the socket's mode and the group configured, and listens on it with
// the connections at once bounded. A socket a keep that stopped left there is replaced; a fault where another keep
// answers there, something else stands there, or the socket cannot be made as configured.
func Listen(settings Settings) (net.Listener, error) {
	path := settings.SocketPath
	if err := clearStaleSocket(path); err != nil {
		return nil, err
	}
	listener, err := net.Listen(unixNetwork, path)
	if err != nil {
		return nil, fmt.Errorf("make the keep's socket at %q: %w", path, err)
	}
	// A umask of 022 or tighter leaves no one but the keep's user able to write the socket before this widens it.
	if err := errors.Join(os.Chmod(path, socketMode), os.Chown(path, NoGroup, settings.GroupID)); err != nil {
		return nil, errors.Join(fmt.Errorf("set the mode and group of the keep's socket at %q: %w", path, err), listener.Close())
	}
	return netutil.LimitListener(listener, keepapi.ConnectionsAtOnce), nil
}

// clearStaleSocket removes a socket a keep that stopped left at a path; a fault where another keep answers there, or
// something other than a socket stands there.
func clearStaleSocket(path string) error {
	status, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("look at the keep's socket at %q: %w", path, err)
	}
	if status.Mode().Type() != fs.ModeSocket {
		return fmt.Errorf(faultAtPathFormat, errNoSocket, path)
	}
	if connection, err := net.Dial(unixNetwork, path); err == nil {
		return errors.Join(fmt.Errorf(faultAtPathFormat, errServed, path), connection.Close())
	}
	if err := os.Remove(path); err != nil {
		return fmt.Errorf("remove the socket a stopped keep left at %q: %w", path, err)
	}
	return nil
}

// New returns a server of the keep's API, which logs its own faults through the logger.
func New(handler http.Handler, logger *slog.Logger) *Server {
	return &Server{http: &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelError),
	}}
}

// Serve serves the API on the listener until the server shuts down.
func (server *Server) Serve(listener net.Listener) error {
	if err := server.http.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve the keep's API: %w", err)
	}
	return nil
}

// Shutdown stops taking requests and waits for those in hand, or for the context to end.
func (server *Server) Shutdown(ctx context.Context) error {
	if err := server.http.Shutdown(ctx); err != nil {
		return fmt.Errorf("shut the keep's API down: %w", err)
	}
	return nil
}
