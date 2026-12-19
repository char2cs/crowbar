package icon

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/internal/argument"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/trace"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

type iconService struct {
	folders    IconFolders
	extensions IconExtensions
}

func (s *iconService) ChangeIcon(
	ctx context.Context,
	space string,
	id string,
	choice IconChoice,
) error {
	if err := argument.RequireSpaceAndID(space, id); err != nil {
		return err
	}
	if !singleChoice(choice) {
		return ErrIconChoice
	}
	held, err := s.folders.Tree(ctx, space)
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

func (s *iconService) handOverIcon(
	ctx context.Context,
	space string,
	stored domainfolder.Folder,
	choice IconChoice,
) error {
	owner := domainextension.ID(stored.Owner().String())
	action, declared := s.extensions.IconAction(owner)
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
	if _, err = s.extensions.Action(ctx, owner, action, origin.User(), call, string(values)); err != nil {
		return fmt.Errorf("%s %s: %w", owner, action, err)
	}
	return nil
}

func (s *iconService) ownerOn(
	owner domainextension.ID,
) bool {
	for _, provision := range s.extensions.Catalogue().Interfaces {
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
