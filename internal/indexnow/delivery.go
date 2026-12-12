package indexnow

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"sync"

	"github.com/vrppaul/paranin/internal/outbox"
	"github.com/vrppaul/paranin/internal/outbox/overhttp"
	"github.com/vrppaul/paranin/internal/routes"
)

// adapterName names the adapter in the outbox's pending lists and in the log.
const adapterName = "indexnow"

// changesID is the one item the outbox sends: the set of addresses the pinger holds, as it is at each attempt.
const changesID = "changes"

// The schemes a site's address is written in
const (
	httpsScheme = "https"
	httpScheme  = "http"
)

// changes holds the addresses still to send, each once, in memory, and those the attempt in hand sent. A restart loses
// them: crawlers find the pages through the sitemap anyway, and a start tells IndexNow nothing. An attempt sends every
// address held; once IndexNow takes or refuses it, those it sent leave, and any handed meanwhile wait for the next.
type changes struct {
	mutex     sync.Mutex
	key       string
	site      func() routes.Site
	waiting   []string
	held      map[string]bool
	attempted []string
}

func newChanges(key string, site func() routes.Site) *changes {
	return &changes{mutex: sync.Mutex{}, key: key, site: site, waiting: nil, held: map[string]bool{}, attempted: nil}
}

// add holds the addresses not held yet, in their order: ErrNotOfSite where one is not on the site's host, or longer
// than an address may be, and ErrFull where they would pass the most held; either way it holds none of them.
func (held *changes) add(addresses []string) error {
	host := held.site().Host()
	for _, address := range addresses {
		if !isOnHost(address, host) || len(address) > longestAddress {
			return fmt.Errorf("%w: %d bytes not on %q", ErrNotOfSite, len(address), host)
		}
	}
	held.mutex.Lock()
	defer held.mutex.Unlock()
	fresh, handed := []string{}, map[string]bool{}
	for _, address := range addresses {
		if !held.held[address] && !handed[address] {
			handed[address] = true
			fresh = append(fresh, address)
		}
	}
	if len(held.waiting)+len(fresh) > mostAddresses {
		return fmt.Errorf("%w: %d held, %d more handed", ErrFull, len(held.waiting), len(fresh))
	}
	for _, address := range fresh {
		held.held[address] = true
	}
	held.waiting = append(held.waiting, fresh...)
	return nil
}

// isOnHost reports whether an address is a web address on the host.
func isOnHost(address, host string) bool {
	parsed, err := url.Parse(address)
	return err == nil && (parsed.Scheme == httpsScheme || parsed.Scheme == httpScheme) && parsed.Host == host
}

// Pending names the set of addresses where it holds any; the outbox reads it at its start, when it holds none.
func (held *changes) Pending(string) []string {
	held.mutex.Lock()
	defer held.mutex.Unlock()
	if len(held.waiting) == 0 {
		return []string{}
	}
	return []string{changesID}
}

// Find is the submission of every address held, on the site as served now, which the attempt in hand sends; none where
// it holds none.
func (held *changes) Find(_ context.Context, id, _ string) (submission, bool) {
	held.mutex.Lock()
	defer held.mutex.Unlock()
	if id != changesID || len(held.waiting) == 0 {
		var none submission
		return none, false
	}
	held.attempted = slices.Clone(held.waiting)
	site := held.site()
	return submission{Host: site.Host(), Key: held.key, KeyLocation: site.KeyAddress(held.key), URLList: held.attempted}, true
}

// Delivered drops the addresses IndexNow took.
func (held *changes) Delivered(context.Context, string, string) error {
	held.dropAttempted()
	return nil
}

// Refused drops the addresses IndexNow refused for good.
//
//wrapper:delivery and refusal both end in the one way the store drops what was sent, which Delivered adds an error to
func (held *changes) Refused(context.Context, string, string) {
	held.dropAttempted()
}

// dropAttempted drops the addresses the attempt in hand sent, keeping those handed since.
func (held *changes) dropAttempted() {
	held.mutex.Lock()
	defer held.mutex.Unlock()
	for _, address := range held.attempted {
		delete(held.held, address)
	}
	held.waiting = slices.DeleteFunc(held.waiting, func(address string) bool { return !held.held[address] })
	held.attempted = nil
}

// sender is the outbox adapter that sends a submission to IndexNow; the outbox retries it.
type sender struct {
	settings Settings
}

func (sender) Name() string {
	return adapterName
}

// Deliver sends a submission and returns nil if IndexNow answers with a 2xx. A client error no retry mends (an unknown
// key, addresses of another host) is a Refusal. A server error, a 429 and a submission not sent or not answered are
// retried.
func (delivery sender) Deliver(ctx context.Context, sent submission) error {
	status, err := delivery.send(ctx, sent)
	switch {
	case err != nil:
		return err
	case status >= http.StatusOK && status < http.StatusMultipleChoices:
		return nil
	}
	refused := fmt.Errorf("IndexNow answered %d to %d addresses", status, len(sent.URLList))
	if overhttp.Refuses(status) {
		return &outbox.Refusal{Err: refused}
	}
	return refused
}

// send posts the submission to the endpoint and returns the status, waiting at most answerTimeout; it returns an
// error if the submission was not sent or not answered.
func (delivery sender) send(ctx context.Context, sent submission) (int, error) {
	body, err := json.Marshal(sent)
	if err != nil {
		return 0, fmt.Errorf("write the submission: %w", err)
	}
	answering, cancel := context.WithTimeout(ctx, answerTimeout)
	defer cancel()
	address := delivery.settings.Endpoint
	request, err := http.NewRequestWithContext(answering, http.MethodPost, address, bytes.NewReader(body))
	if err != nil {
		return 0, fmt.Errorf("make the submission to %q: %w", address, err)
	}
	request.Header.Set(contentTypeHeader, submissionType)
	response, err := delivery.settings.Client.Do(request)
	if err != nil {
		return 0, fmt.Errorf("send the submission to %q: %w", address, err)
	}
	// The body holds nothing the pinger acts on, and a failed close loses nothing.
	_ = response.Body.Close()
	return response.StatusCode, nil
}
