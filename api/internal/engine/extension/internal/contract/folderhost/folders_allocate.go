package folderhost

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/ownership"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/witresult"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const (
	allocateImport  = "folders.allocate-path"
	allocateFailure = "contract: folders allocate-path %q: %w"
)

func (f *folders) AllocatePath(
	ctx context.Context,
	space string,
	hint string,
) (
	result witabi.Result[string, wittypes.Error],
	err error,
) {
	return witresult.FolderResult(f.allocate(ctx, space, hint)), nil
}

func (f *folders) allocate(
	ctx context.Context,
	space string,
	hint string,
) (
	path string,
	err error,
) {
	call, err := f.call(ctx)
	if err != nil {
		return "", err
	}
	args, err := json.Marshal(foldersAllocateArgs{Space: space, Hint: hint})
	if err != nil {
		return "", fault.Failed{Reason: err.Error()}
	}
	created, err := f.ports.Call.Writes(ctx).Create(ctx, allocateImport, args, func(
		ctx context.Context,
	) (
		[]byte,
		error,
	) {
		allocated, allocErr := f.ports.Allocator.AllocatePath(ctx, f.owner, space, hint, call.RetryOf)
		return []byte(allocated), allocErr
	})
	if err != nil {
		return "", fmt.Errorf(allocateFailure, hint, err)
	}
	return string(created), nil
}

const (
	pathNotAbsolute = "folder path must be absolute"
	pathOutside     = "folder path lies outside the Space root and the allocated directories"
)

func (f *folders) checkPath(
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

func (f *folders) insideSpace(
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

func (f *folders) insideAllocation(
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
