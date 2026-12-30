package alarm

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"time"

	"golang.org/x/sys/unix"
)

const expirationCountSize = 8

type timerfd struct {
	file *os.File
}

func open() (
	opened kernel,
	err error,
) {
	descriptor, err := unix.TimerfdCreate(unix.CLOCK_REALTIME, unix.TFD_NONBLOCK|unix.TFD_CLOEXEC)
	if err != nil {
		return nil, fmt.Errorf("create timerfd: %w", err)
	}
	return &timerfd{file: os.NewFile(uintptr(descriptor), "timerfd")}, nil
}

func (t *timerfd) Set(
	at time.Time,
) (err error) {
	connection, err := t.file.SyscallConn()
	if err != nil {
		return fmt.Errorf("reach timerfd: %w", err)
	}
	moment := &unix.ItimerSpec{Value: unix.NsecToTimespec(at.UnixNano())}
	controlled := connection.Control(func(descriptor uintptr) {
		err = unix.TimerfdSettime(int(descriptor), unix.TFD_TIMER_ABSTIME|unix.TFD_TIMER_CANCEL_ON_SET, moment, nil)
	})
	return armed(cmp.Or(controlled, err))
}

func armed(
	answer error,
) (err error) {
	if errors.Is(answer, unix.ECANCELED) {
		return errClockSet
	}
	if answer != nil {
		return fmt.Errorf("set timerfd: %w", answer)
	}
	return nil
}

func (t *timerfd) Wait() (err error) {
	_, err = t.file.Read(make([]byte, expirationCountSize))
	clockWasSet := errors.Is(err, unix.ECANCELED)
	if clockWasSet {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read timerfd: %w", err)
	}
	return nil
}

func (t *timerfd) Close() (err error) {
	if err = t.file.Close(); err != nil {
		return fmt.Errorf("close timerfd: %w", err)
	}
	return nil
}
