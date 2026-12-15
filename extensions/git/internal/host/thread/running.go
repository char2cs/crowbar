package thread

import (
	"fmt"
	"slices"
)

func (p *Port) Running(folder string) (
	running bool,
	err error,
) {
	listed, err := p.List(folder)
	if err != nil {
		return false, fmt.Errorf("thread: running in %s: %w", folder, err)
	}
	return slices.ContainsFunc(listed, isRunning), nil
}

func isRunning(thread Thread) bool {
	return thread.State == StateRunning
}
