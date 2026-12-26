package failure

import "fmt"

type ConflictError struct {
	Cause error
}

func (e ConflictError) Error() string {
	return fmt.Sprintf("folder: conflict: %v", e.Cause)
}

func (e ConflictError) Unwrap() error {
	return e.Cause
}
