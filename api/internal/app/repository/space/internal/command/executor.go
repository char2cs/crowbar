package command

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type Executor[T Tx] struct {
	unit Unit[T]
}

func New[T Tx](
	unit Unit[T],
) *Executor[T] {
	return &Executor[T]{unit: unit}
}

func (e *Executor[T]) Create(
	ctx context.Context,
	id string,
	name string,
	root string,
) (
	created space.Space,
	err error,
) {
	if id == "" {
		return space.Space{}, fmt.Errorf("space: create: id is empty: %w", problem.ErrInvalidArgument)
	}
	err = e.unit.Atomically(ctx, func(tx T) error {
		all, err := tx.All(ctx)
		if err != nil {
			return fmt.Errorf("space: create %s: %w", id, err)
		}
		if existing, err := find(all, id); err == nil {
			created = existing
			return nil
		}
		created = space.Space{ID: id, Name: name, Root: root, Order: nextOrder(all)}
		return write(ctx, tx, created)
	})
	return created, err
}

func (e *Executor[T]) Rename(
	ctx context.Context,
	id string,
	name string,
) (
	space.Space,
	error,
) {
	return e.edit(
		ctx,
		id,
		func(
			current space.Space,
		) (
			space.Space,
			error,
		) {
			trimmed := strings.TrimSpace(name)
			if trimmed == "" {
				return space.Space{}, fmt.Errorf("space: rename %s: name is empty: %w", id, problem.ErrInvalidArgument)
			}
			current.Name = trimmed
			return current, nil
		},
	)
}

func (e *Executor[T]) SetImage(
	ctx context.Context,
	id string,
) (
	space.Space,
	error,
) {
	return e.edit(
		ctx,
		id,
		func(
			current space.Space,
		) (
			space.Space,
			error,
		) {
			current.Icon = space.Icon{HasImage: true, ImageVersion: current.Icon.ImageVersion + 1}
			return current, nil
		},
	)
}

func (e *Executor[T]) SetEmoji(
	ctx context.Context,
	id string,
	emoji string,
) (
	space.Space,
	error,
) {
	return e.edit(
		ctx,
		id,
		func(
			current space.Space,
		) (
			space.Space,
			error,
		) {
			current.Icon = space.Icon{Emoji: emoji, ImageVersion: current.Icon.ImageVersion}
			return current, nil
		},
	)
}

func (e *Executor[T]) ClearIcon(
	ctx context.Context,
	id string,
) (
	space.Space,
	error,
) {
	return e.edit(
		ctx,
		id,
		func(
			current space.Space,
		) (
			space.Space,
			error,
		) {
			current.Icon = space.Icon{ImageVersion: current.Icon.ImageVersion}
			return current, nil
		},
	)
}

func (e *Executor[T]) Reorder(
	ctx context.Context,
	id string,
	order int,
) (
	moved space.Space,
	err error,
) {
	err = e.unit.Atomically(ctx, func(tx T) error {
		all, err := tx.All(ctx)
		if err != nil {
			return fmt.Errorf("space: reorder %s: %w", id, err)
		}
		if _, err := find(all, id); err != nil {
			return err
		}
		arranged := arrange(all, id, order)
		if err := writeAll(ctx, tx, changedAmong(all, arranged)); err != nil {
			return err
		}
		moved, err = find(arranged, id)
		return err
	})
	return moved, err
}

func (e *Executor[T]) Delete(
	ctx context.Context,
	id string,
) error {
	return e.unit.Atomically(ctx, func(tx T) error {
		all, err := tx.All(ctx)
		if err != nil {
			return fmt.Errorf("space: delete %s: %w", id, err)
		}
		if _, err := find(all, id); err != nil {
			return err
		}
		if err := tx.Delete(ctx, id); err != nil {
			return fmt.Errorf("space: delete %s: %w", id, err)
		}
		return nil
	})
}

func (e *Executor[T]) edit(
	ctx context.Context,
	id string,
	change func(current space.Space) (space.Space, error),
) (
	updated space.Space,
	err error,
) {
	err = e.unit.Atomically(ctx, func(tx T) error {
		all, err := tx.All(ctx)
		if err != nil {
			return fmt.Errorf("space: edit %s: %w", id, err)
		}
		current, err := find(all, id)
		if err != nil {
			return err
		}
		updated, err = change(current)
		if err != nil || updated == current {
			return err
		}
		return write(ctx, tx, updated)
	})
	return updated, err
}

func find(
	spaces []space.Space,
	id string,
) (
	found space.Space,
	err error,
) {
	at := slices.IndexFunc(spaces, func(s space.Space) bool { return s.ID == id })
	if at < 0 {
		return space.Space{}, fmt.Errorf("space: id %s: %w", id, problem.ErrNotFound)
	}
	return spaces[at], nil
}

func nextOrder(
	spaces []space.Space,
) (
	next int,
) {
	for _, s := range spaces {
		next = max(next, s.Order+1)
	}
	return next
}

func (e *Executor[T]) Import(
	ctx context.Context,
	imported space.Space,
) error {
	if imported.ID == "" {
		return fmt.Errorf("space: import: id is empty: %w", problem.ErrInvalidArgument)
	}
	return e.unit.Atomically(ctx, func(tx T) error {
		all, err := tx.All(ctx)
		if err != nil {
			return fmt.Errorf("space: import %s: %w", imported.ID, err)
		}
		if _, err := find(all, imported.ID); err == nil {
			return nil
		}
		return write(ctx, tx, imported)
	})
}
