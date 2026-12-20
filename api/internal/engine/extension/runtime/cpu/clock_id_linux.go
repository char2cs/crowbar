//go:build linux

package cpu

import "golang.org/x/sys/unix"

const (
	cpuClockPerThread = 4
	cpuClockSched     = 2
	cpuClockIDShift   = 3
)

func threadClockID() (clockID int32) {
	tid := uint32(unix.Gettid())
	return int32(^tid<<cpuClockIDShift | cpuClockPerThread | cpuClockSched)
}
