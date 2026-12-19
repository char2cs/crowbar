package model

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrCancelled = problem.New(problem.Interrupted, "cancelled")
