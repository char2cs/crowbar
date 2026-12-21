package contract

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const (
	foreignPanel  = "panel %s is not one of this extension's panels"
	leadNeedsOwn  = "a lead badge needs a folder this extension owns"
	dimNotCovered = "a dimming badge needs a file under an owned folder with an allocated or granted path"
)

func (d *Decorations) admit(
	ctx context.Context,
	key decoration.Key,
	items []wittypes.Decoration,
) (
	err error,
) {
	if key.Target.Kind == decoration.TargetPanel && !d.ports.Panels.Owns(d.owner, key.Target.ID) {
		return fault.Invalid{Reason: fmt.Sprintf(foreignPanel, key.Target.ID)}
	}
	for _, item := range items {
		badge, isBadge := item.(wittypes.DecorationBadge)
		if !isBadge {
			continue
		}
		if err = d.admitBadge(ctx, key, badge.Value); err != nil {
			return err
		}
	}
	return nil
}

func (d *Decorations) admitBadge(
	ctx context.Context,
	key decoration.Key,
	badge wittypes.Badge,
) (
	err error,
) {
	if badge.Lead {
		return d.admitLead(ctx, key)
	}
	dimming := badge.Tone == wittypes.ToneMuted && badge.Text == nil && badge.Icon == nil
	if dimming && key.Target.Kind == decoration.TargetFile {
		return d.admitDim(ctx, key)
	}
	return nil
}

func (d *Decorations) admitLead(
	ctx context.Context,
	key decoration.Key,
) (
	err error,
) {
	if key.Target.Kind != decoration.TargetFolder {
		return fault.Invalid{Reason: leadNeedsOwn}
	}
	_, err = ownedFolder(ctx, d.ports.Folders, d.owner, key.Space, key.Target.ID)
	if errors.Is(err, fault.ErrInvalid) {
		return fault.Invalid{Reason: leadNeedsOwn}
	}
	return err
}

func (d *Decorations) admitDim(
	ctx context.Context,
	key decoration.Key,
) (
	err error,
) {
	owned, err := ownedFolders(ctx, d.ports.Folders, d.owner, key.Space)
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
