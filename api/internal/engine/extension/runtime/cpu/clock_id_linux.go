//go:build linux

package cpu

import (
	"fmt"
	"math"

	"golang.org/x/sys/unix"
)

const (
	cpuClockPerThread = 4
	cpuClockSched     = 2
	cpuClockIDShift   = 3
	maxThreadID       = math.MaxInt32 >> cpuClockIDShift
	threadIDFailure   = "cpu: thread id %d out of range"
)

func threadClockID() (
	clockID int32,
	err error,
) {
	tid := unix.Gettid()
	if tid < 0 || tid > maxThreadID {
		return 0, fmt.Errorf(threadIDFailure, tid)
	}
	thread := int32(tid)
	return ^thread<<cpuClockIDShift | cpuClockPerThread | cpuClockSched, nil
}
