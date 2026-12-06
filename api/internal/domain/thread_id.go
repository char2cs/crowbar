package domain

import "github.com/char2cs/crowbar/api/internal/domain/problem"

type ThreadID string

func NewThreadID(
	raw string,
) (
	ThreadID,
	error,
) {
	if raw == "" {
		return "", problem.New(problem.InvalidArgument, "thread id is empty")
	}
	return ThreadID(raw), nil
}

func (t ThreadID) String() string { return string(t) }
