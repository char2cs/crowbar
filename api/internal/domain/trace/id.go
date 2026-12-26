package trace

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type ID string

func NewID(
	raw string,
) (
	ID,
	error,
) {
	if raw == "" {
		return "", problem.New(problem.InvalidArgument, "trace id is empty")
	}
	return ID(raw), nil
}

func (t ID) String() string { return string(t) }
