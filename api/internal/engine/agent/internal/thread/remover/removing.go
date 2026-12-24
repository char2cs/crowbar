package remover

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type removing struct {
	records Records
	running Running
	stopper Stopper
	subtree Subtree
}

func New(
	records Records,
	running Running,
	stopper Stopper,
	subtree Subtree,
) Remover {
	return &removing{records: records, running: running, stopper: stopper, subtree: subtree}
}

func (o *removing) Delete(
	ctx context.Context,
	id string,
) (
	[]string,
	error,
) {
	ids, err := o.subtree.Subtree(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("thread: delete %s: subtree: %w", id, err)
	}
	if slices.ContainsFunc(ids, o.running.Is) {
		return nil, fmt.Errorf("thread: delete %s: %w", id, record.ErrSubtreeWorking)
	}
	if err := o.stopAll(ctx, ids); err != nil {
		return nil, err
	}
	return o.forgetAll(ctx, ids)
}

func (o *removing) DeleteStopping(
	ctx context.Context,
	id string,
) (
	[]string,
	error,
) {
	ids, err := o.subtree.Subtree(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("thread: delete %s: subtree: %w", id, err)
	}
	if err := o.stopAll(ctx, ids); err != nil {
		return nil, err
	}
	return o.forgetAll(ctx, ids)
}

func (o *removing) stopAll(
	ctx context.Context,
	ids []string,
) error {
	for _, id := range ids {
		if err := o.stopper.Stop(ctx, id); err != nil {
			return fmt.Errorf("thread: delete: stop %s: %w", id, err)
		}
	}
	return nil
}

func (o *removing) forgetAll(
	ctx context.Context,
	ids []string,
) (
	[]string,
	error,
) {
	for _, id := range ids {
		if err := o.forget(ctx, id); err != nil {
			return nil, err
		}
	}
	return ids, nil
}

func (o *removing) forget(
	ctx context.Context,
	id string,
) error {
	err := o.records.Forget(ctx, id)
	if err != nil && !errors.Is(err, record.ErrNotFound) {
		return fmt.Errorf("thread: delete %s: %w", id, err)
	}
	return nil
}
