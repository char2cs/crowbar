package remover

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type Remover struct {
	deps Deps
}

func New(
	deps Deps,
) *Remover {
	return &Remover{deps: deps}
}

func (o *Remover) Delete(
	ctx context.Context,
	id string,
) (
	[]string,
	error,
) {
	ids, err := o.deps.Subtree.Subtree(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("thread: delete %s: subtree: %w", id, err)
	}
	if o.deps.Running.RequireIdle(ids...) != nil {
		return nil, fmt.Errorf("thread: delete %s: %w", id, record.ErrSubtreeWorking)
	}
	return o.forgetAll(ctx, ids)
}

func (o *Remover) DeleteStopping(
	ctx context.Context,
	id string,
) (
	[]string,
	error,
) {
	ids, err := o.deps.Subtree.Subtree(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("thread: delete %s: subtree: %w", id, err)
	}
	for _, member := range ids {
		if err := o.stopIfWorking(ctx, member); err != nil {
			return nil, err
		}
	}
	return o.forgetAll(ctx, ids)
}

func (o *Remover) stopIfWorking(
	ctx context.Context,
	id string,
) error {
	if !o.deps.Running.Is(id) {
		return nil
	}
	if err := o.deps.Stopper.Stop(ctx, id); err != nil {
		return fmt.Errorf("thread: delete: stop %s: %w", id, err)
	}
	return nil
}

func (o *Remover) forgetAll(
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

func (o *Remover) forget(
	ctx context.Context,
	id string,
) error {
	err := o.deps.Records.Forget(ctx, id)
	if err != nil && !errors.Is(err, record.ErrNotFound) {
		return fmt.Errorf("thread: delete %s: %w", id, err)
	}
	return nil
}
