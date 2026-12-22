package folderhost

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/folderwire"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/ownership"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/witresult"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const ListFailure = "contract: folders list %s: %w"

func (f *folders) List(
	ctx context.Context,
	space string,
) (
	result witabi.Result[[]wittypes.Folder, wittypes.Error],
	err error,
) {
	return witresult.FolderResult(f.list(ctx, space)), nil
}

func (f *folders) list(
	ctx context.Context,
	space string,
) (
	wired []wittypes.Folder,
	err error,
) {
	listed, err := f.ports.Lister.List(ctx, f.owner, space)
	if err != nil {
		return nil, fmt.Errorf(ListFailure, space, err)
	}
	keys := ownership.FolderKeys(listed)
	wired = make([]wittypes.Folder, 0, len(listed))
	for _, one := range listed {
		wired = append(wired, folderwire.Folder(one, keys))
	}
	return wired, nil
}

const (
	forThreadWriteOnce = "for-thread is write-once"
	forThreadForeign   = "for-thread names a thread this call may not draw"
)

func (f *folders) checkForThread(
	ctx context.Context,
	call model.Context,
	spec model.FolderSpec,
	current *folder.Folder,
) error {
	drawn := ownership.HeldThread(current)
	if spec.ForThread == "" || spec.ForThread == drawn {
		return nil
	}
	if drawn != "" {
		return fault.Invalid{Reason: forThreadWriteOnce}
	}
	if !f.mayDraw(ctx, call, spec.ForThread) {
		return fault.Invalid{Reason: forThreadForeign}
	}
	return nil
}

func (f *folders) mayDraw(
	ctx context.Context,
	call model.Context,
	threadID thread.ID,
) bool {
	pending := call.PendingThreadID != "" && threadID == call.PendingThreadID
	return pending || f.ports.Creations.CreatedThread(ctx, threadID) || f.preparing(ctx, call, threadID)
}

func (f *folders) preparing(
	ctx context.Context,
	call model.Context,
	threadID thread.ID,
) bool {
	forCallThread := call.ThreadID != "" && threadID == call.ThreadID
	return forCallThread && f.ports.Call.InPrepare(ctx)
}

const placeFailure = "contract: move thread %s into %s: %w"

func (f *folders) placeThreads(
	ctx context.Context,
	call model.Context,
	spec model.FolderSpec,
	current *folder.Folder,
) error {
	if err := f.placeDrawn(ctx, call, spec, current); err != nil {
		return err
	}
	firstPath := current != nil && current.Path == "" && spec.Path != ""
	if !firstPath {
		return nil
	}
	return f.moveHeld(ctx, spec)
}

func (f *folders) placeDrawn(
	ctx context.Context,
	call model.Context,
	spec model.FolderSpec,
	current *folder.Folder,
) error {
	alreadyDrawn := spec.ForThread == ownership.HeldThread(current)
	dueMove := f.preparing(ctx, call, spec.ForThread)
	nothingToMove := spec.ForThread == "" || alreadyDrawn
	if nothingToMove || dueMove {
		return nil
	}
	return f.move(ctx, spec.ForThread, spec.Key)
}

func (f *folders) moveHeld(
	ctx context.Context,
	spec model.FolderSpec,
) error {
	held, err := f.ports.Threads.List(ctx, f.owner, spec.SpaceID, spec.Key)
	if err != nil {
		return fmt.Errorf(placeFailure, "held", spec.Key, err)
	}
	for _, threadID := range held {
		if threadID.ID == spec.ForThread {
			continue
		}
		if err = f.move(ctx, threadID.ID, spec.Key); err != nil {
			return err
		}
	}
	return nil
}

func (f *folders) move(
	ctx context.Context,
	threadID thread.ID,
	key model.FolderKey,
) error {
	if err := f.ports.Mover.Move(ctx, f.owner, threadID, key, "", nil); err != nil {
		return fmt.Errorf(placeFailure, threadID, key, err)
	}
	return nil
}
