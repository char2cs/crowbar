package decorationhost

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/extension/decorationwire"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/constraintport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/stored"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const (
	unknownDecoration = "decoration has an unknown shape"
	storedUnreadable  = "stored decoration %s: %w"
)

func decorationItem(
	item wittypes.Decoration,
) (
	converted stored.Item,
	err error,
) {
	kind, payload, err := decorationPayload(item)
	if err != nil {
		return converted, err
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return converted, fmt.Errorf("contract: encode %s decoration: %w", kind, err)
	}
	return stored.Item{Kind: kind, Data: data}, nil
}

func decorationPayload(
	item wittypes.Decoration,
) (
	kind subject.Kind,
	payload any,
	err error,
) {
	switch value := item.(type) {
	case wittypes.DecorationSubtitle:
		payload, err = decorationwire.FromSubtitle(value.Value)
		return subject.KindSubtitle, payload, err
	case wittypes.DecorationBadge:
		payload, err = decorationwire.FromBadge(value.Value)
		return subject.KindBadge, payload, err
	case wittypes.DecorationChip:
		payload, err = decorationwire.FromChip(value.Value)
		return subject.KindChip, payload, err
	case wittypes.DecorationNotice:
		payload, err = decorationwire.FromNotice(value.Value)
		return subject.KindNotice, payload, err
	case wittypes.DecorationActions:
		return subject.KindActions, decorationwire.FromActionStates(value.Value), nil
	}
	return "", nil, fault.Invalid{Reason: unknownDecoration}
}

func storedDecoration(
	item stored.Item,
) (
	restored wittypes.Decoration,
	err error,
) {
	switch item.Kind {
	case subject.KindSubtitle:
		return Restore(item, restoredSubtitle)
	case subject.KindBadge:
		return Restore(item, restoredBadge)
	case subject.KindChip:
		return Restore(item, restoredChip)
	case subject.KindNotice:
		return Restore(item, restoredNotice)
	case subject.KindActions:
		return Restore(item, restoredActions)
	}
	return nil, fmt.Errorf(storedUnreadable, item.Kind, fault.Invalid{Reason: unknownDecoration})
}

func restoredSubtitle(
	wired decorationwire.Subtitle,
) (
	restored wittypes.Decoration,
	err error,
) {
	value, err := wired.Wit()
	return wittypes.DecorationSubtitle{Value: value}, err
}

func restoredBadge(
	wired decorationwire.Badge,
) (
	restored wittypes.Decoration,
	err error,
) {
	value, err := wired.Wit()
	return wittypes.DecorationBadge{Value: value}, err
}

func restoredChip(
	wired decorationwire.Chip,
) (
	restored wittypes.Decoration,
	err error,
) {
	value, err := wired.Wit()
	return wittypes.DecorationChip{Value: value}, err
}

func restoredNotice(
	wired decorationwire.Notice,
) (
	restored wittypes.Decoration,
	err error,
) {
	value, err := wired.Wit()
	return wittypes.DecorationNotice{Value: value}, err
}

func restoredActions(
	wired []decorationwire.ActionState,
) (
	restored wittypes.Decoration,
	err error,
) {
	return wittypes.DecorationActions{Value: decorationwire.WitActionStates(wired)}, nil
}

func Restore[T any](
	item stored.Item,
	wrap func(T) (wittypes.Decoration, error),
) (
	restored wittypes.Decoration,
	err error,
) {
	var value T
	if err = json.Unmarshal(item.Data, &value); err != nil {
		return nil, fmt.Errorf(storedUnreadable, item.Kind, err)
	}
	restored, err = wrap(value)
	if err != nil {
		return nil, fmt.Errorf(storedUnreadable, item.Kind, err)
	}
	return restored, nil
}

const (
	foreignPanel     = "panel %s is not one of this extension's panels"
	undeclared       = "surface %s is not listed in contributes.decorations"
	undeclaredAction = "action %s is not declared"
	leadNeedsOwn     = "a lead badge needs a folder this extension owns"
	dimNotCovered    = "a dimming badge needs a file under an owned folder with an allocated or granted path"
)

