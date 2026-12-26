package invocation

import (
	"errors"
	"fmt"
)

var ErrUnsupported = errors.New("unsupported call")

type UnsupportedError struct {
	Name string
	Args Arguments
}

func (e UnsupportedError) Error() string {
	return fmt.Sprintf("%s: unsupported call %v (flows fake)", e.Name, []string(e.Args))
}

func (e UnsupportedError) Unwrap() error {
	return ErrUnsupported
}
