package thread

import (
	"context"
	"errors"
	"fmt"
)

func (t *Thread) Delete(
	ctx context.Context,
	id string,
) error {
	ids, err := t.deps.Subtree.Subtree(ctx, id)
	if err != nil {
		return fmt.Errorf("thread: delete %s: subtree: %w", id, err)
	}
	if t.deps.Running.RequireIdle(ids...) != nil {
		return fmt.Errorf("thread: delete %s: %w", id, ErrSubtreeWorking)
	}
	return t.forgetAll(ctx, ids)
}

func (t *Thread) DeleteStopping(
	ctx context.Context,
	id string,
) error {
	ids, err := t.deps.Subtree.Subtree(ctx, id)
	if err != nil {
		return fmt.Errorf("thread: delete %s: subtree: %w", id, err)
	}
	for _, member := range ids {
		if err := t.stopIfWorking(ctx, member); err != nil {
			return err
		}
	}
	return t.forgetAll(ctx, ids)
}

func (t *Thread) stopIfWorking(
	ctx context.Context,
	id string,
) error {
	if !t.deps.Running.Is(id) {
		return nil
	}
	if err := t.deps.Stopper.Stop(ctx, id); err != nil {
		return fmt.Errorf("thread: delete: stop %s: %w", id, err)
	}
	return nil
}

func (t *Thread) forgetAll(
	ctx context.Context,
	ids []string,
) error {
	for _, id := range ids {
		if err := t.forget(ctx, id); err != nil {
			return err
		}
	}
	return nil
}

func (t *Thread) forget(
	ctx context.Context,
	id string,
) error {
	if err := t.tombstones.add(ctx, id); err != nil {
		return err
	}
	err := t.deps.Records.Forget(ctx, id)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return fmt.Errorf("thread: delete %s: %w", id, err)
	}
	return nil
}
