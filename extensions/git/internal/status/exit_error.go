package status

import (
	"fmt"
	"strings"
)

type ExitError struct {
	Op       string
	ExitCode int
	Message  string
}

func (e *ExitError) Error() string {
	return fmt.Sprintf("%s: exit %d: %s", e.Op, e.ExitCode, e.Message)
}

func requireSuccess(
	op string,
	out Output,
) error {
	if out.ExitCode == 0 {
		return nil
	}
	message := strings.TrimSpace(out.Stderr)
	if message == "" {
		message = strings.TrimSpace(out.Stdout)
	}
	return &ExitError{Op: op, ExitCode: out.ExitCode, Message: message}
}
