package retrieval

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrNoFooter = problem.New(problem.Unavailable, "newthread: the extension answered no new-thread footer")
