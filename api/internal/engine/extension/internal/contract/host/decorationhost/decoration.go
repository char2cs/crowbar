package decorationhost

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/outcome"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/ownership"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/facet"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type Decorations interface {
	Get(
		ctx context.Context,
		target runtime.Target,
		surface string,
	) (
		result []runtime.Decoration,
		err error,
	)
	Set(
		ctx context.Context,
		target runtime.Target,
		surface string,
		items []runtime.Decoration,
	) (
		result runtime.Result[runtime.Unit, runtime.Error],
		err error,
	)
	Clear(
		ctx context.Context,
		target runtime.Target,
		surface string,
	) (
		result runtime.Result[runtime.Unit, runtime.Error],
		err error,
	)
}
type decorations struct {
	owner domain.ExtensionID
	ports Ports
}

func New(
	owner domain.ExtensionID,
	ports Ports,
) Decorations {
	return &decorations{owner: owner, ports: ports}
}

func (d *decorations) key(
	ctx context.Context,
	target runtime.Target,
	surface string,
) (
	key subject.Key,
	err error,
) {
	built, err := bound.Required(ctx)
	if err != nil {
		return key, err
	}
	converted, err := decorationTarget(target, built.SpaceID)
	if err != nil {
		return key, err
	}
	return subject.Key{Owner: d.owner, Space: built.SpaceID, Target: converted, Surface: surface}, nil
}

func (d *decorations) Get(
	ctx context.Context,
	target runtime.Target,
	surface string,
) (
	result []runtime.Decoration,
	err error,
) {
	key, err := d.key(ctx, target, surface)
	if errors.Is(err, fault.ErrInvalid) {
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

func (d *decorations) Set(
	ctx context.Context,
	target runtime.Target,
	surface string,
	items []runtime.Decoration,
) (
	result runtime.Result[runtime.Unit, runtime.Error],
	err error,
) {
	return outcome.SettledUnit(d.set(ctx, target, surface, items)), nil
}

func (d *decorations) set(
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
	converted := make([]facet.Item, 0, len(items))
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
	target runtime.Target,
	surface string,
) (
	result runtime.Result[runtime.Unit, runtime.Error],
	err error,
) {
	key, err := d.key(ctx, target, surface)
	if err != nil {
		return outcome.Failed[runtime.Unit](err), nil
	}
	return outcome.SettledUnit(d.ports.Store.Clear(ctx, key)), nil
}

const (
	foreignPanel  = "panel %s is not one of this extension's panels"
	leadNeedsOwn  = "a lead badge needs a folder this extension owns"
	dimNotCovered = "a dimming badge needs a file under an owned folder with an allocated or granted path"
)

func (d *decorations) admit(
	ctx context.Context,
	key subject.Key,
	items []runtime.Decoration,
) (
	err error,
) {
	if key.Target.Kind == subject.TargetPanel && !d.ports.Panels.Owns(d.owner, key.Target.ID) {
		return fault.Invalid{Reason: fmt.Sprintf(foreignPanel, key.Target.ID)}
	}
	for _, item := range items {
		badge, isBadge := item.(runtime.DecorationBadge)
		if !isBadge {
			continue
		}
		if err = d.admitBadge(ctx, key, badge.Value); err != nil {
			return err
		}
	}
	return nil
}

func (d *decorations) admitBadge(
	ctx context.Context,
	key subject.Key,
	badge runtime.Badge,
) (
	err error,
) {
	if badge.Lead {
		return d.admitLead(ctx, key)
	}
	dimming := badge.Tone == runtime.ToneMuted && badge.Text == nil && badge.Icon == nil
	if dimming && key.Target.Kind == subject.TargetFile {
		return d.admitDim(ctx, key)
	}
	return nil
}

func (d *decorations) admitLead(
	ctx context.Context,
	key subject.Key,
) (
	err error,
) {
	if key.Target.Kind != subject.TargetFolder {
		return fault.Invalid{Reason: leadNeedsOwn}
	}
	_, err = ownership.OwnedFolder(ctx, d.ports.Folders, d.owner, key.Space, key.Target.ID)
	if errors.Is(err, fault.ErrInvalid) {
		return fault.Invalid{Reason: leadNeedsOwn}
	}
	return err
}

func (d *decorations) admitDim(
	ctx context.Context,
	key subject.Key,
) (
	err error,
) {
	owned, err := ownership.OwnedFolders(ctx, d.ports.Folders, d.owner, key.Space)
	if err != nil {
		return err
	}
	for _, candidate := range owned {
		if candidate.Path == "" || !under(key.Target.ID, candidate.Path) {
			continue
		}
		covered, coverErr := d.ports.Cover.Covers(ctx, d.owner, key.Space, candidate.Path)
		if coverErr != nil {
			return coverErr
		}
		if covered {
			return nil
		}
	}
	return verdict.Denied{Denial: verdict.Refused{Reason: dimNotCovered}}
}

func under(
	path string,
	root string,
) bool {
	relative, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	return relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}
