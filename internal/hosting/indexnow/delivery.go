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

// adapterName is what the outbox calls the adapter that tells IndexNow, in what is pending and in the log.
const adapterName = "indexnow"

// holding is a submission kept for an adapter, by the submission's id and the adapter's name.
type holding struct {
	id      string
	adapter string
}

// submissions are the submissions still to deliver, held in memory and lost on a restart: a crawler finds the pages
// a lost submission named through the sitemap all the same, and a start tells nothing, since what is indexed as it
// starts is known already. A submission an adapter delivers or is refused for good leaves them, so nothing waits on it.
type submissions struct {
	mutex   sync.Mutex
	counted int
	waiting map[holding]submission
}

func newSubmissions() *submissions {
	return &submissions{mutex: sync.Mutex{}, counted: 0, waiting: map[holding]submission{}}
}

// keep keeps a submission for each of the adapters and is the id it is delivered by.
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

// Pending are the ids of the submissions an adapter has still to deliver.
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

// Find is the submission of an id, where an adapter has it still to deliver.
func (held *submissions) Find(id, adapter string) (submission, bool) {
	held.mutex.Lock()
	defer held.mutex.Unlock()
	kept, isWaiting := held.waiting[holding{id: id, adapter: adapter}]
	return kept, isWaiting
}

// Delivered forgets a submission an adapter delivered.
func (held *submissions) Delivered(_ context.Context, id, adapter string) error {
	held.forget(id, adapter)
	return nil
}

// Refused forgets a submission an adapter was refused for good.
//
//wrapper:delivery and refusal both end in the one way the store forgets a submission, which Delivered adds an error to
func (held *submissions) Refused(_ context.Context, id, adapter string) {
	held.forget(id, adapter)
}

// forget drops a submission an adapter had to deliver.
func (held *submissions) forget(id, adapter string) {
	held.mutex.Lock()
	defer held.mutex.Unlock()
	delete(held.waiting, holding{id: id, adapter: adapter})
}

// sender is the adapter that sends a submission to IndexNow: one attempt, which the outbox retries.
type sender struct {
	settings Settings
}

func (sender) Name() string {
	return adapterName
}

// Deliver sends a submission and is nil where IndexNow answered with a status of success. An answer of any other
// client error, a key it does not know or addresses of another host, no retry mends: it is a refusal. A server's
// error, a status that asks for a wait and a submission that was not sent or not answered are tried again.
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

// send sends a submission to the endpoint and is the status it is answered with, waiting for no longer than an answer
// takes; an error where it was not sent or not answered.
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
	// the answer's body says nothing a notifier acts on, and a close that fails loses nothing it reads
	_ = response.Body.Close()
	return response.StatusCode, nil
}
