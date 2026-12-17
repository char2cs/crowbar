//go:build darwin

package wacogo

import "golang.org/x/sys/unix"

func threadClockID() (clockID int32) {
	return unix.CLOCK_THREAD_CPUTIME_ID
}
