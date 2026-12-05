package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	gossh "golang.org/x/crypto/ssh"

	"github.com/vrppaul/paranin/internal/fixtures"
)

// The name of the file a test keeps a host key in
const testHostKeyName = "ssh_host_ed25519_key"

// A server listening on every address is reached by the loopback; one listening on an address, there.
func TestAHealthCheckReachesTheAddressAServerListensAt(test *testing.T) {
	cases := []struct {
		listening string
		want      string
	}{
		{listening: ":8080", want: "127.0.0.1:8080"},
		{listening: "0.0.0.0:2222", want: "127.0.0.1:2222"},
		{listening: "[::]:2222", want: "127.0.0.1:2222"},
		{listening: "localhost:8080", want: "localhost:8080"},
	}
	for _, testCase := range cases {
		if got, err := loopbackOf(testCase.listening); got != testCase.want || err != nil {
			test.Errorf("loopbackOf(%q) = %q, %v; want %q", testCase.listening, got, err, testCase.want)
		}
	}
}

// The web is well where its root answers 200, and not where it answers anything else or nothing.
func TestTheWebIsWellWhereItsRootAnswers(test *testing.T) {
	cases := []struct {
		name   string
		status int
		isWell bool
	}{
		{name: "200", status: http.StatusOK, isWell: true},
		{name: "503", status: http.StatusServiceUnavailable, isWell: false},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
				writer.WriteHeader(testCase.status)
			}))
			defer server.Close()
			address := server.Listener.Addr().String()
			if err := webHealth(context.Background(), address); (err == nil) != testCase.isWell {
				test.Errorf("webHealth of a web answering %d = %v, want it well: %t", testCase.status, err, testCase.isWell)
			}
		})
	}
	closed := httptest.NewServer(http.NotFoundHandler())
	closed.Close()
	if err := webHealth(context.Background(), closed.Listener.Addr().String()); err == nil {
		test.Errorf("webHealth of a web that is down = nil, want a fault")
	}
}

// hostKeyIn writes a new host key into a file of a folder of the test's own, and returns its path and its signer.
func hostKeyIn(test *testing.T) (string, gossh.Signer) {
	_, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		test.Fatalf("make a host key: %v", err)
	}
	block, err := gossh.MarshalPrivateKey(private, "")
	if err != nil {
		test.Fatalf("write the host key: %v", err)
	}
	path := filepath.Join(test.TempDir(), testHostKeyName)
	if err := os.WriteFile(path, pem.EncodeToMemory(block), 0o600); err != nil {
		test.Fatalf("write %q: %v", path, err)
	}
	signer, err := gossh.NewSignerFromKey(private)
	if err != nil {
		test.Fatalf("sign with the host key: %v", err)
	}
	return path, signer
}

// sshServing serves SSH handshakes with a host key, any client let in, until the test ends, and returns its address.
func sshServing(test *testing.T, hostKey gossh.Signer) string {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		test.Fatalf("listen: %v", err)
	}
	test.Cleanup(func() { _ = listener.Close() })
	config := &gossh.ServerConfig{NoClientAuth: true}
	config.AddHostKey(hostKey)
	go acceptHandshakes(listener, config)
	return listener.Addr().String()
}

// acceptHandshakes makes a handshake with each connection to a listener, until it closes.
func acceptHandshakes(listener net.Listener, config *gossh.ServerConfig) {
	for {
		connection, err := listener.Accept()
		if err != nil {
			return
		}
		if server, _, _, err := gossh.NewServerConn(connection, config); err == nil {
			_ = server.Close()
		}
	}
}

// The SSH server is well where it makes a handshake with the host key the site is configured with, and not where it
// makes one with another, as a reader's client would meet a stranger, or none.
func TestTheSSHServerIsWellWithItsOwnHostKeyAlone(test *testing.T) {
	keyPath, signer := hostKeyIn(test)
	_, another := hostKeyIn(test)
	if err := sshHealth(context.Background(), sshServing(test, signer), keyPath); err != nil {
		test.Errorf("sshHealth of a server with its own key = %v, want nil", err)
	}
	if err := sshHealth(context.Background(), sshServing(test, another), keyPath); err == nil {
		test.Errorf("sshHealth of a server with another key = nil, want a fault")
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		test.Fatalf("listen: %v", err)
	}
	closed := listener.Addr().String()
	_ = listener.Close()
	if err := sshHealth(context.Background(), closed, keyPath); err == nil {
		test.Errorf("sshHealth of a server that is down = nil, want a fault")
	}
}

// The site's health is its web's alone: a site whose web answers is well though its SSH server answers nothing, as a
// flood that fills the SSH server's openings must not take the web out of the proxy's routes; the SSH server's own
// check says it is down.
func TestTheSitesHealthIsItsWebsAlone(test *testing.T) {
	web := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) { writer.WriteHeader(http.StatusOK) }))
	defer web.Close()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		test.Fatalf("listen: %v", err)
	}
	closed := listener.Addr().String()
	_ = listener.Close()
	keyPath, _ := hostKeyIn(test)
	test.Setenv(webAddressVariable, web.Listener.Addr().String())
	test.Setenv(sshAddressVariable, closed)
	test.Setenv(hostKeyVariable, keyPath)
	if err := siteHealth(context.Background()); err != nil {
		test.Errorf("siteHealth with the web answering and SSH down = %v, want nil", err)
	}
	if err := sshServerHealth(context.Background()); err == nil {
		test.Errorf("sshServerHealth with SSH down = nil, want a fault")
	}
}

// The keep is well where it answers on the socket the environment names, and not where none is named or none answers.
func TestTheKeepIsWellWhereTheKeepsSocketAnswers(test *testing.T) {
	test.Setenv(keepSocketVariable, keepServing(test, filepath.Join(test.TempDir(), lettersName)))
	if err := keepHealth(context.Background()); err != nil {
		test.Errorf("keepHealth of a keep that answers = %v, want nil", err)
	}
	test.Setenv(keepSocketVariable, fixtures.SocketIn(test))
	if err := keepHealth(context.Background()); err == nil {
		test.Errorf("keepHealth of a keep that is down = nil, want a fault")
	}
	test.Setenv(keepSocketVariable, "")
	if err := keepHealth(context.Background()); !errors.Is(err, errNoKeepSocket) {
		test.Errorf("keepHealth with no socket named = %v, want %v", err, errNoKeepSocket)
	}
}
