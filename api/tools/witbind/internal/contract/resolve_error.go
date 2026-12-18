package contract

import (
	"errors"
	"fmt"
)

var ErrResolve = errors.New("wit resolve error")

type ResolveError struct {
	Subject string
	Reason  string
}

func (e *ResolveError) Error() string {
	return fmt.Sprintf("%s: %s", e.Subject, e.Reason)
}

func (e *ResolveError) Is(target error) bool {
	return target == ErrResolve
}
