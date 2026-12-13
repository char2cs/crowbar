package extkit

import (
	"errors"
	"fmt"
)

var ErrCLIExit = errors.New("extkit: crowbar exited non-zero")

type HarnessExitError struct {
	Args   []string
	Code   int
	Stderr string
}

func (e *HarnessExitError) Error() string {
	return fmt.Sprintf("crowbar %v exited %d: %s", e.Args, e.Code, e.Stderr)
}

func (e *HarnessExitError) Unwrap() error {
	return ErrCLIExit
}
