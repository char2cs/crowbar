package removal

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var (
	ErrOwnedFolder    = problem.New(problem.Forbidden, "only the owner removes an owned folder")
	ErrSubtreeWorking = problem.New(problem.TreeSubtreeWorking, "A chat in here is still working; stop it first")
)
