package folderhost

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/outcome"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/wire"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const (
	removeFailure = "contract: folders remove %s: %w"
	removeLeased  = "folder is under another call's lease"
	removeGuarded = "only the user or the prepare action that made this folder removes it now"
	removeHolds   = "folder still holds threads: delete them first"
)

func (f *Folders) Remove(
	ctx context.Context,
	space string,
	key string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	return outcome.FolderResult(witabi.Unit{}, f.remove(ctx, space, model.FolderKey(key))), nil
}

func (f *Folders) remove(
	ctx context.Context,
	space string,
	key model.FolderKey,
) error {
	call, err := f.call(ctx)
	if err != nil {
		return err
	}
	listed, err := f.ports.Lister.List(ctx, f.owner, space)
	if err != nil {
		return fmt.Errorf(removeFailure, key, err)
	}
	if stored := wire.FindFolder(listed, key); stored != nil {
		if err = f.permitRemoval(ctx, call, space, *stored); err != nil {
			return err
		}
	}
	if err = f.ports.Writer.Remove(ctx, f.owner, space, key); err != nil {
		return fmt.Errorf(removeFailure, key, err)
	}
	return nil
}

func (f *Folders) permitRemoval(
	ctx context.Context,
	call model.Context,
	space string,
	stored folder.Folder,
) error {
	key := model.FolderKey(stored.OwnerKey)
	if f.leasedByOther(ctx, stored) {
		return verdict.Denied{Denial: verdict.Refused{Reason: removeLeased}}
	}
	pathExists := stored.Path != "" && f.ports.Paths.Exists(stored.Path)
	guarded := pathExists || stored.State.Kind != folder.StateReady
	if guarded && !f.mayRemove(ctx, call, key) {
		return verdict.Denied{Denial: verdict.Refused{Reason: removeGuarded}}
	}
	if !pathExists {
		return nil
	}
	return f.refuseHeldThreads(ctx, space, key)
}

func (f *Folders) mayRemove(
	ctx context.Context,
	call model.Context,
	key model.FolderKey,
) bool {
	byUser := call.Origin.IsUser()
	byPrepare := f.ports.Creations.CreatedFolder(ctx, key) && f.ports.Call.InPrepare(ctx)
	return byUser || byPrepare
}

func (f *Folders) leasedByOther(
	ctx context.Context,
	stored folder.Folder,
) bool {
	if stored.State.Kind != folder.StateBusy {
		return false
	}
	return f.ports.Call.OpenOperation(ctx) != stored.State.Operation
}

func (f *Folders) refuseHeldThreads(
	ctx context.Context,
	space string,
	key model.FolderKey,
) error {
	held, err := f.ports.Threads.List(ctx, f.owner, space, key)
	if err != nil {
		return fmt.Errorf(removeFailure, key, err)
	}
	if len(held) > 0 {
		return fault.Invalid{Reason: removeHolds}
	}
	return nil
}
