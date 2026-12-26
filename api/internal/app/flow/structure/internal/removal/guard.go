package removal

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

func (d *deletion) guard(
	ctx context.Context,
	layout tree.Tree,
	root string,
) (
	pending []string,
	err error,
) {
	for _, id := range threadsUnder(layout, root) {
		state, err := d.threads.State(ctx, id)
		if err != nil && problem.CodeOf(err) == problem.NotFound {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("state of thread %s: %w", id, err)
		}
		if state == stateRunning {
			return nil, fmt.Errorf("thread %s: %w", id, ErrSubtreeWorking)
		}
		if state == statePending {
			pending = append(pending, id)
		}
	}
	return pending, nil
}

func threadsUnder(
	layout tree.Tree,
	parent string,
) (
	threads []string,
) {
	for _, item := range layout.Children(parent) {
		if item.Kind == row.Thread {
			threads = append(threads, item.ID)
		}
		threads = append(threads, threadsUnder(layout, item.ID)...)
	}
	return threads
}
