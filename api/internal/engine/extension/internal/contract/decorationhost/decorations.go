package decorationhost

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/witresult"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/stored"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witdecorations "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/decorations"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type decorations struct {
	owner extension.ID
	ports DecorationsPorts
}

func NewDecorations(
	owner extension.ID,
	ports DecorationsPorts,
) witdecorations.Host {
	return &decorations{owner: owner, ports: ports}
}

func (d *decorations) key(
	ctx context.Context,
	target wittypes.Target,
	surface string,
) (
	key subject.Key,
	err error,
) {
	built, inCall := bound.Bound(ctx)
	if !inCall {
		return key, fault.Failed{Reason: bound.NoCallContext}
	}
	converted, err := decorationTarget(target, built.SpaceID)
	if err != nil {
		return key, err
	}
	return subject.Key{Owner: d.owner, Space: built.SpaceID, Target: converted, Surface: surface}, nil
}

func (d *decorations) Get(
	ctx context.Context,
	target wittypes.Target,
	surface string,
) (
	result []wittypes.Decoration,
	err error,
) {
	key, err := d.key(ctx, target, surface)
	if errors.Is(err, fault.ErrInvalid) {
		return []wittypes.Decoration{}, nil
	}
	if err != nil {
		return nil, err
	}
	items, err := d.ports.Store.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	result = make([]wittypes.Decoration, 0, len(items))
	for _, item := range items {
		restored, restoreErr := storedDecoration(item)
		if restoreErr != nil {
			return nil, restoreErr
		}
		result = append(result, restored)
	}
	return result, nil
}

func (d *decorations) Set(
	ctx context.Context,
	target wittypes.Target,
	surface string,
	items []wittypes.Decoration,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	return witresult.SettledUnit(d.set(ctx, target, surface, items)), nil
}

func (d *decorations) set(
	ctx context.Context,
	target wittypes.Target,
	surface string,
	items []wittypes.Decoration,
) (
	err error,
) {
	key, err := d.key(ctx, target, surface)
	if err != nil {
		return err
	}
	if err = d.Admit(ctx, key, items); err != nil {
		return err
	}
	converted := make([]stored.Item, 0, len(items))
	for _, item := range items {
		next, convertErr := decorationItem(item)
		if convertErr != nil {
			return convertErr
		}
		converted = append(converted, next)
	}
	return d.ports.Store.Set(ctx, key, converted)
}

func (d *decorations) Clear(
	ctx context.Context,
	target wittypes.Target,
	surface string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	key, err := d.key(ctx, target, surface)
	if err != nil {
		return witresult.Failed[witabi.Unit](err), nil
	}
	return witresult.SettledUnit(d.ports.Store.Clear(ctx, key)), nil
}
