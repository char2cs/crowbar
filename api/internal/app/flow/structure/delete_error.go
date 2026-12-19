package structure

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrOwnedFolder = problem.New(problem.Forbidden, "only the owner removes an owned folder")
