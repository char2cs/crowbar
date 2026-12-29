package session

import (
	"errors"
	"fmt"
)

var ErrStatus = errors.New("killwrite: unexpected response status")

type StatusError struct {
	Method string
	Path   string
	Status int
	Body   []byte
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("%s %s: status %d: %s: %s", e.Method, e.Path, e.Status, e.Body, ErrStatus)
}

func (e *StatusError) Unwrap() error {
	return ErrStatus
}
