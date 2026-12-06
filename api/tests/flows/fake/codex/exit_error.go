package codex

import (
	"errors"
	"fmt"
)

var ErrExit = errors.New("codex: script exited the process")

type ExitError struct {
	Code int
}

func (e *ExitError) Error() string {
	return fmt.Sprintf("%s: code %d", ErrExit.Error(), e.Code)
}

func (e *ExitError) Unwrap() error {
	return ErrExit
}
