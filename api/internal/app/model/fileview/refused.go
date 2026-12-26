package fileview

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrRefused = problem.New(problem.Forbidden, "refused")

type Refused struct {
	Extension string
	Reason    string
}

func (e Refused) Error() string {
	return ErrRefused.Error() + ": " + e.Extension + ": " + e.Reason
}

func (e Refused) Unwrap() error {
	return ErrRefused
}
