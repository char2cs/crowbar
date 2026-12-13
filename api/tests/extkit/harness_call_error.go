package extkit

import (
	"errors"
	"fmt"
)

var ErrCall = errors.New("extkit: engine refused the call")

type HarnessCallError struct {
	Status  int
	Code    string
	Message string
}

func (e *HarnessCallError) Error() string {
	return fmt.Sprintf("status %d %s: %s", e.Status, e.Code, e.Message)
}

func (e *HarnessCallError) Unwrap() error {
	return ErrCall
}
