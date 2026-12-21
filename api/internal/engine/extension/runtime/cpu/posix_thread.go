//go:build linux || darwin

package cpu

import (
	"fmt"
	"time"

	"golang.org/x/sys/unix"
)

type posixThread struct {
	clockID int32
}

func New() (
	cpu Thread,
	err error,
) {
	clockID, err := threadClockID()
	if err != nil {
		return nil, err
	}
	probe := posixThread{clockID: clockID}
	if _, err = probe.Used(); err != nil {
		return nil, err
	}
	return probe, nil
}

func (cpu posixThread) Used() (
	used time.Duration,
	err error,
) {
	var spec unix.Timespec
	if err = unix.ClockGettime(cpu.clockID, &spec); err != nil {
		return 0, fmt.Errorf("clock_gettime: %w", err)
	}
	return time.Duration(spec.Nano()), nil
}
