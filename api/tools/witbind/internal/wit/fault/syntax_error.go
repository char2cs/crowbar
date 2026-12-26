package fault

import (
	"errors"
	"fmt"
)

var ErrSyntax = errors.New("wit syntax error")

type SyntaxError struct {
	File    string
	Line    int
	Message string
}

func (e *SyntaxError) Error() string {
	return fmt.Sprintf("%s:%d: %s", e.File, e.Line, e.Message)
}

func (e *SyntaxError) Is(target error) bool {
	return target == ErrSyntax
}
