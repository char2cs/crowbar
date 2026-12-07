package wacogo

import (
	"errors"
	"fmt"
)

var ErrImportNotAllowed = errors.New("import is not part of the crowbar:extension world or the WASI stub")

type ImportCheckError struct {
	Name string
}

func (e *ImportCheckError) Error() string {
	return fmt.Sprintf("import %q: %s", e.Name, ErrImportNotAllowed)
}

func (e *ImportCheckError) Unwrap() error {
	return ErrImportNotAllowed
}
