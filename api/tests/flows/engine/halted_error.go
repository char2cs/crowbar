package engine

import (
	"errors"
	"fmt"
)

var ErrHalted = errors.New("engine: daemon halted")

type HaltedError struct {
	Message string
}

func (e *HaltedError) Error() string {
	return fmt.Sprintf("%v: %s", ErrHalted, e.Message)
}

func (e *HaltedError) Unwrap() error {
	return ErrHalted
}
