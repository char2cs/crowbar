package wacogo

import "errors"

var (
	ErrCpuBudget         = errors.New("cpu budget exceeded")
	ErrWallClock         = errors.New("wall clock limit exceeded")
	ErrThreadCPU         = errors.New("thread cpu clock unavailable")
	ErrThreadCPUUnusable = errors.New("thread cpu clock unsupported on this platform")
)
