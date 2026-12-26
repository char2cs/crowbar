package host

import (
	"errors"
	"fmt"
)

var ErrExit = errors.New("fake claude exited")

const ExitReplyMismatch = 3

type ExitError struct {
	Code int
}

func (e ExitError) Error() string {
	return fmt.Sprintf("exit with code %d", e.Code)
}

func (e ExitError) Unwrap() error {
	return ErrExit
}
