package cursor

import (
	"errors"
	"fmt"
)

var ErrInvalid = errors.New("cursor: invalid")

type InvalidError struct {
	Cause error
}

func (e *InvalidError) Error() string {
	return fmt.Sprintf("%s: %v", ErrInvalid, e.Cause)
}

func (e *InvalidError) Is(
	target error,
) (
	is bool,
) {
	return target == ErrInvalid
}

func (e *InvalidError) Unwrap() error {
	return e.Cause
}
