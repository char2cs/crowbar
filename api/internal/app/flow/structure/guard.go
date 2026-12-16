package structure

import (
	"context"
	"fmt"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const (
	statePending = "pending"
	stateRunning = "running"
)

func (d *Delete) guard(
	ctx context.Context,
	tree domainfolder.Tree,
	root string,
) (
	pending []string,
	err error,
) {
	for _, thread := range threadsUnder(tree, root) {
		state, err := d.threads.State(ctx, thread)
		if err != nil && problem.CodeOf(err) == problem.NotFound {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("state of thread %s: %w", thread, err)
		}
		if state == stateRunning {
			return nil, fmt.Errorf("thread %s: %w", thread, ErrSubtreeWorking)
		}
		if state == statePending {
			pending = append(pending, thread)
		}
	}
	return pending, nil
}

func threadsUnder(
	tree domainfolder.Tree,
	parent string,
) (
	threads []string,
) {
	for _, row := range tree.Children(parent) {
		if row.Kind == domainfolder.RowThread {
			threads = append(threads, row.ID)
		}
		threads = append(threads, threadsUnder(tree, row.ID)...)
	}
	return threads
}
