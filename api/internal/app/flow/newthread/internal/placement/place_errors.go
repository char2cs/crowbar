package placement

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrFolderNotReady = problem.New(problem.Conflict, "newthread: the returned folder is not ready")
