package letter

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
)

// The kinds of outcome as their JSON names them
const (
	sentKind    = "sent"
	refusedKind = "refused"
	notSentKind = "not-sent"
)

// errUnknownOutcome is the fault of JSON that names no outcome a letter has, or one without what its kind holds.
var errUnknownOutcome = errors.New("the JSON holds no outcome of a letter")

// outcomeJSON is an outcome as its JSON holds it, a stable form a part that keeps letters answers a host by: its kind,
// and the letter of one sent, the problems of one refused by name, the first first, or the reason of one not sent.
type outcomeJSON struct {
	Kind     string   `json:"kind"`
	Letter   *Letter  `json:"letter,omitempty"`
	Problems []string `json:"problems,omitempty"`
	Reason   string   `json:"reason,omitempty"`
}

// EncodeOutcome is an outcome as JSON.
func EncodeOutcome(outcome Outcome) ([]byte, error) {
	var encoded outcomeJSON
	switch kind := outcome.(type) {
	case Sent:
		encoded = outcomeJSON{Kind: sentKind, Letter: &kind.Letter, Problems: nil, Reason: ""}
	case Refused:
		names := []string{}
		for _, problem := range kind.Problems() {
			names = append(names, problem.Name())
		}
		encoded = outcomeJSON{Kind: refusedKind, Letter: nil, Problems: names, Reason: ""}
	case NotSent:
		encoded = outcomeJSON{Kind: notSentKind, Letter: nil, Problems: nil, Reason: kind.Reason.Name()}
	}
	written, err := json.Marshal(encoded)
	if err != nil {
		return nil, fmt.Errorf("write an outcome as JSON: %w", err)
	}
	return written, nil
}

// DecodeOutcome is the outcome its JSON holds; a fault where it holds none, or one whose kind lacks what it holds. The
// fault names the kind it read and its problems or reason, never what else the JSON holds: a letter's words reach no
// log by it.
func DecodeOutcome(written []byte) (Outcome, error) {
	var decoded outcomeJSON
	// json's own fault may quote what it read, so it is not passed on
	if json.Unmarshal(written, &decoded) != nil {
		return nil, fmt.Errorf("%w: it is not JSON of an outcome", errUnknownOutcome)
	}
	switch decoded.Kind {
	case sentKind:
		if decoded.Letter != nil {
			return Sent{Letter: *decoded.Letter}, nil
		}
	case refusedKind:
		if problems, isKnown := problemsNamed(decoded.Problems); isKnown && len(problems) > 0 {
			return Refused{First: problems[0], Others: problems[1:]}, nil
		}
	case notSentKind:
		if reason, isKnown := reasonNamed(decoded.Reason); isKnown {
			return NotSent{Reason: reason}, nil
		}
	}
	return nil, fmt.Errorf("%w: of the kind %q, the problems %q and the reason %q", errUnknownOutcome, decoded.Kind,
		decoded.Problems, decoded.Reason)
}

// problemsNamed are the problems of names, in their order, and whether each names one.
func problemsNamed(names []string) (Problems, bool) {
	problems := Problems{}
	for _, name := range names {
		place := slices.IndexFunc(AllProblems(), func(problem Problem) bool { return problem.Name() == name })
		if place < 0 {
			return nil, false
		}
		problems = append(problems, AllProblems()[place])
	}
	return problems, true
}

// reasonNamed is the reason of a name, and whether it names one.
func reasonNamed(name string) (NotTaken, bool) {
	place := slices.IndexFunc(Reasons(), func(reason NotTaken) bool { return reason.Name() == name })
	if place < 0 {
		return TooMany, false
	}
	return Reasons()[place], true
}
