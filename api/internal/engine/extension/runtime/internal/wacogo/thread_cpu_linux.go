//go:build linux

package wacogo

import (
	"time"

	"golang.org/x/sys/unix"
)

const (
	cpuClockPerThread = 4
	cpuClockSched     = 2
)

type threadCPU struct {
	clockID int32
	started time.Time
}

func NewThreadCPU() (cpu ThreadCPU) {
	tid := uint32(unix.Gettid())
	return threadCPU{
		clockID: int32(^tid<<3 | cpuClockPerThread | cpuClockSched),
		started: time.Now(),
	}
}

func (cpu threadCPU) Used() (used time.Duration) {
	var spec unix.Timespec
	if err := unix.ClockGettime(cpu.clockID, &spec); err != nil {
		return time.Since(cpu.started)
	}
	return time.Duration(spec.Nano())
}
