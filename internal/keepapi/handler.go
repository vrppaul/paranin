package keepapi

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/vrppaul/paranin/internal/indexnow"
	"github.com/vrppaul/paranin/internal/letter"
)

// errorKey is the key of a fault in the log.
const errorKey = "error"

// handler serves the API's paths from the keep's parts: its inbox, and its IndexNow pinger where it has one.
type handler struct {
	letters LetterTaker
	changes ChangesSubmitter
	logger  *slog.Logger
}

// Handler serves the API to the site: each letter it hands, each set of changed addresses where the keep has a pinger,
// none otherwise, and its health. A body past its bound, or of no form the API takes, is answered 400 and goes no
// further.
func Handler(letters LetterTaker, changes ChangesSubmitter, logger *slog.Logger) *http.ServeMux {
	serving := handler{letters: letters, changes: changes, logger: logger}
	mux := http.NewServeMux()
	mux.HandleFunc(http.MethodPost+" "+LettersPath, serving.takeLetter)
	// the keep is healthy where it answers at all
	mux.HandleFunc(http.MethodGet+" "+HealthPath, func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusNoContent)
	})
	if changes != nil {
		mux.HandleFunc(http.MethodPost+" "+ChangedAddressesPath, serving.takeChanges)
	}
	return mux
}

// takeLetter has the inbox take the letter the site hands and answers what came of it.
func (serving handler) takeLetter(writer http.ResponseWriter, request *http.Request) {
	var asked LetterRequest
	if !decodeBody(writer, request, longestLetterBody, &asked) {
		return
	}
	outcome := serving.letters.Receive(request.Context(), asked.Fields, asked.Offer, asked.Client)
	answer, err := letter.EncodeOutcome(outcome)
	if err != nil {
		serving.logger.ErrorContext(request.Context(), "an outcome was not written for the site", slog.Any(errorKey, err))
		http.Error(writer, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	writer.Header().Set(contentTypeHeader, jsonType)
	// a site gone before the answer reaches it asks again, and the inbox answers a letter sent again as sent
	_, _ = writer.Write(answer)
}

// takeChanges has the pinger tell IndexNow of the changed addresses the site hands: 400 where one is not the site's,
// which no retry mends, and 503 where the pinger holds the most it may until IndexNow takes them.
func (serving handler) takeChanges(writer http.ResponseWriter, request *http.Request) {
	var changed ChangedAddresses
	if !decodeBody(writer, request, longestChangesBody, &changed) {
		return
	}
	err := serving.changes.Submit(request.Context(), changed.Addresses)
	if err == nil {
		writer.WriteHeader(http.StatusNoContent)
		return
	}
	serving.logger.WarnContext(request.Context(), "changed addresses were not taken", slog.Any(errorKey, err))
	status := http.StatusServiceUnavailable
	if errors.Is(err, indexnow.ErrNotOfSite) {
		status = http.StatusBadRequest
	}
	http.Error(writer, http.StatusText(status), status)
}

// decodeBody reads a request's JSON body, one value no longer than a bound and naming no field the API does not take,
// into a value, and reports whether it did; it answers 400 where it did not, more following the value among them.
func decodeBody(writer http.ResponseWriter, request *http.Request, longest int64, into any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(writer, request.Body, longest))
	decoder.DisallowUnknownFields()
	var following json.RawMessage
	if decoder.Decode(into) != nil || !errors.Is(decoder.Decode(&following), io.EOF) {
		http.Error(writer, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return false
	}
	return true
}
