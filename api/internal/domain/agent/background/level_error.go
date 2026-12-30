package background

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrLevelRefused = problem.New(problem.InvalidArgument, "thread: provider declares no such permission level")

type LevelError struct {
	Provider string
	Level    string
}

func (e *LevelError) Error() string {
	return fmt.Sprintf("provider %q has no permission level %q", e.Provider, e.Level)
}

func (e *LevelError) Unwrap() error {
	return ErrLevelRefused
}
