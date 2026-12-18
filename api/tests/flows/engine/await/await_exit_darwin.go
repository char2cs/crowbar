package await

import (
	"errors"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/engine/reap"

	"golang.org/x/sys/unix"
)

func AwaitExit(
	timeout time.Duration,
	members []reap.Member,
) error {
	queue, err := unix.Kqueue()
	if err != nil {
		return fmt.Errorf("await exit: kqueue: %w", err)
	}
	defer func() { _ = unix.Close(queue) }()
	pending := map[int]reap.Member{}
	for _, member := range members {
		var watch unix.Kevent_t
		unix.SetKevent(&watch, member.PID, unix.EVFILT_PROC, unix.EV_ADD|unix.EV_ONESHOT)
		watch.Fflags = unix.NOTE_EXIT
		_, err := unix.Kevent(queue, []unix.Kevent_t{watch}, nil, nil)
		if errors.Is(err, unix.ESRCH) {
			continue
		}
		if err != nil {
			return fmt.Errorf("await exit %d: kevent: %w", member.PID, err)
		}
		pending[member.PID] = member
	}
	deadline := time.Now().Add(timeout)
	events := make([]unix.Kevent_t, len(members)+1)
	for len(pending) > 0 {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return leftover(pending)
		}
		limit := unix.NsecToTimespec(remaining.Nanoseconds())
		ready, err := unix.Kevent(queue, nil, events, &limit)
		if err != nil && !errors.Is(err, unix.EINTR) {
			return fmt.Errorf("await exit: kevent: %w", err)
		}
		for _, event := range events[:max(ready, 0)] {
			delete(pending, int(event.Ident))
		}
	}
	return nil
}

func leftover(
	pending map[int]reap.Member,
) error {
	members := make([]reap.Member, 0, len(pending))
	for _, member := range pending {
		members = append(members, member)
	}
	return &reap.LeftoverError{Members: members}
}
