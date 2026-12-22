package space

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/constraintport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/decorationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/stored"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
	portfolder "github.com/char2cs/crowbar/api/internal/engine/extension/port/folder"
	portspace "github.com/char2cs/crowbar/api/internal/engine/extension/port/space"
)

const pruneFailure = "extension: prune what %s no longer reaches: %w"

type reachClearer struct {
	spaces      portspace.Reader
	lister      portfolder.Lister
	ignore      portfolder.IgnoreSetter
	cover       constraintport.ConstraintsCover
	rules       constraint.Store
	decorations decoration.Store
}

func NewPruner(
	spaces portspace.Reader,
	lister portfolder.Lister,
	ignore portfolder.IgnoreSetter,
	cover constraintport.ConstraintsCover,
	rules constraint.Store,
	decorations decoration.Store,
) Pruner {
	return reachClearer{
		spaces:      spaces,
		lister:      lister,
		ignore:      ignore,
		cover:       cover,
		rules:       rules,
		decorations: decorations,
	}
}

func (c reachClearer) Prune(
	ctx context.Context,
	owner extension.ID,
) error {
	spaces, err := c.spaces.List(ctx)
	if err != nil {
		return fmt.Errorf(pruneFailure, owner, err)
	}
	lost := map[string]struct{}{}
	reaching := map[string][]string{}
	var failures []error
	for _, held := range spaces {
		folders, listErr := c.lister.List(ctx, owner, held.ID)
		if listErr != nil {
			failures = append(failures, fmt.Errorf(pruneFailure, owner, listErr))
			continue
		}
		roots, spaceFailures := c.pruneSpace(ctx, owner, held, folders, lost)
		reaching[held.ID] = roots
		failures = append(failures, spaceFailures...)
	}
	failures = append(
		failures,
		c.rules.DropFileWrite(ctx, owner.String(), func(
			folderID string,
		) bool {
			_, found := lost[folderID]
			return found
		}),
		c.undim(ctx, owner, reaching),
	)
	return errors.Join(failures...)
}

func (c reachClearer) pruneSpace(
	ctx context.Context,
	owner extension.ID,
	held space.Space,
	folders []folder.Folder,
	lost map[string]struct{},
) (
	roots []string,
	failures []error,
) {
	for _, owned := range folders {
		covered, err := c.cover.Covers(ctx, owner, held.ID, cmp.Or(owned.Path, held.Root))
		switch {
		case err != nil:
			failures = append(failures, fmt.Errorf(pruneFailure, owner, err))
			roots = append(roots, owned.Path)
		case covered:
			roots = append(roots, owned.Path)
		default:
			lost[owned.ID] = struct{}{}
			failures = append(failures, c.unignore(ctx, owner, held, model.FolderKey(owned.OwnerKey)))
		}
	}
	return roots, failures
}

func (c reachClearer) unignore(
	ctx context.Context,
	owner extension.ID,
	held space.Space,
	key model.FolderKey,
) error {
	if err := c.ignore.SetIgnorePatterns(ctx, owner, held.ID, key, nil); err != nil {
		return fmt.Errorf(pruneFailure, owner, err)
	}
	return nil
}

func (c reachClearer) undim(
	ctx context.Context,
	owner extension.ID,
	reaching map[string][]string,
) error {
	var failures []error
	err := c.decorations.DeleteItems(ctx, owner, func(
		key subject.Key,
		item stored.Item,
	) bool {
		roots, known := reaching[key.Space]
		if !known {
			return false
		}
		dimming, err := decorationhost.Dimming(key.Target, item)
		if err != nil {
			failures = append(failures, fmt.Errorf(pruneFailure, owner, err))
			return false
		}
		return dimming && !slices.ContainsFunc(roots, func(root string) bool {
			return root != "" && decorationhost.Under(key.Target.ID, root)
		})
	})
	return errors.Join(append(failures, err)...)
}
