package folderhost

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/folderhost/folderport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/outcome"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/wire"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type Folders interface {
	AllocatePath(
		ctx context.Context,
		space string,
		hint string,
	) (
		result runtime.Result[string, runtime.Error],
		err error,
	)
	PutIcon(
		ctx context.Context,
		image []uint8,
	) (
		result runtime.Result[string, runtime.Error],
		err error,
	)
	List(
		ctx context.Context,
		space string,
	) (
		result runtime.Result[[]runtime.Folder, runtime.Error],
		err error,
	)
	Remove(
		ctx context.Context,
		space string,
		key string,
	) (
		result runtime.Result[runtime.Unit, runtime.Error],
		err error,
	)
	SetIgnorePatterns(
		ctx context.Context,
		space string,
		key string,
		patterns []string,
	) (
		result runtime.Result[runtime.Unit, runtime.Error],
		err error,
	)
	Upsert(
		ctx context.Context,
		wired runtime.FolderSpec,
		expectedRev *uint64,
	) (
		result runtime.Result[runtime.Folder, runtime.Error],
		err error,
	)
}
type folders struct {
	owner domain.ExtensionID
	ports folderport.Ports
}

func New(
	owner domain.ExtensionID,
	ports folderport.Ports,
) Folders {
	return &folders{owner: owner, ports: ports}
}

const (
	allocateImport  = "folders.allocate-path"
	allocateFailure = "contract: folders allocate-path %q: %w"
)

func (f *folders) AllocatePath(
	ctx context.Context,
	space string,
	hint string,
) (
	result runtime.Result[string, runtime.Error],
	err error,
) {
	return outcome.FolderResult(f.allocate(ctx, space, hint)), nil
}

func (f *folders) allocate(
	ctx context.Context,
	space string,
	hint string,
) (
	path string,
	err error,
) {
	call, err := bound.Required(ctx)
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
	iconTooLarge = "icon exceeds %d bytes"
	iconNotImage = "icon must be an image file"
	iconFailure  = "contract: folders put-icon: %w"
	imageType    = "image/"
)

func (f *folders) PutIcon(
	ctx context.Context,
	image []uint8,
) (
	result runtime.Result[string, runtime.Error],
	err error,
) {
	return outcome.FolderResult(f.putIcon(ctx, image)), nil
}

func (f *folders) putIcon(
	ctx context.Context,
	image []byte,
) (
	reference string,
	err error,
) {
	if len(image) > ceiling.MaxFolderIcon {
		return "", fault.Invalid{Reason: fmt.Sprintf(iconTooLarge, ceiling.MaxFolderIcon)}
	}
	if !strings.HasPrefix(http.DetectContentType(image), imageType) {
		return "", fault.Invalid{Reason: iconNotImage}
	}
	reference, err = f.ports.Icons.PutIcon(ctx, image)
	if err != nil {
		return "", fmt.Errorf(iconFailure, err)
	}
	return reference, nil
}

const listFailure = "contract: folders list %s: %w"

func (f *folders) List(
	ctx context.Context,
	space string,
) (
	result runtime.Result[[]runtime.Folder, runtime.Error],
	err error,
) {
	return outcome.FolderResult(f.list(ctx, space)), nil
}

func (f *folders) list(
	ctx context.Context,
	space string,
) (
	wired []runtime.Folder,
	err error,
) {
	listed, err := f.ports.Lister.List(ctx, f.owner, space)
	if err != nil {
		return nil, fmt.Errorf(listFailure, space, err)
	}
	keys := wire.FolderKeys(listed)
	wired = make([]runtime.Folder, 0, len(listed))
	for _, one := range listed {
		wired = append(wired, wire.Folder(one, keys))
	}
	return wired, nil
}
