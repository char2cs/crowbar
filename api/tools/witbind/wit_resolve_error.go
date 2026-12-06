package witbind

import (
	"errors"
	"fmt"
)

var ErrWitResolve = errors.New("wit resolve error")

type WitResolveError struct {
	Subject string
	Reason  string
}

func (e *WitResolveError) Error() string {
	return fmt.Sprintf("%s: %s", e.Subject, e.Reason)
}

func (e *WitResolveError) Is(target error) bool {
	return target == ErrWitResolve
}
