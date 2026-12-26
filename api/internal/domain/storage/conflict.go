package storage

import (
	"strconv"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrConflict = problem.New(problem.Conflict, "conflict")

type Conflict struct {
	Revision uint64
}

func (e Conflict) Error() string {
	return ErrConflict.Error() + ": current revision " + strconv.FormatUint(e.Revision, 10)
}

func (e Conflict) Unwrap() error { return ErrConflict }
