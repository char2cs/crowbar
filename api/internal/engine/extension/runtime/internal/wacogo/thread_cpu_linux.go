//go:build linux

package wacogo

import (
	"fmt"
	"time"

	"golang.org/x/sys/unix"
)

const (
	cpuClockPerThread = 4
	cpuClockSched     = 2
	cpuClockIDShift   = 3
)

type threadCPU struct {
	clockID int32
}

func NewThreadCPU() (cpu ThreadCPU, err error) {
	tid := uint32(unix.Gettid())
	probe := threadCPU{clockID: int32(^tid<<cpuClockIDShift | cpuClockPerThread | cpuClockSched)}
	if _, err = probe.Used(); err != nil {
		return nil, err
	}
	return probe, nil
}

func (cpu threadCPU) Used() (used time.Duration, err error) {
	var spec unix.Timespec
	if err = unix.ClockGettime(cpu.clockID, &spec); err != nil {
		return 0, fmt.Errorf("%w: clock_gettime: %w", ErrThreadCPU, err)
	}
	return time.Duration(spec.Nano()), nil
}
