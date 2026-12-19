package model

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrUnavailable = problem.New(problem.Unavailable, "unavailable")

type Unavailable struct {
	Reason string
}

func (e Unavailable) Error() string { return ErrUnavailable.Error() + ": " + e.Reason }

func (e Unavailable) Unwrap() error { return ErrUnavailable }
