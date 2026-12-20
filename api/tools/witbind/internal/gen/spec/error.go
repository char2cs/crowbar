package spec

import (
	"errors"
	"fmt"
)

var ErrGen = errors.New("wit generate error")

type Error struct {
	Subject string
	Reason  string
}

func (e *Error) Error() string {
	return fmt.Sprintf("%s: %s", e.Subject, e.Reason)
}

func (e *Error) Is(target error) bool {
	return target == ErrGen
}
