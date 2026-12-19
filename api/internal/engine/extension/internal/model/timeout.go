package model

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrTimeout = problem.New(problem.Timeout, "timeout")
