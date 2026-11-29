package indexnow

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"sync"

	"github.com/vrppaul/paranin/internal/outbox"
	"github.com/vrppaul/paranin/internal/outbox/overhttp"
)

// adapterName names the adapter in the outbox's pending lists and in the log.
const adapterName = "indexnow"

// holding keys a kept submission by its id and the adapter that has it to deliver.
type holding struct {
	id      string
	adapter string
}

// submissions holds the submissions still to deliver, in memory. A restart loses them: crawlers find the pages through
// the sitemap anyway, and a start tells IndexNow nothing. Delivered and refused submissions leave.
type submissions struct {
	mutex   sync.Mutex
	counted int
	waiting map[holding]submission
}

func newSubmissions() *submissions {
	return &submissions{mutex: sync.Mutex{}, counted: 0, waiting: map[holding]submission{}}
}

// keep stores a submission for each adapter and returns its id.
func (held *submissions) keep(kept submission, adapters []string) string {
	held.mutex.Lock()
	defer held.mutex.Unlock()
	held.counted++
	id := strconv.Itoa(held.counted)
	for _, adapter := range adapters {
		held.waiting[holding{id: id, adapter: adapter}] = kept
	}
	return id
}

// Pending returns the ids of the submissions the adapter has still to deliver.
func (held *submissions) Pending(adapter string) []string {
	held.mutex.Lock()
	defer held.mutex.Unlock()
	ids := []string{}
	for key := range held.waiting {
		if key.adapter == adapter {
			ids = append(ids, key.id)
		}
	}
	return ids
}

// Find returns the submission, if the adapter has it still to deliver.
func (held *submissions) Find(id, adapter string) (submission, bool) {
	held.mutex.Lock()
	defer held.mutex.Unlock()
	kept, isWaiting := held.waiting[holding{id: id, adapter: adapter}]
	return kept, isWaiting
}

// Delivered forgets a submission the adapter delivered.
func (held *submissions) Delivered(_ context.Context, id, adapter string) error {
	held.forget(id, adapter)
	return nil
}

// Refused forgets a submission the adapter was refused for good.
//
//wrapper:delivery and refusal both end in the one way the store forgets a submission, which Delivered adds an error to
func (held *submissions) Refused(_ context.Context, id, adapter string) {
	held.forget(id, adapter)
}

// forget drops a submission for the adapter.
func (held *submissions) forget(id, adapter string) {
	held.mutex.Lock()
	defer held.mutex.Unlock()
	delete(held.waiting, holding{id: id, adapter: adapter})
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
	// The body holds nothing the notifier acts on, and a failed close loses nothing.
	_ = response.Body.Close()
	return response.StatusCode, nil
}
