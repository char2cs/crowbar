package shell

import "fmt"

type RefusedError struct {
	Op      string
	Message string
}

func (e *RefusedError) Error() string {
	return fmt.Sprintf("shell: driver refused %s: %s", e.Op, e.Message)
}
