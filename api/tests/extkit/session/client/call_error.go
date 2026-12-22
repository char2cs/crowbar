package client

import (
	"errors"
	"fmt"
)

var ErrCall = errors.New("extkit: engine refused the call")

type CallError struct {
	Status  int
	Code    string
	Message string
}

func (e *CallError) Error() string {
	return fmt.Sprintf("status %d %s: %s", e.Status, e.Code, e.Message)
}

func (e *CallError) Unwrap() error {
	return ErrCall
}
