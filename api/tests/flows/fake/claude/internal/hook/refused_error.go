package hook

import (
	"errors"
	"fmt"
)

var ErrRefused = errors.New("hook refused")

type RefusedError struct {
	Route  string
	Status int
	Body   string
}

func (e RefusedError) Error() string {
	return fmt.Sprintf("hook %s refused with %d: %s", e.Route, e.Status, e.Body)
}

func (e RefusedError) Unwrap() error {
	return ErrRefused
}
