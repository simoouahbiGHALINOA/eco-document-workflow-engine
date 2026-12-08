package workflow

import (
	"errors"
	"testing"
)

func TestAllowedDocumentLifecycle(t *testing.T) {
	state, err := Transition(Draft, Submit)
	if err != nil || state != Review {
		t.Fatalf("Transition() = %q, %v; want review", state, err)
	}
	state, err = Transition(state, Approve)
	if err != nil || state != Approved {
		t.Fatalf("Transition() = %q, %v; want approved", state, err)
	}
	state, err = Transition(state, Archive)
	if err != nil || state != Archived {
		t.Fatalf("Transition() = %q, %v; want archived", state, err)
	}
}

func TestRejectsInvalidTransition(t *testing.T) {
	state, err := Transition(Draft, Approve)
	if !errors.Is(err, ErrInvalidTransition) || state != Draft {
		t.Fatalf("Transition() = %q, %v; want unchanged state and error", state, err)
	}
}
