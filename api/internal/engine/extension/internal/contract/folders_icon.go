package contract

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/quota"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const (
	iconTooLarge = "icon exceeds %d bytes"
	iconNotImage = "icon must be an image file"
	iconFailure  = "contract: folders put-icon: %w"
	imageType    = "image/"
)

func (f *Folders) PutIcon(
	ctx context.Context,
	image []uint8,
) (
	result witabi.Result[string, wittypes.Error],
	err error,
) {
	return folderResult(f.putIcon(ctx, image)), nil
}

func (f *Folders) putIcon(
	ctx context.Context,
	image []byte,
) (
	reference string,
	err error,
) {
	if len(image) > quota.MaxFolderIcon {
		return "", fault.Invalid{Reason: fmt.Sprintf(iconTooLarge, quota.MaxFolderIcon)}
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
