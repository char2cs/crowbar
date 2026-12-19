package folder

import (
	"context"
	"encoding/json"
	"fmt"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/domain/trace"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

func (s *service) ChangeIcon(
	ctx context.Context,
	space string,
	id string,
	choice IconChoice,
) error {
	if err := requireSpaceAndID(space, id); err != nil {
		return err
	}
	if !singleChoice(choice) {
		return ErrIconChoice
	}
	held, err := s.iconFolders.Tree(ctx, space)
	if err != nil {
		return fmt.Errorf("folder: icon %s: tree: %w", id, err)
	}
	stored, found := held.Tree.Folder(id)
	if !found {
		return fmt.Errorf("folder: icon %s: %w", id, problem.ErrNotFound)
	}
	if err = s.handOverIcon(ctx, space, stored, choice); err != nil {
		return fmt.Errorf("folder: icon %s: %w", id, err)
	}
	return nil
}

func (s *service) handOverIcon(
	ctx context.Context,
	space string,
	stored domainfolder.Folder,
	choice IconChoice,
) error {
	owner := domainextension.ID(stored.Owner().String())
	action, declared := s.iconExtensions.IconAction(owner)
	if stored.Owner().IsUser() || !declared {
		return ErrIconNotOffered
	}
	if !s.ownerOn(owner) {
		return structure.RuleOwnerOff{Extension: owner}
	}
	values, err := json.Marshal(choice)
	if err != nil {
		return fmt.Errorf("values: %w", err)
	}
	var call extension.CallContext
	call.SpaceID = space
	call.FolderID = stored.ID
	call.FolderKey = extension.FolderKey(stored.OwnerKey)
	call.TraceID, _ = trace.IDFrom(ctx)
	if _, err = s.iconExtensions.Action(ctx, owner, action, origin.User(), call, string(values)); err != nil {
		return fmt.Errorf("%s %s: %w", owner, action, err)
	}
	return nil
}

func (s *service) ownerOn(
	owner domainextension.ID,
) bool {
	for _, provision := range s.iconExtensions.Catalogue().Interfaces {
		if provision.Provider == owner && provision.Available {
			return true
		}
	}
	return false
}

func singleChoice(
	choice IconChoice,
) bool {
	chosen := 0
	if choice.Icon != "" {
		chosen++
	}
	if len(choice.Image) > 0 {
		chosen++
	}
	if choice.Source != "" {
		chosen++
	}
	return chosen == 1
}
