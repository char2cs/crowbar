package hub

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type failure string

const (
	ErrClosed   = failure("stream: shutting down")
	ErrNoSource = failure("stream: no source serves the scope")
)

func (f failure) Error() (message string) {
	return string(f)
}

func (f failure) Unwrap() (err error) {
	return problem.New(f.code(), string(f))
}

func (f failure) code() (code problem.Code) {
	switch f {
	case ErrClosed:
		return problem.Unavailable
	case ErrNoSource:
		return problem.InvalidArgument
	}
	return problem.Internal
}
