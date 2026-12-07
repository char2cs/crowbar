package wacogo

import (
	"errors"
	"fmt"
)

const (
	callFailure   = "call %s: %w"
	panicFallback = "panic: %v"
)

func guard(
	action string,
	run func() error,
) (
	err error,
) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = &InstanceCrashError{Action: action, Cause: recoveredError(recovered)}
		}
	}()
	return run()
}

func classify(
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
	return &InstanceCrashError{Action: action, Cause: err}
}

func recoveredError(recovered any) (err error) {
	if cause, isError := recovered.(error); isError {
		return cause
	}
	return fmt.Errorf(panicFallback, recovered)
}
