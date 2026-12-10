package engine

import (
	"errors"
	"fmt"
	"strings"
)

var ErrProviderEscaped = errors.New("engine: a provider process is not a fake")

type ProviderEscapeError struct {
	Members []Member
}

func (e *ProviderEscapeError) Error() string {
	lines := make([]string, 0, len(e.Members))
	for _, member := range e.Members {
		lines = append(lines, fmt.Sprintf("%d %s", member.PID, member.Command))
	}
	return fmt.Sprintf("%v: %s", ErrProviderEscaped, strings.Join(lines, "; "))
}

func (e *ProviderEscapeError) Unwrap() error {
	return ErrProviderEscaped
}
