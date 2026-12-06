package main

import (
	"errors"
	"fmt"
)

var ErrExit = errors.New("fake claude exited")

type ExitError struct {
	Code int
}

func (e ExitError) Error() string {
	return fmt.Sprintf("exit with code %d", e.Code)
}

func (e ExitError) Unwrap() error {
	return ErrExit
}
