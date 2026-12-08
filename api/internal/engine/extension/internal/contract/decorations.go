package contract

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type Decorations struct {
	owner domain.ExtensionID
	ports DecorationsPorts
}

func NewDecorations(
	owner domain.ExtensionID,
	ports DecorationsPorts,
) *Decorations {
	return &Decorations{owner: owner, ports: ports}
}

func (d *Decorations) key(
	ctx context.Context,
	target runtime.Target,
	surface string,
) (
	key decoration.Key,
	err error,
) {
	built, bound := Bound(ctx)
	if !bound {
		return key, model.Failed{Reason: noCallContext}
	}
	converted, err := decorationTarget(target, built.SpaceID)
	if err != nil {
		return key, err
	}
	return decoration.Key{Owner: d.owner, Space: built.SpaceID, Target: converted, Surface: surface}, nil
}

func (d *Decorations) Get(
	ctx context.Context,
	target runtime.Target,
	surface string,
) (
	result []runtime.Decoration,
	err error,
) {
	key, err := d.key(ctx, target, surface)
	if errors.Is(err, model.ErrInvalid) {
		return []runtime.Decoration{}, nil
	}
	if err != nil {
		return nil, err
	}
	items, err := d.ports.Store.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	result = make([]runtime.Decoration, 0, len(items))
	for _, item := range items {
		restored, restoreErr := storedDecoration(item)
		if restoreErr != nil {
			return nil, restoreErr
		}
		result = append(result, restored)
	}
	return result, nil
}

func (d *Decorations) Set(
	ctx context.Context,
	target runtime.Target,
	surface string,
	items []runtime.Decoration,
) (
	result runtime.Result[runtime.Unit, runtime.Error],
	err error,
) {
	return settledUnit(d.set(ctx, target, surface, items)), nil
}

func (d *Decorations) set(
	ctx context.Context,
	target runtime.Target,
	surface string,
	items []runtime.Decoration,
) (
	err error,
) {
	key, err := d.key(ctx, target, surface)
	if err != nil {
		return err
	}
	if err = d.admit(ctx, key, items); err != nil {
		return err
	}
	converted := make([]decoration.Item, 0, len(items))
	for _, item := range items {
		next, convertErr := decorationItem(item)
		if convertErr != nil {
			return convertErr
		}
		converted = append(converted, next)
	}
	return d.ports.Store.Set(ctx, key, converted)
}

func (d *Decorations) Clear(
	ctx context.Context,
	target runtime.Target,
	surface string,
) (
	result runtime.Result[runtime.Unit, runtime.Error],
	err error,
) {
	key, err := d.key(ctx, target, surface)
	if err != nil {
		return failed[runtime.Unit](err), nil
	}
	return settledUnit(d.ports.Store.Clear(ctx, key)), nil
}
