package remover

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type removing struct {
	records Records
	running Running
	stopper Stopper
	subtree Subtree
	parks   interface {
		Preempt(
			threadID string,
		) (
			release func(),
		)
	}
	dormancy interface {
		AwaitDormant(
			ctx context.Context,
			threadID string,
		) (
			runner model.Runner,
			live bool,
			err error,
		)
	}
}

func New(
	records Records,
	running Running,
	stopper Stopper,
	subtree Subtree,
	parks interface {
		Preempt(
			threadID string,
		) (
			release func(),
		)
	},
	dormancy interface {
		AwaitDormant(
			ctx context.Context,
			threadID string,
		) (
			runner model.Runner,
			live bool,
			err error,
		)
	},
) Remover {
	return &removing{
		records:  records,
		running:  running,
		stopper:  stopper,
		subtree:  subtree,
		parks:    parks,
		dormancy: dormancy,
	}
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
	return o.remove(ctx, ids)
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
	return o.remove(ctx, ids)
}

func (o *removing) DeleteUnless(
	ctx context.Context,
	id string,
	keep func(context.Context, string) (bool, error),
) (
	bool,
	error,
) {
	ids, err := o.subtree.Subtree(ctx, id)
	if err != nil {
		return false, fmt.Errorf("thread: delete %s: subtree: %w", id, err)
	}
	if slices.ContainsFunc(ids, o.running.Is) {
		return false, fmt.Errorf("thread: delete %s: %w", id, record.ErrSubtreeWorking)
	}
	defer o.hold(ids)()
	if err = o.end(ctx, ids); err != nil {
		return false, err
	}
	kept, err := anyKept(ctx, ids, keep)
	if err != nil {
		return false, fmt.Errorf("thread: delete %s: %w", id, err)
	}
	if kept {
		return true, nil
	}
	_, err = o.forgetAll(ctx, ids)
	return false, err
}

func anyKept(
	ctx context.Context,
	ids []string,
	keep func(context.Context, string) (bool, error),
) (
	bool,
	error,
) {
	for _, id := range ids {
		kept, err := keep(ctx, id)
		if err != nil || kept {
			return kept, err
		}
	}
	return false, nil
}

func (o *removing) remove(
	ctx context.Context,
	ids []string,
) (
	[]string,
	error,
) {
	defer o.hold(ids)()
	if err := o.end(ctx, ids); err != nil {
		return nil, err
	}
	return o.forgetAll(ctx, ids)
}

func (o *removing) hold(
	ids []string,
) (
	release func(),
) {
	releases := make([]func(), 0, len(ids))
	for _, id := range ids {
		releases = append(releases, o.parks.Preempt(id))
	}
	return func() {
		for _, held := range slices.Backward(releases) {
			held()
		}
	}
}

func (o *removing) end(
	ctx context.Context,
	ids []string,
) error {
	if err := o.stopAll(ctx, ids); err != nil {
		return err
	}
	return o.awaitAll(ctx, ids)
}

func (o *removing) awaitAll(
	ctx context.Context,
	ids []string,
) error {
	for _, id := range ids {
		if _, _, err := o.dormancy.AwaitDormant(ctx, id); err != nil {
			return fmt.Errorf("thread: delete: await exit of %s: %w", id, err)
		}
	}
	return nil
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
	for _, id := range slices.Backward(ids) {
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
