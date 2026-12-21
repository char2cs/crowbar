//go:build darwin

package cpu

import "golang.org/x/sys/unix"

func threadClockID() (
	clockID int32,
	err error,
) {
	return unix.CLOCK_THREAD_CPUTIME_ID, nil
}
