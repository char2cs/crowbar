package process

import (
	"errors"
	"fmt"
	"syscall"
)

func signalGroup(
	group int,
	signal syscall.Signal,
) (
	err error,
) {
	err = syscall.Kill(-group, signal)
	if err != nil && !errors.Is(err, syscall.ESRCH) {
		return fmt.Errorf("process: signal group %d: %w", group, err)
	}
	return nil
}
