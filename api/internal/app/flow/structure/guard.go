package structure

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/folder/row"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const (
	statePending = "pending"
	stateRunning = "running"
)

func (d *Delete) guard(
	ctx context.Context,
	tree tree.Tree,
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
	tree tree.Tree,
	parent string,
) (
	threads []string,
) {
	for _, item := range tree.Children(parent) {
		if item.Kind == row.Thread {
			threads = append(threads, item.ID)
		}
		threads = append(threads, threadsUnder(tree, item.ID)...)
	}
	return threads
}
