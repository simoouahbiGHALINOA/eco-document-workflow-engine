package workflow

import "errors"

var ErrInvalidTransition = errors.New("transition is not allowed")

type State string
type Action string

const (
	Draft    State = "draft"
	Review   State = "review"
	Approved State = "approved"
	Archived State = "archived"
)

const (
	Submit         Action = "submit"
	Approve        Action = "approve"
	RequestChanges Action = "request_changes"
	Resubmit       Action = "resubmit"
	Archive        Action = "archive"
)

func Transition(current State, action Action) (State, error) {
	switch {
	case current == Draft && action == Submit:
		return Review, nil
	case current == Review && action == Approve:
		return Approved, nil
	case current == Review && action == RequestChanges:
		return Draft, nil
	case current == Approved && action == Archive:
		return Archived, nil
	case current == Draft && action == Resubmit:
		return Review, nil
	default:
		return current, ErrInvalidTransition
	}
}
