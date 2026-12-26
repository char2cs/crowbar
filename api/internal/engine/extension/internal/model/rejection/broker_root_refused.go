package rejection

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrRootRefused = problem.New(problem.Forbidden, "root is the filesystem root, the home directory or an ancestor of it")
