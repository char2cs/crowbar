package wacogo

import "errors"

var (
	ErrCpuBudget = errors.New("cpu budget exceeded")
	ErrWallClock = errors.New("wall clock limit exceeded")
)
