package cli

import (
	"errors"
	"fmt"
)

var ErrCLIExit = errors.New("extkit: crowbar exited non-zero")

type ExitError struct {
	Args   []string
	Code   int
	Stderr string
}

func (e *ExitError) Error() string {
	return fmt.Sprintf("crowbar %v exited %d: %s", e.Args, e.Code, e.Stderr)
}

func (e *ExitError) Unwrap() error {
	return ErrCLIExit
}
