package command

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/repository/space/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type Spaces struct {
	store    *store.Store
	commands *Executor[store.Tx]
}

func NewSpaces(
	rows *store.Store,
	commands *Executor[store.Tx],
) Spaces {
	return Spaces{store: rows, commands: commands}
}

func (r Spaces) List(
	ctx context.Context,
) (
	[]space.Space,
	error,
) {
	listed, err := r.store.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("space repository: list: %w", err)
	}
	return listed, nil
}

func (r Spaces) Get(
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

func (r Spaces) Create(
	ctx context.Context,
	id string,
	name string,
	root string,
	theme string,
) (
	space.Space,
	error,
) {
	return r.commands.Create(ctx, id, name, root, theme)
}

func (r Spaces) Rename(
	ctx context.Context,
	id string,
	name string,
) (
	space.Space,
	error,
) {
	return r.commands.Rename(ctx, id, name)
}

func (r Spaces) Reorder(
	ctx context.Context,
	id string,
	order int,
) (
	space.Space,
	error,
) {
	return r.commands.Reorder(ctx, id, order)
}

func (r Spaces) SetTheme(
	ctx context.Context,
	id string,
	theme string,
) (
	space.Space,
	error,
) {
	return r.commands.SetTheme(ctx, id, theme)
}

func (r Spaces) OfferTheme(
	ctx context.Context,
	id string,
	theme string,
) (
	space.Space,
	error,
) {
	return r.commands.OfferTheme(ctx, id, theme)
}

func (r Spaces) SetImage(
	ctx context.Context,
	id string,
) (
	space.Space,
	error,
) {
	return r.commands.SetImage(ctx, id)
}

func (r Spaces) SetEmoji(
	ctx context.Context,
	id string,
	emoji string,
) (
	space.Space,
	error,
) {
	return r.commands.SetEmoji(ctx, id, emoji)
}

func (r Spaces) ClearIcon(
	ctx context.Context,
	id string,
) (
	space.Space,
	error,
) {
	return r.commands.ClearIcon(ctx, id)
}

func (r Spaces) Delete(
	ctx context.Context,
	id string,
) error {
	return r.commands.Delete(ctx, id)
}
