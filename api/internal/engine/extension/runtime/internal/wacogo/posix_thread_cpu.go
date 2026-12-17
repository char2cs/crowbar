//go:build linux || darwin

package wacogo

import (
	"fmt"
	"time"

	"golang.org/x/sys/unix"
)

type posixThreadCPU struct {
	clockID int32
}

func NewThreadCPU() (
	cpu ThreadCPU,
	err error,
) {
	probe := posixThreadCPU{clockID: threadClockID()}
	if _, err = probe.Used(); err != nil {
		return nil, err
	}
	return probe, nil
}

func (cpu posixThreadCPU) Used() (
	used time.Duration,
	err error,
) {
	var spec unix.Timespec
	if err = unix.ClockGettime(cpu.clockID, &spec); err != nil {
		return 0, fmt.Errorf("clock_gettime: %w", err)
	}
	return time.Duration(spec.Nano()), nil
}
