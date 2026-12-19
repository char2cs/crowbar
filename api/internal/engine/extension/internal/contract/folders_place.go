package contract

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

const placeFailure = "contract: move thread %s into %s: %w"

func (f *Folders) placeThreads(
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

func (f *Folders) placeDrawn(
	ctx context.Context,
	call model.Context,
	spec model.FolderSpec,
	current *folder.Folder,
) error {
	alreadyDrawn := spec.ForThread == heldThread(current)
	dueMove := f.preparing(ctx, call, spec.ForThread)
	nothingToMove := spec.ForThread == "" || alreadyDrawn
	if nothingToMove || dueMove {
		return nil
	}
	return f.move(ctx, spec.ForThread, spec.Key)
}

func (f *Folders) moveHeld(
	ctx context.Context,
	spec model.FolderSpec,
) error {
	held, err := f.ports.Threads.List(ctx, f.owner, spec.SpaceID, spec.Key)
	if err != nil {
		return fmt.Errorf(placeFailure, "held", spec.Key, err)
	}
	for _, thread := range held {
		if thread.ID == spec.ForThread {
			continue
		}
		if err = f.move(ctx, thread.ID, spec.Key); err != nil {
			return err
		}
	}
	return nil
}

func (f *Folders) move(
	ctx context.Context,
	thread thread.ID,
	key model.FolderKey,
) error {
	if err := f.ports.Mover.Move(ctx, f.owner, thread, key, "", nil); err != nil {
		return fmt.Errorf(placeFailure, thread, key, err)
	}
	return nil
}
