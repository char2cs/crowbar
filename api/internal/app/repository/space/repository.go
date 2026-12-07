package space

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/app/repository/space/internal/command"
	"github.com/char2cs/crowbar/api/internal/app/repository/space/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type Repository struct {
	store    *store.Store
	commands *command.Executor[store.Tx]
}

func New(
	ctx context.Context,
	db *gorm.DB,
) (
	*Repository,
	error,
) {
	rows, err := store.New(ctx, db)
	if err != nil {
		return nil, fmt.Errorf("space repository: %w", err)
	}
	return &Repository{store: rows, commands: command.New(rows)}, nil
}

func (r *Repository) List(
	ctx context.Context,
) (
	[]space.Space,
	error,
) {
	spaces, err := r.store.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("space repository: list: %w", err)
	}
	return spaces, nil
}

func (r *Repository) Get(
	ctx context.Context,
	id string,
) (
	space.Space,
	error,
) {
	found, ok, err := r.store.Find(ctx, id)
	if err != nil {
		return space.Space{}, fmt.Errorf("space repository: get: %w", err)
	}
	if !ok {
		return space.Space{}, fmt.Errorf("space repository: get: id %s: %w", id, problem.ErrNotFound)
	}
	return found, nil
}

func (r *Repository) Create(
	ctx context.Context,
	id string,
	name string,
	root string,
) (
	space.Space,
	error,
) {
	return r.commands.Create(ctx, id, name, root)
}

func (r *Repository) Rename(
	ctx context.Context,
	id string,
	name string,
) (
	space.Space,
	error,
) {
	return r.commands.Rename(ctx, id, name)
}

func (r *Repository) Reorder(
	ctx context.Context,
	id string,
	order int,
) (
	space.Space,
	error,
) {
	return r.commands.Reorder(ctx, id, order)
}

func (r *Repository) SetImage(
	ctx context.Context,
	id string,
) (
	space.Space,
	error,
) {
	return r.commands.SetImage(ctx, id)
}

func (r *Repository) SetEmoji(
	ctx context.Context,
	id string,
	emoji string,
) (
	space.Space,
	error,
) {
	return r.commands.SetEmoji(ctx, id, emoji)
}

func (r *Repository) ClearIcon(
	ctx context.Context,
	id string,
) (
	space.Space,
	error,
) {
	return r.commands.ClearIcon(ctx, id)
}
