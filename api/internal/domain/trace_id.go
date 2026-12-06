package domain

import "github.com/char2cs/crowbar/api/internal/domain/problem"

type TraceID string

func NewTraceID(
	raw string,
) (
	TraceID,
	error,
) {
	if raw == "" {
		return "", problem.New(problem.InvalidArgument, "trace id is empty")
	}
	return TraceID(raw), nil
}

func (t TraceID) String() string { return string(t) }
