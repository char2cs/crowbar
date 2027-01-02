package rpc

import (
	"errors"
	"fmt"
)

var ErrRefused = errors.New("mcp server refused the request")

type RefusedError struct {
	Server string
	Status int
	Body   string
}

func (e RefusedError) Error() string {
	return fmt.Sprintf("mcp %s refused with %d: %s", e.Server, e.Status, e.Body)
}

func (e RefusedError) Unwrap() error {
	return ErrRefused
}
