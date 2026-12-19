package newthread

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrUndeclaredSubmit = problem.New(problem.InvalidArgument, "newthread: footer submit is not declared by its extension")
