package witbind

import (
	"errors"
	"fmt"
)

var ErrWitSyntax = errors.New("wit syntax error")

type WitSyntaxError struct {
	File    string
	Line    int
	Message string
}

func (e *WitSyntaxError) Error() string {
	return fmt.Sprintf("%s:%d: %s", e.File, e.Line, e.Message)
}

func (e *WitSyntaxError) Is(target error) bool {
	return target == ErrWitSyntax
}
