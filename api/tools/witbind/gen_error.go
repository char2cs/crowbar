package witbind

import (
	"errors"
	"fmt"
)

var ErrGen = errors.New("wit generate error")

type GenError struct {
	Subject string
	Reason  string
}

func (e *GenError) Error() string {
	return fmt.Sprintf("%s: %s", e.Subject, e.Reason)
}

func (e *GenError) Is(target error) bool {
	return target == ErrGen
}
