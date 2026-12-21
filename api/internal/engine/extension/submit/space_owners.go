package submit

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/folder/owned"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const (
	removeValues        = "{}"
	removeFolderFailure = "extension: remove folder %s of %s: %w"
	actFolderFailure    = "extension: %s on folder %s of %s: %w"
)

type spaceOwners struct {
	calls    Calls
	actions  Actions
	registry *registry.Registry
}

func NewSpaceOwners(
	calls Calls,
	actions Actions,
	owners *registry.Registry,
) interface {
	Owners() []owned.Owner
	Remove(
		ctx context.Context,
		removal owned.Removal,
	) error
	Act(
		ctx context.Context,
		act owned.Action,
	) error
} {
	return &spaceOwners{calls: calls, actions: actions, registry: owners}
}

func (o *spaceOwners) Owners() (
	owners []owned.Owner,
) {
	for _, held := range o.registry.FolderOwners() {
		owners = append(owners, owned.Owner{
			ID:      held.ID,
			Name:    held.Name,
			Enabled: held.Enabled,
			Removes: held.Remove != "",
		})
	}
	return owners
}

func (o *spaceOwners) Remove(
	ctx context.Context,
	removal owned.Removal,
) error {
	owners := o.registry.FolderOwners()
	index := slices.IndexFunc(owners, func(held registry.FolderOwner) bool { return held.ID == removal.Owner })
	if index < 0 || owners[index].Remove == "" {
		return fault.NotFound{What: "remove action of " + removal.Owner.String()}
	}
	call, err := o.calls.CallIn(ctx, removal.Folder.Space)
	if err != nil {
		return err
	}
	call.FolderID = removal.Folder.ID
	call.FolderKey = model.FolderKey(removal.Folder.OwnerKey)
	call.IdempotencyKey = removal.Key
	call.Consent = &removal.Consent
	if _, err = o.actions.Action(ctx, removal.Owner, owners[index].Remove, removal.Origin, call, removeValues); err != nil {
		return fmt.Errorf(removeFolderFailure, removal.Folder.ID, removal.Owner, err)
	}
	return nil
}

func (o *spaceOwners) Act(
	ctx context.Context,
	act owned.Action,
) error {
	call, err := o.calls.CallIn(ctx, act.Folder.Space)
	if err != nil {
		return err
	}
	call.FolderID = act.Folder.ID
	call.FolderKey = model.FolderKey(act.Folder.OwnerKey)
	call.IdempotencyKey = act.Key
	call.Consent = &act.Consent
	call.Operation = act.Operation
	call.RetryState = act.State
	values := act.Values
	if values == "" {
		values = removeValues
	}
	if _, err = o.actions.Action(ctx, act.Owner, act.Action, act.Origin, call, values); err != nil {
		return fmt.Errorf(actFolderFailure, act.Action, act.Folder.ID, act.Owner, err)
	}
	return nil
}
