package contract

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const (
	allocateImport  = "folders.allocate-path"
	allocateFailure = "contract: folders allocate-path %q: %w"
)

func (f *Folders) AllocatePath(
	ctx context.Context,
	space string,
	hint string,
) (
	result witabi.Result[string, wittypes.Error],
	err error,
) {
	return folderResult(f.allocate(ctx, space, hint)), nil
}

func (f *Folders) allocate(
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
