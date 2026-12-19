package refusal

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const ExitReserved = 11

const ReservedID domain.ExtensionID = "git"

var ErrReserved = problem.New(problem.Forbidden, "id is reserved")

type Reserved struct {
	ID domain.ExtensionID
}

func (e Reserved) Error() string { return ErrReserved.Error() + ": " + e.ID.String() }

func (e Reserved) Unwrap() error { return ErrReserved }

func (e Reserved) Exit() int { return ExitReserved }
