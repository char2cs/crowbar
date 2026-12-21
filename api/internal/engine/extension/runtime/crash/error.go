package crash

import (
	"errors"
	"fmt"
)

var ErrArgument = errors.New("invalid call argument")

type Error struct {
	Action string
	Cause  error
}

func (e *Error) Error() string {
	return fmt.Sprintf("%s crashed: %v", e.Action, e.Cause)
}

func (e *Error) Unwrap() error {
	return e.Cause
}
