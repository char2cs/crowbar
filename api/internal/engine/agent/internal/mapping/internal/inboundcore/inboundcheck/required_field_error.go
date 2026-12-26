package inboundcheck

import (
	"errors"
	"fmt"
)

var ErrRequiredFieldMissing = errors.New("agents: required field resolved to nothing")

type RequiredFieldError struct {
	Descriptor string
	Event      string
	Channel    string
	Field      string
}

func (e *RequiredFieldError) Error() string {
	return fmt.Sprintf(
		"%s: descriptor %q event %q channel %q field %q",
		ErrRequiredFieldMissing,
		e.Descriptor,
		e.Event,
		e.Channel,
		e.Field,
	)
}

func (e *RequiredFieldError) Unwrap() error {
	return ErrRequiredFieldMissing
}
