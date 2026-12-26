package check

import (
	"errors"
	"fmt"
)

var ErrNotAllowed = errors.New("import is not part of the crowbar:extension world or the WASI stub")

type ImportError struct {
	Name string
}

func (e *ImportError) Error() string {
	return fmt.Sprintf("import %q: %s", e.Name, ErrNotAllowed)
}

func (e *ImportError) Unwrap() error {
	return ErrNotAllowed
}
