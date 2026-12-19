package structure

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrSubtreeWorking = problem.New(problem.TreeSubtreeWorking, "A chat in here is still working; stop it first")
