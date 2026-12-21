package contract

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

const (
	forThreadWriteOnce = "for-thread is write-once"
	forThreadForeign   = "for-thread names a thread this call may not draw"
)

func (f *Folders) checkForThread(
	ctx context.Context,
	call model.Context,
	spec model.FolderSpec,
	current *folder.Folder,
) error {
	drawn := heldThread(current)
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

func (f *Folders) mayDraw(
	ctx context.Context,
	call model.Context,
	thread thread.ID,
) bool {
	pending := call.PendingThreadID != "" && thread == call.PendingThreadID
	return pending || f.ports.Creations.CreatedThread(ctx, thread) || f.preparing(ctx, call, thread)
}

func (f *Folders) preparing(
	ctx context.Context,
	call model.Context,
	thread thread.ID,
) bool {
	forCallThread := call.ThreadID != "" && thread == call.ThreadID
	return forCallThread && f.ports.Call.InPrepare(ctx)
}
