package indexnow

import (
	"context"
	"testing"
)

// A submission kept for two adapters is forgotten by each as it is delivered or refused, never by the other: one
// adapter's end does not drop what the other has still to deliver.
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
