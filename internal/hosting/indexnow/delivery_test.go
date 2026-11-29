package indexnow

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"
	"testing/synctest"
	"time"

	"github.com/vrppaul/paranin/internal/outbox"
)

// A submission kept for two adapters is forgotten by each as it is delivered or refused, never by the other.
func TestASubmissionIsForgottenByEachAdapterAlone(test *testing.T) {
	held := newSubmissions()
	id := held.keep(submission{Host: fixtureHost, Key: testKey, KeyLocation: testKeyFile, URLList: nil}, []string{"first", "second"})
	if err := held.Delivered(context.Background(), id, "first"); err != nil {
		test.Fatalf("Delivered = %v, want nil", err)
	}
	held.Refused(context.Background(), id, "second")
	_, firstHolds := held.Find(id, "first")
	_, secondHolds := held.Find(id, "second")
	if firstHolds || secondHolds || len(held.Pending("first")) != 0 || len(held.Pending("second")) != 0 {
		test.Errorf("after both ended, first holds it: %t, second: %t; want neither", firstHolds, secondHolds)
	}
	again := held.keep(submission{Host: fixtureHost, Key: testKey, KeyLocation: testKeyFile, URLList: nil}, []string{"first", "second"})
	held.Refused(context.Background(), again, "first")
	_, firstHoldsAgain := held.Find(again, "first")
	_, secondHoldsAgain := held.Find(again, "second")
	if firstHoldsAgain || !secondHoldsAgain {
		test.Errorf("after the first adapter was refused it holds the submission: %t, the second: %t; want no, yes", firstHoldsAgain, secondHoldsAgain)
	}
}

// silence is a client's transport that never answers: it holds the request until its context ends.
type silence struct{}

// RoundTrip waits for the request's context to end and fails with its fault.
func (silence) RoundTrip(request *http.Request) (*http.Response, error) {
	<-request.Context().Done()
	return nil, fmt.Errorf("no answer: %w", request.Context().Err())
}

// Any 2xx answer of IndexNow takes a submission, a client error refuses it for good and a server error asks for a
// retry; where each status falls is overhttp's table.
func TestAnAnswerOfIndexNowDecidesWhetherASubmissionIsSentAgain(test *testing.T) {
	cases := []struct {
		name    string
		status  int
		refused bool
		failed  bool
	}{
		{name: "200", status: http.StatusOK, refused: false, failed: false},
		{name: "202 taken, its key still to check", status: http.StatusAccepted, refused: false, failed: false},
		{name: "403 an unknown key", status: http.StatusForbidden, refused: true, failed: true},
		{name: "503 a server fault", status: http.StatusServiceUnavailable, refused: false, failed: true},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			answering := endpointOf()
			answering.status.Store(int64(testCase.status))
			delivery := sender{settings: Settings{Endpoint: "https://indexnow.test/", Client: &http.Client{Transport: answering}}}
			err := delivery.Deliver(context.Background(), submissionOf())
			var refusal *outbox.Refusal
			if (err != nil) != testCase.failed || errors.As(err, &refusal) != testCase.refused {
				test.Errorf("Deliver after the answer %d = %v, want a fault %t, refused for good %t", testCase.status, err, testCase.failed, testCase.refused)
			}
		})
	}
}

// A submission IndexNow does not answer within the time allowed fails, and is no refusal: the outbox sends it again.
func TestASubmissionIndexNowNeverAnswersIsSentAgain(test *testing.T) {
	synctest.Test(test, func(test *testing.T) {
		delivery := sender{settings: Settings{Endpoint: "https://indexnow.test/", Client: &http.Client{Transport: silence{}}}}
		started := time.Now()
		err := delivery.Deliver(context.Background(), submissionOf())
		var refusal *outbox.Refusal
		if err == nil || errors.As(err, &refusal) || time.Since(started) != answerTimeout {
			test.Errorf("Deliver to a silent endpoint = %v after %s, want a fault, no refusal, after %s", err, time.Since(started), answerTimeout)
		}
	})
}
