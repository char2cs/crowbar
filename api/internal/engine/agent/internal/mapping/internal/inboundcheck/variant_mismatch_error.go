package inboundcheck

import (
	"errors"
	"fmt"
)

var ErrVariantMismatch = errors.New("agents: payload is a different variant of this wire event")

type VariantMismatchError struct {
	Descriptor string
	Event      string
	Channel    string
	When       map[string][]string
}

func (e *VariantMismatchError) Error() string {
	return fmt.Sprintf(
		"%s: descriptor %q event %q channel %q when %v",
		ErrVariantMismatch,
		e.Descriptor,
		e.Event,
		e.Channel,
		e.When,
	)
}

func (e *VariantMismatchError) Unwrap() error {
	return ErrVariantMismatch
}
