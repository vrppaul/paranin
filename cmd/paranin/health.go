package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"time"

	gossh "golang.org/x/crypto/ssh"

	"github.com/vrppaul/paranin/internal/keepapi"
)

// How the health check is written: its command, then the part it checks, its one word, run where the part runs, with
// the environment the part runs with. The site is its web, which a container's health check asks, as the proxy routes
// the web to a healthy container alone; the SSH server is checked apart, by a monitor, so a flood that fills its
// openings never takes the web out of the proxy's routes; the keep is its socket.
const (
	healthCommand = "health"
	healthWords   = 1
	partPlace     = 0
	sitePart      = "site"
	sshPart       = "ssh"
	keepPart      = "keep"
)

// hostKeyFault is how a fault names the host key the check could not read.
const hostKeyFault = "read the host key: %w"

// healthTimeout is how long a check waits for every answer it asks: a part that takes longer is not well, as a reader
// waiting on it would say.
const healthTimeout = 5 * time.Second

// The address a check reaches a server listening on every address by, and the name its SSH handshake gives, which no
// session ever opens with
const (
	loopbackHost = "127.0.0.1"
	healthUser   = "health"
	webScheme    = "http://"
	rootPath     = "/"
)

// errUnhealthy is the fault of a part that answers, but not as a well part does.
var errUnhealthy = errors.New("the part answers, but not as it should")

// health checks a part where it runs, and is what the program exits with: done where it is well, a failure once the
// fault is printed where it is not, and the usage where no part is named.
func health(part string) int {
	ctx, cancel := context.WithTimeout(context.Background(), healthTimeout)
	defer cancel()
	var err error
	switch part {
	case sitePart:
		err = siteHealth(ctx)
	case sshPart:
		err = sshServerHealth(ctx)
	case keepPart:
		err = keepHealth(ctx)
	default:
		return usageWrong()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return failed
	}
	return succeeded
}

// siteHealth is a fault where the web of the site the environment names answers no page at its root.
func siteHealth(ctx context.Context) error {
	webAddress, err := loopbackOf(fromEnvironment(webAddressVariable, defaultWebAddress))
	if err != nil {
		return err
	}
	return webHealth(ctx, webAddress)
}

// sshServerHealth is a fault where the site's SSH server the environment names makes no handshake with the host key
// the environment names.
func sshServerHealth(ctx context.Context) error {
	sshAddress, err := loopbackOf(fromEnvironment(sshAddressVariable, defaultSSHAddress))
	if err != nil {
		return err
	}
	hostKey, err := hostKeyOf()
	if err != nil {
		return err
	}
	return sshHealth(ctx, sshAddress, hostKey)
}

// loopbackOf is the address a check on the same machine reaches a server listening at an address by: the loopback,
// where it listens on every address.
func loopbackOf(listening string) (string, error) {
	host, port, err := net.SplitHostPort(listening)
	if err != nil {
		return "", fmt.Errorf("read the address %q: %w", listening, err)
	}
	if host == "" || net.ParseIP(host).IsUnspecified() {
		host = loopbackHost
	}
	return net.JoinHostPort(host, port), nil
}

// webHealth is a fault where the web at an address answers its root with anything but 200.
func webHealth(ctx context.Context, address string) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, webScheme+address+rootPath, http.NoBody)
	if err != nil {
		return fmt.Errorf("make a request of the web: %w", err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return fmt.Errorf("reach the web at %s: %w", address, err)
	}
	// the page is read to its end so the connection closes cleanly, and what it says is not the check's
	_, _ = io.Copy(io.Discard, response.Body)
	_ = response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("%w: the web answered %d", errUnhealthy, response.StatusCode)
	}
	return nil
}

// sshHealth is a fault where the SSH server at an address makes no handshake, or makes it with another host key than
// the one at a path: a reader's client would meet a stranger. It opens no session.
func sshHealth(ctx context.Context, address, hostKeyPath string) error {
	held, err := os.ReadFile(hostKeyPath) //nolint:gosec // the host key's path its operator sets, as serve reads it
	if err != nil {
		return fmt.Errorf(hostKeyFault, err)
	}
	signer, err := gossh.ParsePrivateKey(held)
	if err != nil {
		return fmt.Errorf(hostKeyFault, err)
	}
	connection, err := (&net.Dialer{}).DialContext(ctx, network, address)
	if err != nil {
		return fmt.Errorf("reach the SSH server at %s: %w", address, err)
	}
	deadline, _ := ctx.Deadline()
	if err := connection.SetDeadline(deadline); err != nil {
		return errors.Join(fmt.Errorf("bound the handshake's wait: %w", err), connection.Close())
	}
	config := &gossh.ClientConfig{User: healthUser, Auth: nil, HostKeyCallback: gossh.FixedHostKey(signer.PublicKey())}
	client, channels, requests, err := gossh.NewClientConn(connection, address, config)
	if err != nil {
		return errors.Join(fmt.Errorf("make a handshake with the SSH server at %s: %w", address, err), connection.Close())
	}
	// the handshake is the check: a close after it, which fails where the server closed first, says nothing of its health
	_ = gossh.NewClient(client, channels, requests).Close()
	return nil
}

// keepHealth is a fault where the keep does not answer at the socket the environment names.
func keepHealth(ctx context.Context) error {
	socket := os.Getenv(keepSocketVariable)
	if socket == "" {
		return errNoKeepSocket
	}
	client := keepapi.NewClient(keepapi.UnixTransport(socket), keepapi.UnixBase, slog.New(slog.DiscardHandler))
	if err := client.Health(ctx); err != nil {
		return fmt.Errorf("ask the keep's health: %w", err)
	}
	return nil
}
