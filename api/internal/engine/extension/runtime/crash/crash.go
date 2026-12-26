package crash

import (
	"errors"
	"fmt"
)

const (
	callFailure   = "call %s: %w"
	panicFallback = "panic: %v"
)

func Guard(
	action string,
	run func() error,
) (
	err error,
) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = &Error{Action: action, Cause: recoveredError(recovered)}
		}
	}()
	return run()
}

func Classify(
	action string,
	err error,
) (
	classified error,
) {
	if err == nil {
		return nil
	}
	if errors.Is(err, ErrArgument) {
		return fmt.Errorf(callFailure, action, err)
	}
	return &Error{Action: action, Cause: err}
}

func recoveredError(recovered any) (err error) {
	if cause, isError := recovered.(error); isError {
		return cause
	}
	return fmt.Errorf(panicFallback, recovered)
}
