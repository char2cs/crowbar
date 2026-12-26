package retrieval

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrNoFooter = problem.New(problem.Unavailable, "This folder is not ready for a new thread yet. Retry when it is.")
