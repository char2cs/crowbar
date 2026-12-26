package refusal

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const ExitReserved = 11

const ReservedID extension.ID = "git"

var ErrReserved = problem.New(problem.Forbidden, "id is reserved")

type Reserved struct {
	ID extension.ID
}

func (e Reserved) Error() string { return ErrReserved.Error() + ": " + e.ID.String() }

func (e Reserved) Unwrap() error { return ErrReserved }

func (e Reserved) Exit() int { return ExitReserved }
