package removal

import (
	"context"
	"fmt"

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
	for _, held := range layout.ThreadsIn(root) {
		id := held.String()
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
