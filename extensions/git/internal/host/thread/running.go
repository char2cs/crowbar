package thread

import (
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/host/thread/internal/state"
)

func (p *port) Running(folder string) (
	running bool,
	err error,
) {
	listed, err := p.List(folder)
	if err != nil {
		return false, fmt.Errorf("thread: running in %s: %w", folder, err)
	}
	return slices.ContainsFunc(listed, isRunning), nil
}

func isRunning(thread state.Thread) bool {
	return thread.State == state.Running
}
