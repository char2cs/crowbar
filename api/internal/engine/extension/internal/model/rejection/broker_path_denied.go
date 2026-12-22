package rejection

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrPathDenied = problem.New(problem.Forbidden, "path is on the deny-list")
