//go:build linux

package cpu

import (
	"math"

	"golang.org/x/sys/unix"
)

const (
	cpuClockPerThread = 4
	cpuClockSched     = 2
	cpuClockIDShift   = 3
	maxThreadID       = math.MaxInt32 >> cpuClockIDShift
)

func threadClockID() (clockID int32) {
	tid := unix.Gettid()
	if tid < 0 || tid > maxThreadID {
		return unix.CLOCK_THREAD_CPUTIME_ID
	}
	thread := int32(tid)
	return ^thread<<cpuClockIDShift | cpuClockPerThread | cpuClockSched
}
