package runproc

import (
	"errors"
	"fmt"
)

var ErrCommandFailed = errors.New("agents: provider command failed")

type ExitError struct {
	Code int
}

func (e *ExitError) Error() string {
	return fmt.Sprintf("%s (exit %d)", ErrCommandFailed, e.Code)
}

func (e *ExitError) Unwrap() error { return ErrCommandFailed }
