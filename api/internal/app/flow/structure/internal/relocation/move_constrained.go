package relocation

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/refusal"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/request"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/rule"
	"github.com/char2cs/crowbar/api/internal/domain/event"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

func (m *treeMover) moveOwned(
	ctx context.Context,
	layout tree.Tree,
	stored domainfolder.Folder,
	req request.MoveFolder,
	landing string,
) (
	moved tree.Tree,
	err error,
) {
	owner := rule.OwnerOf(stored)
	rules, err := m.extensions.Constraints(ctx, owner, stored.ID)
	if err != nil {
		return tree.Tree{}, fmt.Errorf("structure: move folder %s: constraints: %w", stored.ID, err)
	}
	if denied, found := rule.DeniedMove(rules); found {
		return tree.Tree{}, fmt.Errorf("structure: move folder %s: %w", stored.ID, refusal.MoveRefused{Extension: owner, Reason: denied.Reason})
	}
	then, found := rule.RunMove(rules)
	holder, changesHolder := newHolder(layout, stored, landing)
	if !found || !changesHolder {
		return m.write(ctx, req)
	}
	values := moveThenValues{ToFolderID: landing, ToOwnedKey: holder.OwnerKey, Index: req.Index}
	if err = m.runThen(ctx, stored, then, req.Space, values); err != nil {
		return tree.Tree{}, fmt.Errorf("structure: move folder %s: %w", stored.ID, err)
	}
	return m.write(ctx, req)
}

func (m *treeMover) runThen(
	ctx context.Context,
	stored domainfolder.Folder,
	then shape.ConstraintRule,
	space string,
	target moveThenValues,
) error {
	owner := rule.OwnerOf(stored)
	values, err := json.Marshal(target)
	if err != nil {
		return fmt.Errorf("values: %w", err)
	}
	held, err := m.spaces.Get(ctx, space)
	if err != nil {
		return fmt.Errorf("space %s: %w", space, err)
	}
	call := rule.FolderCall(ctx, held, stored)
	if _, err = m.actions.Action(ctx, owner, then.Then, event.UserOrigin(), call, string(values)); err != nil {
		return refusal.MoveRefused{Extension: owner, Reason: problem.Of(err).Message}
	}
	return nil
}
