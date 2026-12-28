package text

import (
	"errors"
	"fmt"
)

var (
	ErrInvalidDescriptor = errors.New("agents: invalid descriptor")
	ErrMissingID         = errors.New("missing id")
)

type InvalidError struct {
	ID     string
	Event  string
	Reason string
}

func (e *InvalidError) Error() string {
	if e.ID == "" {
		return fmt.Sprintf("%s: %s", ErrInvalidDescriptor, e.Reason)
	}
	return fmt.Sprintf("%s %q: %s", ErrInvalidDescriptor, e.ID, e.Reason)
}

func (e *InvalidError) Unwrap() error {
	return ErrInvalidDescriptor
}

func Invalid(
	id string,
	format string,
	args ...any,
) error {
	return &InvalidError{ID: id, Reason: fmt.Sprintf(format, args...)}
}

func MissingID() error {
	return fmt.Errorf("%w: %w", ErrInvalidDescriptor, ErrMissingID)
}

func AtEvent(
	event string,
	err error,
) error {
	var invalid *InvalidError
	if errors.As(err, &invalid) {
		invalid.Event = event
	}
	return err
}
