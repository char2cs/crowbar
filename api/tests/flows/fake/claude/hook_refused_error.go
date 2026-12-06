package main

import (
	"errors"
	"fmt"
)

var ErrHookRefused = errors.New("hook refused")

type HookRefusedError struct {
	Route  string
	Status int
	Body   string
}

func (e HookRefusedError) Error() string {
	return fmt.Sprintf("hook %s refused with %d: %s", e.Route, e.Status, e.Body)
}

func (e HookRefusedError) Unwrap() error {
	return ErrHookRefused
}