func (d *decorations) Admit(
	ctx context.Context,
	key subject.Key,
	items []wittypes.Decoration,
) (
	err error,
) {
	if key.Target.Kind == subject.TargetPanel && !d.ports.Declared.Owns(d.owner, key.Target.ID) {
		return fault.Invalid{Reason: fmt.Sprintf(foreignPanel, key.Target.ID)}
	}
	drawsGated := len(items) > 0 && needsEntry(key.Surface)
	if drawsGated && !d.ports.Declared.Draws(d.owner, key.Surface) {
		return verdict.Denied{Denial: verdict.Refuse(fmt.Sprintf(undeclared, key.Surface))}
	}
	for _, item := range items {
		if err = d.admitItem(ctx, key, item); err != nil {
			return err
		}
	}
	return nil
}

func needsEntry(
	surface string,
) bool {
	switch surface {
	case decoration.SurfaceRowSubtitle, decoration.SurfaceRowBadges, decoration.SurfaceThreadChips, decoration.SurfaceThreadNotices:
		return true
	}
	return false
}

func (d *decorations) admitItem(
	ctx context.Context,
	key subject.Key,
	item wittypes.Decoration,
) (
	err error,
) {
	switch value := item.(type) {
	case wittypes.DecorationBadge:
		return d.admitBadge(ctx, key, value.Value)
	case wittypes.DecorationChip:
		return d.admitAction(value.Value.Action)
	case wittypes.DecorationNotice:
		return d.admitAction(value.Value.Action)
	}
	return nil
}

func (d *decorations) admitAction(
	action *string,
) (
	err error,
) {
	if action != nil && !d.ports.Declared.Names(d.owner, *action) {
		return fault.Invalid{Reason: fmt.Sprintf(undeclaredAction, *action)}
	}
	return nil
}

func (d *decorations) admitBadge(
	ctx context.Context,
	key subject.Key,
	badge wittypes.Badge,
) (
	err error,
) {
	if badge.Lead {
		return d.admitLead(ctx, key)
	}
	if dimsFile(key.Target, badge) {
		return d.admitDim(ctx, key)
	}
	return nil
}

func Dimming(
	target subject.Target,
	item stored.Item,
) (
	dimming bool,
	err error,
) {
	if item.Kind != subject.KindBadge {
		return false, nil
	}
	restored, err := Restore(item, restoredBadge)
	if err != nil {
		return false, err
	}
	badge, isBadge := restored.(wittypes.DecorationBadge)
	return isBadge && dimsFile(target, badge.Value), nil
}

func dimsFile(
	target subject.Target,
	badge wittypes.Badge,
) (
	dimming bool,
) {
	return target.Kind == subject.TargetFile && badge.Tone == wittypes.ToneMuted && badge.Text == nil && badge.Icon == nil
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
	_, err = constraintport.OwnedFolder(ctx, d.ports.Folders, d.owner, key.Space, key.Target.ID)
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
	owned, err := constraintport.OwnedFolders(ctx, d.ports.Folders, d.owner, key.Space)
	if err != nil {
		return err
	}
	for _, candidate := range owned {
		if candidate.Path == "" || !Under(key.Target.ID, candidate.Path) {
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
	return verdict.Denied{Denial: verdict.Refuse(dimNotCovered)}
}

func Under(
	path string,
	root string,
) bool {
	relative, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	return relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}

const (
	foreignSpace  = "file target is in space %s, not %s"
	unknownTarget = "target has an unknown shape"
)

func decorationTarget(
	target wittypes.Target,
	spaceID string,
) (
	converted subject.Target,
	err error,
) {
	switch value := target.(type) {
	case wittypes.TargetFolder:
		return subject.Target{Kind: subject.TargetFolder, ID: value.Value}, nil
	case wittypes.TargetThread:
		return subject.Target{Kind: subject.TargetThread, ID: value.Value}, nil
	case wittypes.TargetSpace:
		return subject.Target{Kind: subject.TargetSpace, ID: value.Value}, nil
	case wittypes.TargetPanel:
		return subject.Target{Kind: subject.TargetPanel, ID: value.Value}, nil
	case wittypes.TargetFile:
		if value.Value.F0 != spaceID {
			return converted, fault.Invalid{Reason: fmt.Sprintf(foreignSpace, value.Value.F0, spaceID)}
		}
		return subject.Target{Kind: subject.TargetFile, ID: value.Value.F1}, nil
	}
	return converted, fault.Invalid{Reason: unknownTarget}
}
