package main

import (
	"errors"
	"fmt"
)

var ErrRemote = errors.New("mcp server answered with an error")

type RemoteError struct {
	Server  string
	Code    int
	Message string
}

func (e RemoteError) Error() string {
	return fmt.Sprintf("mcp %s: error %d: %s", e.Server, e.Code, e.Message)
}

func (e RemoteError) Unwrap() error {
	return ErrRemote
}
