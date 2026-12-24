package ledger

import "fmt"

type StatusError struct {
	Status int
	Wanted any
}

func (e *StatusError) Error() string {
	if e.Wanted == nil {
		return fmt.Sprintf("status %d: %v", e.Status, ErrUnexpected)
	}
	return fmt.Sprintf("status %d, want %v: %v", e.Status, e.Wanted, ErrUnexpected)
}

func (e *StatusError) Unwrap() error {
	return ErrUnexpected
}
