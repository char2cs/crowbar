package engine

import (
	"errors"
	"fmt"
	"strings"
)

var ErrLeftoverProcesses = errors.New("engine: processes outlived the engine")

type LeftoverError struct {
	Members []Member
}

func (e *LeftoverError) Error() string {
	lines := make([]string, 0, len(e.Members))
	for _, member := range e.Members {
		lines = append(lines, fmt.Sprintf("%d %s", member.PID, member.Command))
	}
	return fmt.Sprintf("%v: %s", ErrLeftoverProcesses, strings.Join(lines, "; "))
}

func (e *LeftoverError) Unwrap() error {
	return ErrLeftoverProcesses
}
