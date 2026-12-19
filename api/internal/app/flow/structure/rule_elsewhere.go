package structure

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrMoveElsewhere = problem.New(problem.TreeCrossContext, "This row can't be moved there.")
