package frame

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var (
	ErrThreadNotFound = problem.New(problem.NotFound, "snapshot: thread not found")
	ErrBlobNotFound   = problem.New(problem.NotFound, "snapshot: blob not found")
	ErrThreadDeleted  = problem.New(problem.NotFound, "snapshot: thread deleted")
)
