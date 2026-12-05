package keepapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"time"

	"github.com/vrppaul/paranin/internal/letter"
)

// UnixBase is the address the site names the keep by over its unix socket, which reaches the socket whatever it names.
const UnixBase = "http://keep"

// unixNetwork is the network a unix socket is dialled on.
const unixNetwork = "unix"

// requestTimeout is how long the site waits for the keep's answer: a letter kept is synced to the disk, and a full
// journal compacted first, which takes a second or two, so fifteen are a keep that does not answer, and the reader is
// told the letter was not kept well within the web's own wait.
const requestTimeout = 15 * time.Second

// errAnswered is the fault of an answer of the keep that says it did not do what it was asked.
var errAnswered = errors.New("the keep answered that it did not do it")

// Client is the site's client of the keep: it hands the keep each letter a reader writes and each set of changed
// addresses, as the faces' LetterTaker and the IndexNow notifier's submitter. Any transport reaches it: a unix
// socket's, or another server's over the network.
type Client struct {
	http   *http.Client
	base   string
	logger *slog.Logger
}

// NewClient returns a client of the keep a transport reaches at a base address, which logs through the logger each
// call the keep did not answer.
func NewClient(transport http.RoundTripper, base string, logger *slog.Logger) *Client {
	return &Client{http: &http.Client{Transport: transport, Timeout: requestTimeout}, base: base, logger: logger}
}

// UnixTransport is a transport that reaches the keep over the unix socket at a path, whatever address a request names,
// on no more connections than the keep serves at once.
func UnixTransport(socketPath string) *http.Transport {
	return &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, unixNetwork, socketPath)
		},
		MaxConnsPerHost: ConnectionsAtOnce,
	}
}

// Receive hands the keep a letter a reader wrote, with the offer and the client it came from, and answers what came of
// it; a letter the keep did not answer for is told as not kept, and the reader may send it again, which the keep
// answers as sent where it had kept it.
func (client *Client) Receive(ctx context.Context, fields letter.Fields, offer letter.Offer, from netip.Addr) letter.Outcome {
	outcome, err := client.takeLetter(ctx, LetterRequest{Fields: fields, Offer: offer, Client: from})
	if err != nil {
		client.logger.WarnContext(ctx, "the keep took no letter", slog.Any(errorKey, err))
		return letter.NotSent{Reason: letter.NotKept}
	}
	return outcome
}

// takeLetter hands the keep a letter and reads what came of it.
func (client *Client) takeLetter(ctx context.Context, asked LetterRequest) (letter.Outcome, error) {
	answer, err := client.post(ctx, LettersPath, asked, http.StatusOK)
	if err != nil {
		return nil, err
	}
	outcome, err := letter.DecodeOutcome(answer)
	if err != nil {
		return nil, fmt.Errorf("read the keep's answer: %w", err)
	}
	return outcome, nil
}

// Submit hands the keep the addresses a search engine should read again, which its pinger tells IndexNow of; a fault
// where the keep did not take them.
func (client *Client) Submit(ctx context.Context, addresses []string) error {
	_, err := client.post(ctx, ChangedAddressesPath, ChangedAddresses{Addresses: addresses}, http.StatusNoContent)
	return err
}

// Health is a fault where the keep does not answer that it serves.
func (client *Client) Health(ctx context.Context) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, client.base+HealthPath, http.NoBody)
	if err != nil {
		return fmt.Errorf("make a request of the keep's health: %w", err)
	}
	_, err = client.answerOf(request, http.StatusNoContent)
	return err
}

// post sends a value as JSON to a path of the keep and gives back its answer's body, a fault where it does not answer
// with the status asked.
func (client *Client) post(ctx context.Context, path string, sent any, wanted int) ([]byte, error) {
	body, err := json.Marshal(sent)
	if err != nil {
		return nil, fmt.Errorf("write a request for %s: %w", path, err)
	}
	//nolint:gosec // the keep's address its operator configures and a path of the API's own; no reader names either
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, client.base+path, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("make a request for %s: %w", path, err)
	}
	request.Header.Set(contentTypeHeader, jsonType)
	return client.answerOf(request, wanted)
}

// answerOf sends a request to the keep and gives back its answer's body, no longer than the longest the API writes; a
// fault where the keep does not answer, or answers with another status than the one wanted.
func (client *Client) answerOf(request *http.Request, wanted int) ([]byte, error) {
	response, err := client.http.Do(request) //nolint:gosec // a request of the keep's address, which its operator configures
	if err != nil {
		return nil, fmt.Errorf("reach the keep for %s: %w", request.URL.Path, err)
	}
	answer, readErr := io.ReadAll(io.LimitReader(response.Body, longestLetterBody))
	// an answer read to its end, or cut short, says no more by a close
	_ = response.Body.Close()
	if response.StatusCode != wanted {
		return nil, fmt.Errorf("%w: %s answered %d", errAnswered, request.URL.Path, response.StatusCode)
	}
	if readErr != nil {
		return nil, fmt.Errorf("read the keep's answer to %s: %w", request.URL.Path, readErr)
	}
	return answer, nil
}
