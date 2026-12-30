package identity

import (
	"errors"
	"fmt"
	"syscall"
)

func (r Process) Signal(
	signal syscall.Signal,
) (
	err error,
) {
	if !r.Owned(r.Boot) {
		return nil
	}
	err = syscall.Kill(r.Group, signal)
	if err != nil && !errors.Is(err, syscall.ESRCH) {
		return fmt.Errorf("orphan: signal process %d: %w", r.Group, err)
	}
	return nil
}
