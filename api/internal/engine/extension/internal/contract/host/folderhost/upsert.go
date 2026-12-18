package folderhost

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/outcome"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/ownership"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/wire"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const upsertFailure = "contract: folders upsert %s: %w"

func (f *Folders) Upsert(
	ctx context.Context,
	wired runtime.FolderSpec,
	expectedRev *uint64,
) (
	result runtime.Result[runtime.Folder, runtime.Error],
	err error,
) {
	return outcome.FolderResult(f.upsert(ctx, wired, expectedRev)), nil
}

func (f *Folders) upsert(
	ctx context.Context,
	wired runtime.FolderSpec,
	expectedRev *uint64,
) (
	written runtime.Folder,
	err error,
) {
	call, err := bound.Required(ctx)
	if err != nil {
		return runtime.Folder{}, err
	}
	listed, err := f.ports.Lister.List(ctx, f.owner, wired.SpaceId)
	if err != nil {
		return runtime.Folder{}, fmt.Errorf(upsertFailure, wired.Key, err)
	}
	spec, err := wire.ModelSpec(wired, f.ports.Call.OpenOperation(ctx))
	if err != nil {
		return runtime.Folder{}, err
	}
	current := wire.FindFolder(listed, spec.Key)
	revision, err := f.admit(ctx, call, spec, listed, expectedRev)
	if err != nil {
		return runtime.Folder{}, err
	}
	stored, err := f.ports.Writer.Upsert(ctx, f.owner, spec, revision)
	if err != nil {
		return runtime.Folder{}, fmt.Errorf(upsertFailure, spec.Key, err)
	}
	f.ports.Creations.RecordFolder(ctx, spec.Key)
	if err = f.placeThreads(ctx, call, spec, current); err != nil {
		return runtime.Folder{}, err
	}
	return wire.Folder(stored, wire.FolderKeys(listed)), nil
}

func (f *Folders) admit(
	ctx context.Context,
	call model.Context,
	spec model.FolderSpec,
	listed []folder.Folder,
	expectedRev *uint64,
) (
	revision uint64,
	err error,
) {
	current := wire.FindFolder(listed, spec.Key)
	if current == nil && len(listed) >= ceiling.MaxOwnedFolders {
		return 0, ceiling.ErrFull
	}
	revision, err = checkRevision(expectedRev, current)
	if err != nil {
		return 0, err
	}
	if err = f.checkChangedPath(ctx, spec, current); err != nil {
		return 0, err
	}
	return revision, f.checkForThread(ctx, call, spec, current)
}

func (f *Folders) checkChangedPath(
	ctx context.Context,
	spec model.FolderSpec,
	current *folder.Folder,
) error {
	unchanged := spec.Path == "" || spec.Path == wire.HeldPath(current)
	if unchanged {
		return nil
	}
	return f.checkPath(ctx, spec.SpaceID, spec.Path)
}

func checkRevision(
	expectedRev *uint64,
	current *folder.Folder,
) (
	revision uint64,
	err error,
) {
	if expectedRev == nil {
		return 0, nil
	}
	if current == nil {
		return 0, fault.Conflict{}
	}
	if *expectedRev != current.Rev {
		return 0, fault.Conflict{Revision: current.Rev}
	}
	return *expectedRev, nil
}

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
	alreadyDrawn := spec.ForThread == wire.HeldThread(current)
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
	thread domain.ThreadID,
	key model.FolderKey,
) error {
	if err := f.ports.Mover.Move(ctx, f.owner, thread, key, "", nil); err != nil {
		return fmt.Errorf(placeFailure, thread, key, err)
	}
	return nil
}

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
	drawn := wire.HeldThread(current)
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
	thread domain.ThreadID,
) bool {
	pending := call.PendingThreadID != "" && thread == call.PendingThreadID
	return pending || f.ports.Creations.CreatedThread(ctx, thread) || f.preparing(ctx, call, thread)
}

func (f *Folders) preparing(
	ctx context.Context,
	call model.Context,
	thread domain.ThreadID,
) bool {
	forCallThread := call.ThreadID != "" && thread == call.ThreadID
	return forCallThread && f.ports.Call.InPrepare(ctx)
}

const (
	pathNotAbsolute = "folder path must be absolute"
	pathOutside     = "folder path lies outside the Space root and the allocated directories"
)

func (f *Folders) checkPath(
	ctx context.Context,
	space string,
	path string,
) error {
	if !filepath.IsAbs(path) {
		return fault.Invalid{Reason: pathNotAbsolute}
	}
	resolved, err := ownership.ResolveExisting(f.ports.Paths, filepath.Clean(path))
	if err != nil {
		return fault.Invalid{Reason: err.Error()}
	}
	inside, err := f.insideSpace(ctx, space, resolved)
	if err != nil || inside {
		return err
	}
	allocated, err := f.insideAllocation(ctx, space, resolved)
	if err != nil {
		return err
	}
	if !allocated {
		return fault.Invalid{Reason: pathOutside}
	}
	return nil
}

func (f *Folders) insideSpace(
	ctx context.Context,
	space string,
	resolved string,
) (
	inside bool,
	err error,
) {
	stored, err := f.ports.Spaces.Get(ctx, space)
	if err != nil {
		return false, err
	}
	root, err := ownership.ResolveExisting(f.ports.Paths, filepath.Clean(stored.Root))
	if err != nil {
		return false, fault.Failed{Reason: err.Error()}
	}
	return ownership.Within(root, resolved), nil
}

func (f *Folders) insideAllocation(
	ctx context.Context,
	space string,
	resolved string,
) (
	allocated bool,
	err error,
) {
	for dir := resolved; ; dir = filepath.Dir(dir) {
		allocated, err = f.ports.Allocations.Allocated(ctx, f.owner, space, dir)
		if err != nil || allocated {
			return allocated, err
		}
		if filepath.Dir(dir) == dir {
			return false, nil
		}
	}
}
